package cmd

import (
	"fmt"
	"regexp"

	"github.com/NadxiruL/agent/internal"
)

func DbCreate(name, user, pass string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent db-create %s %s called", name, user))
	validateIdentifier(name)
	validateIdentifier(user)

	// name/user are [a-zA-Z0-9_]+; pass is auto-generated alphanumeric — safe in these shell strings.
	// command -v lets bash find mysql/mariadb regardless of install location.
	script := "MYSQL=$(command -v mysql 2>/dev/null || command -v mariadb 2>/dev/null)\n" +
		"if [ -z \"$MYSQL\" ]; then echo 'mysql/mariadb client not found' >&2; exit 1; fi\n" +
		"$MYSQL -e 'CREATE DATABASE IF NOT EXISTS `" + name + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;'\n" +
		"$MYSQL -e \"CREATE USER IF NOT EXISTS '" + user + "'@'localhost' IDENTIFIED BY '" + pass + "';\"\n" +
		"$MYSQL -e \"ALTER USER '" + user + "'@'localhost' IDENTIFIED BY '" + pass + "';\"\n" +
		"$MYSQL -e 'GRANT ALL PRIVILEGES ON `" + name + "`.* TO `" + user + "`@`localhost`;'\n" +
		"$MYSQL -e 'FLUSH PRIVILEGES;'\n"
	internal.RunShell(script)

	internal.AppendLog("INFO", fmt.Sprintf("agent db-create %s completed", name))
	internal.PrintJSON(map[string]any{"status": "ok", "database": name, "user": user})
}

// validateIdentifier allows only alphanumeric and underscore to prevent SQL injection.
func validateIdentifier(s string) {
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, s)
	if !matched {
		internal.PrintError(fmt.Sprintf("invalid identifier: %q", s))
	}
}
