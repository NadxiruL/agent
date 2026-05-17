package cmd

import (
	"fmt"
	"os"
	"regexp"
	"time"

	"github.com/NadxiruL/agent/internal"
)

// WpCacheEnable creates the FastCGI cache directory for a WordPress site.
// The nginx cache zone conf and vhost are uploaded via SFTP by the PHP panel
// before this command runs — this command only creates the cache directory.
func WpCacheEnable(siteID, domain string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent wp-cache-enable %s %s called", siteID, domain))
	validateSiteID(siteID)
	validateDomain(domain)

	cacheDir := "/var/cache/nginx/awanpanel_" + siteID
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		internal.PrintError(fmt.Sprintf("failed to create cache directory %s: %v", cacheDir, err))
	}
	internal.RunShell("chown -R www-data:www-data " + cacheDir)

	internal.AppendLog("INFO", fmt.Sprintf("agent wp-cache-enable %s completed", siteID))
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// WpRedisEnable installs Redis (if needed), installs the redis-cache WP plugin,
// and configures WP_REDIS_HOST / WP_REDIS_PORT / WP_REDIS_PREFIX in wp-config.php.
func WpRedisEnable(domain, phpVersion, redisPrefix string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent wp-redis-enable %s %s called", domain, phpVersion))
	validateDomain(domain)
	validateVersion(phpVersion)

	phpBin := "/usr/bin/php" + phpVersion
	webroot := "/var/www/" + domain + "/current"
	wp := func(args ...string) {
		a := append([]string{"--allow-root", "--path=" + webroot}, args...)
		internal.Run(phpBin, append([]string{"/usr/local/bin/wp"}, a...)...)
	}

	// Install Redis server if not present
	ensureRedis()

	// Install and activate redis-cache plugin
	wp("plugin", "install", "redis-cache", "--activate")

	// Write Redis connection constants into wp-config.php
	wp("config", "set", "WP_REDIS_HOST", "127.0.0.1")
	wp("config", "set", "WP_REDIS_PORT", "6379")
	wp("config", "set", "WP_REDIS_PREFIX", redisPrefix+":")

	// Enable the object cache drop-in
	wp("redis", "enable")

	internal.AppendLog("INFO", fmt.Sprintf("agent wp-redis-enable %s completed", domain))
	internal.PrintJSON(map[string]any{"status": "ok", "redis": "enabled"})
}

// WpRedisDisable deactivates the redis-cache plugin and removes Redis config from wp-config.php.
func WpRedisDisable(domain, phpVersion string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent wp-redis-disable %s %s called", domain, phpVersion))
	validateDomain(domain)
	validateVersion(phpVersion)

	phpBin := "/usr/bin/php" + phpVersion
	webroot := "/var/www/" + domain + "/current"
	wp := func(args ...string) {
		a := append([]string{"--allow-root", "--path=" + webroot}, args...)
		// Use RunShell so non-zero exits (plugin already inactive) don't abort
		internal.RunShell(phpBin + " /usr/local/bin/wp " + joinArgs(a) + " 2>/dev/null || true")
	}

	wp("redis", "disable")
	wp("plugin", "deactivate", "redis-cache")
	wp("config", "delete", "WP_REDIS_HOST", "--quiet")
	wp("config", "delete", "WP_REDIS_PORT", "--quiet")
	wp("config", "delete", "WP_REDIS_PREFIX", "--quiet")

	internal.AppendLog("INFO", fmt.Sprintf("agent wp-redis-disable %s completed", domain))
	internal.PrintJSON(map[string]any{"status": "ok", "redis": "disabled"})
}

// WpCachePurge clears the FastCGI page cache and flushes the Redis object cache.
func WpCachePurge(siteID, domain, phpVersion string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent wp-cache-purge %s %s called", siteID, domain))
	validateSiteID(siteID)
	validateDomain(domain)
	validateVersion(phpVersion)

	cacheDir := "/var/cache/nginx/awanpanel_" + siteID

	// Clear FastCGI page cache files
	internal.RunShell("rm -rf " + cacheDir + "/* 2>/dev/null; true")
	// Recreate directory so nginx doesn't error on next request
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		internal.AppendLog("WARN", fmt.Sprintf("could not recreate cache dir: %v", err))
	}

	// Flush Redis Object Cache (no-op if plugin not active)
	phpBin := "/usr/bin/php" + phpVersion
	webroot := "/var/www/" + domain + "/current"
	internal.RunShell(phpBin + " /usr/local/bin/wp --allow-root --path=" + webroot + " cache flush 2>/dev/null || true")

	internal.AppendLog("INFO", fmt.Sprintf("agent wp-cache-purge %s completed", siteID))
	internal.PrintJSON(map[string]any{
		"status":               "ok",
		"fastcgi_purged":       true,
		"object_cache_flushed": true,
	})
}

// WpCacheDisable removes the nginx cache zone conf file and the cache directory.
// The PHP panel uploads the standard (non-cached) nginx vhost via SFTP separately.
func WpCacheDisable(siteID string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent wp-cache-disable %s called", siteID))
	validateSiteID(siteID)

	// Remove cache zone directive so nginx stops referencing this zone
	cacheConf := "/etc/nginx/conf.d/awanpanel-cache-" + siteID + ".conf"
	os.Remove(cacheConf)

	// Delete cached files
	cacheDir := "/var/cache/nginx/awanpanel_" + siteID
	os.RemoveAll(cacheDir)

	internal.AppendLog("INFO", fmt.Sprintf("agent wp-cache-disable %s completed", siteID))
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// ensureRedis installs redis-server via apt if not already present, then waits for it to be ready.
func ensureRedis() {
	if internal.RunShell("command -v redis-server 2>/dev/null || true") != "" {
		// Already installed — ensure it's running
		internal.RunShell("systemctl start redis-server 2>/dev/null || systemctl start redis 2>/dev/null || true")
		return
	}

	internal.RunApt("install", "-y", "redis-server")
	internal.RunShell("systemctl enable redis-server && systemctl start redis-server")

	// Wait up to 10s for Redis to accept connections
	for i := 0; i < 10; i++ {
		out := internal.RunShell("redis-cli ping 2>/dev/null || true")
		if len(out) >= 4 && out[:4] == "PONG" {
			return
		}
		time.Sleep(time.Second)
	}
	// Not fatal — WP-CLI will surface a connection error if Redis is truly unavailable
}

// validateSiteID ensures siteID is a non-empty numeric string.
func validateSiteID(s string) {
	matched, _ := regexp.MatchString(`^\d+$`, s)
	if !matched {
		internal.PrintError(fmt.Sprintf("invalid site_id: %q — must be numeric", s))
	}
}

// joinArgs shell-quotes a slice of strings and joins them with spaces.
func joinArgs(args []string) string {
	out := ""
	for i, a := range args {
		if i > 0 {
			out += " "
		}
		out += internal.ShellQuote(a)
	}
	return out
}
