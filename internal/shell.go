package internal

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// systemDirs are searched in order when resolving a bare command name.
var systemDirs = []string{
	"/usr/local/sbin",
	"/usr/local/bin",
	"/usr/sbin",
	"/usr/bin",
	"/sbin",
	"/bin",
}

// resolveBin returns the absolute path for a command, searching systemDirs.
// Falls back to the original name so exec.Command can surface a clear error.
func resolveBin(name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	for _, dir := range systemDirs {
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return name
}

// ShellQuote wraps s in single quotes and escapes any single quotes within.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

// Run executes a command and returns stdout. Calls PrintError and exits on failure.
func Run(name string, args ...string) string {
	cmd := exec.Command(resolveBin(name), args...)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut

	if err := cmd.Run(); err != nil {
		msg := errOut.String()
		if msg == "" {
			msg = err.Error()
		}
		PrintError(fmt.Sprintf("command '%s' failed: %s", name, msg))
	}

	return out.String()
}

// RunShell runs a full shell string, supporting pipes and &&.
// PATH is set explicitly because the agent inherits the minimal SSH session
// environment and bash -c does not source profile files.
func RunShell(command string) string {
	const path = "export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin:/snap/bin; "
	return Run("bash", "-c", path+command)
}

// RunApt runs apt-get inside a single shell script that first waits for any
// existing apt/dpkg locks to clear, force-kills stale holders, then executes
// apt-get — all without returning to Go between steps so no new process can
// grab the lock in the gap.
func RunApt(args ...string) string {
	// Shell-quote each argument so the assembled command is safe.
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = "'" + strings.ReplaceAll(a, "'", `'"'"'`) + "'"
	}

	script := `
export DEBIAN_FRONTEND=noninteractive
systemctl stop unattended-upgrades apt-daily.service apt-daily-upgrade.service 2>/dev/null || true
systemctl disable apt-daily.timer apt-daily-upgrade.timer 2>/dev/null || true
for i in $(seq 1 20); do
    fuser /var/lib/apt/lists/lock /var/lib/dpkg/lock-frontend /var/lib/dpkg/lock /var/cache/apt/archives/lock >/dev/null 2>&1 || break
    echo "Waiting for apt lock (attempt $i/20)..."
    sleep 3
done
fuser -k /var/lib/apt/lists/lock /var/lib/dpkg/lock-frontend /var/lib/dpkg/lock /var/cache/apt/archives/lock 2>/dev/null || true
sleep 1
rm -f /var/lib/apt/lists/lock /var/lib/dpkg/lock /var/lib/dpkg/lock-frontend /var/cache/apt/archives/lock
dpkg --configure -a 2>/dev/null || true
apt-get -o DPkg::Lock::Timeout=120 ` + strings.Join(quoted, " ")

	return RunShell(script)
}
