package cmd

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/NadxiruL/agent/internal"
)

// ServicesCheck probes installed and running services, returning a JSON map.
func ServicesCheck() {
	internal.AppendLog("INFO", "agent services-check called")

	result := map[string]any{
		"cron":       isServiceActive("cron") || isServiceActive("crond"),
		"supervisor": commandExists("supervisorctl") && isServiceActive("supervisor"),
		"nginx":      commandExists("nginx") && isServiceActive("nginx"),
		"mysql":      (commandExists("mysql") || commandExists("mariadb")) && (isServiceActive("mysql") || isServiceActive("mariadb")),
		"node":       detectNodeVersion(),
		"php":        detectPhpVersions(),
		"redis":      isServiceActive("redis") || isServiceActive("redis-server"),
		"pm2":        commandExists("pm2"),
	}

	internal.AppendLog("INFO", "agent services-check completed")
	internal.PrintJSON(result)
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	if err == nil {
		return true
	}
	// Also search systemDirs explicitly
	for _, dir := range []string{"/usr/local/sbin", "/usr/local/bin", "/usr/sbin", "/usr/bin", "/sbin", "/bin", "/snap/bin"} {
		if _, err2 := exec.LookPath(dir + "/" + name); err2 == nil {
			return true
		}
	}
	return false
}

func isServiceActive(name string) bool {
	cmd := exec.Command("systemctl", "is-active", "--quiet", name)
	return cmd.Run() == nil
}

func detectNodeVersion() string {
	out, err := exec.Command("bash", "-c",
		"export PATH=/usr/local/bin:/usr/bin:/bin:/snap/bin:$HOME/.nvm/versions/node/$(ls $HOME/.nvm/versions/node 2>/dev/null | tail -1)/bin; node --version 2>/dev/null || true").Output()
	if err != nil {
		return ""
	}
	v := strings.TrimSpace(string(out))
	return strings.TrimPrefix(v, "v")
}

func detectPhpVersions() []string {
	out, err := exec.Command("bash", "-c",
		`ls /usr/sbin/php-fpm* 2>/dev/null | sed 's|/usr/sbin/php-fpm||' ; ls /run/php/php*-fpm.sock 2>/dev/null | grep -oP '(?<=php)\d+\.\d+' || true`).Output()
	if err != nil {
		return []string{}
	}

	seen := map[string]bool{}
	var versions []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		v := strings.TrimSpace(line)
		if v != "" && !seen[v] {
			seen[v] = true
			versions = append(versions, v)
		}
	}
	if versions == nil {
		return []string{}
	}
	return versions
}

// CronAdd appends a cron entry for the given user.
func CronAdd(user, expression, command string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent cron-add %s called", user))

	entry := expression + " " + command
	script := fmt.Sprintf(
		`(crontab -u %s -l 2>/dev/null; echo %s) | crontab -u %s -`,
		internal.ShellQuote(user),
		internal.ShellQuote(entry),
		internal.ShellQuote(user),
	)
	internal.RunShell(script)

	internal.AppendLog("INFO", "agent cron-add completed")
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// CronRemove removes matching cron entries for the given user.
func CronRemove(user, command string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent cron-remove %s called", user))

	script := fmt.Sprintf(
		`crontab -u %s -l 2>/dev/null | grep -vF %s | crontab -u %s - 2>/dev/null; true`,
		internal.ShellQuote(user),
		internal.ShellQuote(command),
		internal.ShellQuote(user),
	)
	internal.RunShell(script)

	internal.AppendLog("INFO", "agent cron-remove completed")
	internal.PrintJSON(map[string]any{"status": "ok", "removed": true})
}

// CronList returns current crontab entries for the user as JSON.
func CronList(user string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent cron-list %s called", user))

	script := fmt.Sprintf(`crontab -u %s -l 2>/dev/null || true`, internal.ShellQuote(user))
	out := internal.RunShell(script)

	var entries []map[string]string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Split into expression (5 fields) and command
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		expr := strings.Join(fields[:5], " ")
		cmd := strings.Join(fields[5:], " ")
		entries = append(entries, map[string]string{"expression": expr, "command": cmd})
	}
	if entries == nil {
		entries = []map[string]string{}
	}

	internal.PrintJSON(entries)
}

