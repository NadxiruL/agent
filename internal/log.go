package internal

import (
	"fmt"
	"os"
	"time"
)

const logFile = "/var/log/awanpanel-agent.log"

// AppendLog writes a timestamped line to the agent log file.
func AppendLog(level, message string) {
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  [%s]  %s\n", time.Now().Format("2006-01-02 15:04:05"), level, message)
}
