package cmd

import (
	"bufio"
	"os"
	"strconv"
	"strings"

	"github.com/awanpanel/agent/internal"
)

func Info(version string) {
	internal.AppendLog("INFO", "agent info called")
	internal.PrintJSON(map[string]any{
		"os":            readOS(),
		"cpu_cores":     readCPUCores(),
		"ram_mb":        readRAMMB(),
		"disk_gb":       readDiskGB(),
		"uptime":        readUptime(),
		"agent_version": version,
	})
	internal.AppendLog("INFO", "agent info completed")
}

func readOS() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return "Unknown"
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			val := strings.TrimPrefix(line, "PRETTY_NAME=")
			return strings.Trim(val, `"`)
		}
	}
	return "Unknown"
}

func readCPUCores() int {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return 1
	}
	defer f.Close()

	count := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "processor") {
			count++
		}
	}
	if count == 0 {
		return 1
	}
	return count
}

func readRAMMB() int {
	return readMemField("MemTotal") / 1024
}

func readDiskGB() int {
	out := internal.RunShell(`df -BG / | awk 'NR==2 { gsub(/G/,""); print $2 }'`)
	val, _ := strconv.Atoi(strings.TrimSpace(out))
	return val
}

func readUptime() int {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	parts := strings.Fields(string(data))
	if len(parts) == 0 {
		return 0
	}
	f, _ := strconv.ParseFloat(parts[0], 64)
	return int(f)
}

// readMemField reads a kB value from /proc/meminfo by field name.
func readMemField(field string) int {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, field+":") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				val, _ := strconv.Atoi(parts[1])
				return val
			}
		}
	}
	return 0
}
