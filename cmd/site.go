package cmd

import (
	"fmt"
	"os"
	"regexp"

	"github.com/awanpanel/agent/internal"
)

func SiteCreate(domain, siteType string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent site-create %s %s called", domain, siteType))
	validateDomain(domain)
	validateSiteType(siteType)

	webroot := "/var/www/" + domain

	os.MkdirAll(webroot+"/releases", 0755)
	os.MkdirAll(webroot+"/current", 0755)

	os.WriteFile(
		webroot+"/current/index.html",
		[]byte(fmt.Sprintf("<html><body><h1>%s — deploying…</h1></body></html>", domain)),
		0644,
	)

	vhost := fmt.Sprintf(`server {
    listen 80;
    server_name %s;
    root %s/current;
    index index.html index.php;
    location / { try_files $uri $uri/ =404; }
}
`, domain, webroot)

	os.WriteFile("/etc/nginx/sites-available/"+domain, []byte(vhost), 0644)
	os.Remove("/etc/nginx/sites-enabled/" + domain)
	os.Symlink("/etc/nginx/sites-available/"+domain, "/etc/nginx/sites-enabled/"+domain)
	internal.RunShell("nginx -t && nginx -s reload")

	internal.AppendLog("INFO", fmt.Sprintf("agent site-create %s %s completed", domain, siteType))
	internal.PrintJSON(map[string]any{
		"status":  "ok",
		"message": fmt.Sprintf("Site %s (%s) created", domain, siteType),
	})
}

func SiteDelete(domain string) {
	internal.AppendLog("INFO", "agent site-delete "+domain+" called")
	validateDomain(domain)

	os.Remove("/etc/nginx/sites-enabled/" + domain)
	os.Remove("/etc/nginx/sites-available/" + domain)
	os.RemoveAll("/var/www/" + domain)

	internal.RunShell("nginx -s reload 2>/dev/null || true")

	internal.AppendLog("INFO", "agent site-delete "+domain+" completed")
	internal.PrintJSON(map[string]any{
		"status":  "ok",
		"message": fmt.Sprintf("Site %s deleted", domain),
	})
}

func validateDomain(d string) {
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9][a-zA-Z0-9\-\.]+[a-zA-Z0-9]$`, d)
	if !matched {
		internal.PrintError(fmt.Sprintf("invalid domain: %q", d))
	}
}

func validateSiteType(t string) {
	switch t {
	case "php", "node", "static", "wordpress":
		// valid
	default:
		internal.PrintError(fmt.Sprintf("invalid site type: %q — must be php, node, static, or wordpress", t))
	}
}
