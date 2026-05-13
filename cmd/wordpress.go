package cmd

import (
	"fmt"
	"os"

	"github.com/awanpanel/agent/internal"
)

func WpInstall(domain, phpVersion, dbName, dbUser, dbPass, title, adminUser, adminEmail, adminPass string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent wp-install %s called", domain))
	validateDomain(domain)
	validateVersion(phpVersion)
	validateIdentifier(dbName)
	validateIdentifier(dbUser)

	webroot := "/var/www/" + domain + "/current"
	os.MkdirAll(webroot, 0755)

	phpBin := "/usr/bin/php" + phpVersion

	internal.Run(phpBin, "/usr/local/bin/wp", "--allow-root", "core", "download",
		"--path="+webroot,
		"--locale=en_US",
	)
	internal.Run(phpBin, "/usr/local/bin/wp", "--allow-root", "config", "create",
		"--path="+webroot,
		"--dbname="+dbName,
		"--dbuser="+dbUser,
		"--dbpass="+dbPass,
		"--dbhost=127.0.0.1",
	)
	internal.Run(phpBin, "/usr/local/bin/wp", "--allow-root", "core", "install",
		"--path="+webroot,
		"--url=http://"+domain,
		"--title="+title,
		"--admin_user="+adminUser,
		"--admin_email="+adminEmail,
		"--admin_password="+adminPass,
		"--skip-email",
	)
	internal.Run("chown", "-R", "www-data:www-data", webroot)

	internal.AppendLog("INFO", fmt.Sprintf("agent wp-install %s completed", domain))
	internal.PrintJSON(map[string]any{
		"status":       "ok",
		"domain":       domain,
		"wp_admin_url": "http://" + domain + "/wp-admin",
	})
}