// SupervisorInstall installs supervisor idempotently.
func SupervisorInstall() {
	internal.AppendLog("INFO", "agent supervisor-install called")

	internal.RunApt("install", "-y", "-q", "supervisor")
	internal.RunShell("systemctl enable supervisor && systemctl start supervisor || true")

	internal.AppendLog("INFO", "agent supervisor-install completed")
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// DaemonAdd writes a supervisor conf and starts the program.
func DaemonAdd(name, user, directory string, processes int, command string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent daemon-add %s called", name))

	conf := fmt.Sprintf(`[program:awanpanel-%s]
command=%s
user=%s
directory=%s
numprocs=%d
autostart=true
autorestart=true
startretries=3
redirect_stderr=true
stdout_logfile=/var/log/supervisor/awanpanel-%s.log
`, name, command, user, directory, processes, name)

	confPath := fmt.Sprintf("/etc/supervisor/conf.d/awanpanel-%s.conf", name)
	script := fmt.Sprintf(
		"cat > %s << 'SUPERVISOREOF'\n%sSUPERVISOReof\n"+
			"supervisorctl reread && supervisorctl update && supervisorctl start awanpanel-%s:* 2>/dev/null || true",
		confPath, conf, name,
	)
	// Use a heredoc-safe approach
	writeScript := "cat > " + confPath + " <<'AWANEOF'\n" + conf + "AWANEOF\n"
	writeScript += "supervisorctl reread && supervisorctl update && supervisorctl start awanpanel-" + name + ":* 2>/dev/null || true"
	_ = script
	internal.RunShell(writeScript)

	internal.AppendLog("INFO", fmt.Sprintf("agent daemon-add %s completed", name))
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// DaemonRemove stops and removes a supervisor program.
func DaemonRemove(name string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent daemon-remove %s called", name))

	script := fmt.Sprintf(
		`supervisorctl stop awanpanel-%s:* 2>/dev/null || true
rm -f /etc/supervisor/conf.d/awanpanel-%s.conf
supervisorctl reread && supervisorctl update 2>/dev/null || true`,
		name, name,
	)
	internal.RunShell(script)

	internal.AppendLog("INFO", fmt.Sprintf("agent daemon-remove %s completed", name))
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// DaemonRestart restarts a supervisor program.
func DaemonRestart(name string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent daemon-restart %s called", name))

	script := fmt.Sprintf(`supervisorctl restart awanpanel-%s:* 2>/dev/null || supervisorctl start awanpanel-%s:* 2>/dev/null || true`, name, name)
	internal.RunShell(script)

	internal.AppendLog("INFO", fmt.Sprintf("agent daemon-restart %s completed", name))
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// DaemonStatus returns the status of a supervisor program.
func DaemonStatus(name string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent daemon-status %s called", name))

	out, _ := exec.Command("supervisorctl", "status", "awanpanel-"+name+":*").Output()
	outStr := strings.ToLower(string(out))

	status := "stopped"
	if strings.Contains(outStr, "running") {
		status = "running"
	} else if strings.Contains(outStr, "fatal") || strings.Contains(outStr, "error") {
		status = "error"
	}

	internal.PrintJSON(map[string]any{"status": status})
}

// SshKeyAdd ensures a public key is present in the user's authorized_keys.
func SshKeyAdd(osUser, publicKey string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent ssh-key-add %s called", osUser))

	script := fmt.Sprintf(
		`HOME=$(eval echo ~%s)
SSHDIR="$HOME/.ssh"
AUTHKEYS="$SSHDIR/authorized_keys"
mkdir -p "$SSHDIR"
chmod 700 "$SSHDIR"
touch "$AUTHKEYS"
chmod 600 "$AUTHKEYS"
if ! grep -qF %s "$AUTHKEYS" 2>/dev/null; then
    echo %s >> "$AUTHKEYS"
    echo '{"status":"ok","added":true}'
else
    echo '{"status":"ok","added":false}'
fi`,
		osUser,
		internal.ShellQuote(publicKey),
		internal.ShellQuote(publicKey),
	)
	out := internal.RunShell(script)
	// Output the last JSON line
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "{") {
			fmt.Print(line)
			return
		}
	}
	internal.PrintJSON(map[string]any{"status": "ok", "added": false})
}

// SshKeyRemove removes a key matching the given fingerprint from authorized_keys.
func SshKeyRemove(osUser, fingerprint string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent ssh-key-remove %s called", osUser))

	script := fmt.Sprintf(
		`HOME=$(eval echo ~%s)
AUTHKEYS="$HOME/.ssh/authorized_keys"
if [ ! -f "$AUTHKEYS" ]; then
    echo '{"status":"ok","removed":false}'
    exit 0
fi
TMPFILE=$(mktemp)
while IFS= read -r line || [[ -n "$line" ]]; do
    if [ -n "$line" ]; then
        TMPKEY=$(mktemp)
        echo "$line" > "$TMPKEY"
        FP=$(ssh-keygen -lf "$TMPKEY" 2>/dev/null | awk '{print $2}')
        rm -f "$TMPKEY"
        if [ "$FP" != %s ]; then
            echo "$line" >> "$TMPFILE"
        fi
    fi
done < "$AUTHKEYS"
mv "$TMPFILE" "$AUTHKEYS"
chmod 600 "$AUTHKEYS"
echo '{"status":"ok","removed":true}'`,
		osUser,
		internal.ShellQuote(fingerprint),
	)
	out := internal.RunShell(script)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "{") {
			fmt.Print(line)
			return
		}
	}
	internal.PrintJSON(map[string]any{"status": "ok", "removed": false})
}

