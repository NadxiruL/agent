package cmd

import (
	"fmt"
	"regexp"

	"github.com/awanpanel/agent/internal"
)

func InstallNode(version string) {
	internal.AppendLog("INFO", "agent install-node "+version+" called")
	validateVersion(version)

	nvmVersion := "0.39.7"
	internal.RunShell(fmt.Sprintf(`curl -fsSL https://raw.githubusercontent.com/nvm-sh/nvm/v%s/install.sh | bash`, nvmVersion))
	internal.RunShell(fmt.Sprintf(
		`export NVM_DIR="/root/.nvm" && source "$NVM_DIR/nvm.sh" && nvm install %s && nvm alias default %s && nvm use default`,
		version, version,
	))
	internal.RunShell(`export NVM_DIR="/root/.nvm" && source "$NVM_DIR/nvm.sh" && npm install -g pm2`)
	internal.RunShell("pm2 startup systemd -u root --hp /root")
	internal.RunShell("systemctl enable pm2-root 2>/dev/null || true")

	internal.AppendLog("INFO", "agent install-node "+version+" completed")
	internal.PrintJSON(map[string]any{"status": "ok", "message": fmt.Sprintf("Node %s, npm and PM2 installed", version)})
}

// validateVersion rejects anything that isn't a plain version like "8.2" or "20".
func validateVersion(v string) {
	matched, _ := regexp.MatchString(`^[0-9]+(\.[0-9]+)?$`, v)
	if !matched {
		internal.PrintError(fmt.Sprintf("invalid version: %q", v))
	}
}
