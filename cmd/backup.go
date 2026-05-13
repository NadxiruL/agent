package cmd

import (
	"fmt"
	"os"

	"github.com/awanpanel/agent/internal"
)

func DbBackup(dbName, dbUser, dbPass, outputPath string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent db-backup %s %s called", dbName, dbUser))

	// Use mysqldump piped through gzip; handle both mysql and mariadb clients.
	// The password is passed via environment variable to avoid shell history leakage.
	script := fmt.Sprintf(
		`MYSQLDUMP=$(command -v mysqldump 2>/dev/null || command -v mariadb-dump 2>/dev/null)
if [ -z "$MYSQLDUMP" ]; then echo 'mysqldump not found' >&2; exit 1; fi
MYSQL_PWD=%s $MYSQLDUMP --single-transaction --routines --triggers %s | gzip > %s`,
		internal.ShellQuote(dbPass),
		internal.ShellQuote(dbName),
		internal.ShellQuote(outputPath),
	)
	internal.RunShell(script)

	info, err := os.Stat(outputPath)
	if err != nil {
		internal.PrintError("backup file not found after dump: " + err.Error())
		return
	}

	internal.AppendLog("INFO", fmt.Sprintf("agent db-backup %s completed", dbName))
	internal.PrintJSON(map[string]any{
		"status":     "ok",
		"size_bytes": info.Size(),
		"path":       outputPath,
	})
}

func SiteBackup(domain, outputPath string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent site-backup %s called", domain))
	validateDomain(domain)

	webroot := "/var/www/" + domain + "/current"

	script := fmt.Sprintf(
		`tar --exclude=./node_modules --exclude=./vendor --exclude=./.git -czf %s -C %s .`,
		internal.ShellQuote(outputPath),
		internal.ShellQuote(webroot),
	)
	internal.RunShell(script)

	info, err := os.Stat(outputPath)
	if err != nil {
		internal.PrintError("backup file not found after tar: " + err.Error())
		return
	}

	internal.AppendLog("INFO", fmt.Sprintf("agent site-backup %s completed", domain))
	internal.PrintJSON(map[string]any{
		"status":     "ok",
		"size_bytes": info.Size(),
		"path":       outputPath,
	})
}