// SshKeyList returns authorized_keys entries for the given OS user.
func SshKeyList(osUser string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent ssh-key-list %s called", osUser))

	script := fmt.Sprintf(
		`HOME=$(eval echo ~%s)
AUTHKEYS="$HOME/.ssh/authorized_keys"
if [ ! -f "$AUTHKEYS" ]; then exit 0; fi
cat "$AUTHKEYS"`,
		osUser,
	)
	out := internal.RunShell(script)

	type keyEntry struct {
		Fingerprint string `json:"fingerprint"`
		Comment     string `json:"comment"`
		Type        string `json:"type"`
	}
	var entries []keyEntry
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		keyType := ""
		comment := ""
		if len(parts) >= 1 {
			keyType = parts[0]
		}
		if len(parts) >= 3 {
			comment = parts[2]
		}
		// Get fingerprint
		fp := ""
		tmpOut, err := exec.Command("bash", "-c", "echo "+internal.ShellQuote(line)+" | ssh-keygen -lf /dev/stdin 2>/dev/null | awk '{print $2}'").Output()
		if err == nil {
			fp = strings.TrimSpace(string(tmpOut))
		}
		entries = append(entries, keyEntry{Fingerprint: fp, Comment: comment, Type: keyType})
	}

	data, _ := json.Marshal(entries)
	fmt.Print(string(data))
}

// FirewallStatus returns UFW status.
func FirewallStatus() {
	internal.AppendLog("INFO", "agent firewall-status called")

	out, err := exec.Command("ufw", "status", "verbose").Output()
	enabled := false
	if err == nil {
		enabled = strings.Contains(string(out), "Status: active")
	}

	internal.PrintJSON(map[string]any{"enabled": enabled})
}

// FirewallEnable enables UFW after ensuring SSH is allowed.
func FirewallEnable() {
	internal.AppendLog("INFO", "agent firewall-enable called")

	internal.RunShell("ufw allow 22/tcp && echo 'y' | ufw --force enable")

	internal.AppendLog("INFO", "agent firewall-enable completed")
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// FirewallDisable disables UFW.
func FirewallDisable() {
	internal.AppendLog("INFO", "agent firewall-disable called")

	internal.RunShell("ufw --force disable")

	internal.AppendLog("INFO", "agent firewall-disable completed")
	internal.PrintJSON(map[string]any{"status": "ok"})
}

// FirewallAllow adds an allow rule.
func FirewallAllow(port, protocol, from string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent firewall-allow %s/%s from %s called", port, protocol, from))

	rule := buildUfwRule("allow", port, protocol, from)
	internal.RunShell("ufw " + rule)

	internal.PrintJSON(map[string]any{"status": "ok", "rule": rule})
}

// FirewallDeny adds a deny rule.
func FirewallDeny(port, protocol, from string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent firewall-deny %s/%s from %s called", port, protocol, from))

	rule := buildUfwRule("deny", port, protocol, from)
	internal.RunShell("ufw " + rule)

	internal.PrintJSON(map[string]any{"status": "ok", "rule": rule})
}

// FirewallDelete removes a rule.
func FirewallDelete(port, protocol, ruleType, from string) {
	internal.AppendLog("INFO", fmt.Sprintf("agent firewall-delete %s/%s called", port, protocol))

	rule := buildUfwRule(ruleType, port, protocol, from)
	internal.RunShell("ufw delete " + rule + " 2>/dev/null || true")

	internal.PrintJSON(map[string]any{"status": "ok", "deleted": true})
}

func buildUfwRule(ruleType, port, protocol, from string) string {
	var parts []string
	parts = append(parts, ruleType)
	if from != "" && from != "any" {
		parts = append(parts, "from", from, "to any")
	}
	parts = append(parts, "port", port)
	if protocol != "any" {
		parts = append(parts, "proto", protocol)
	}
	return strings.Join(parts, " ")
}
