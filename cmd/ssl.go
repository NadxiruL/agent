package cmd

import (
	"os"

	"github.com/awanpanel/agent/internal"
)

func SslInstall(domain string) {
	internal.AppendLog("INFO", "agent ssl-install "+domain+" called")
	validateDomain(domain)

	os.Setenv("DEBIAN_FRONTEND", "noninteractive")
	internal.RunApt("install", "-y", "-qq", "certbot", "python3-certbot-nginx")
	internal.RunShell("certbot --nginx" +
		" --non-interactive" +
		" --agree-tos" +
		" --redirect" +
		" --email admin@" + domain +
		" -d " + domain)

	internal.AppendLog("INFO", "agent ssl-install "+domain+" completed")
	internal.PrintJSON(map[string]any{"status": "ok", "domain": domain})
}
