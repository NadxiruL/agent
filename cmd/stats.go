package cmd

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/awanpanel/agent/internal"
)

func Stats() {
	internal.AppendLog("INFO", "agent stats called")
	internal.PrintJSON(map[string]any{
		"cpu_percent":   cpuPercent(),
		"ram_used_mb":   ramUsedMB(),
		"ram_total_mb":  ramTotalMB(),
		"disk_used_gb":  diskUsedGB(),
		"disk_total_gb": diskTotalGB(),
		"load_avg":      loadAverage(),
		"pm2_count":     pm2Count(),
	})
	internal.AppendLog("INFO", "agent stats completed")
}

type cpuStat struct {
	user, nice, system, idle, iowait, irq, softirq int64
}

func readCPUStat() cpuStat {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return cpuStat{}
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "cpu ") {
			parts := strings.Fields(line)
			if len(parts) >= 8 {
				var s cpuStat
				s.user, _ = strconv.ParseInt(parts[1], 10, 64)
				s.nice, _ = strconv.ParseInt(parts[2], 10, 64)
				s.system, _ = strconv.ParseInt(parts[3], 10, 64)
				s.idle, _ = strconv.ParseInt(parts[4], 10, 64)
				s.iowait, _ = strconv.ParseInt(parts[5], 10, 64)
				s.irq, _ = strconv.ParseInt(parts[6], 10, 64)
				s.softirq, _ = strconv.ParseInt(parts[7], 10, 64)
				return s
			}
		}
	}
	return cpuStat{}
}

func cpuPercent() float64 {
	s1 := readCPUStat()
	time.Sleep(1 * time.Second)
	s2 := readCPUStat()

	total1 := s1.user + s1.nice + s1.system + s1.idle + s1.iowait + s1.irq + s1.softirq
	total2 := s2.user + s2.nice + s2.system + s2.idle + s2.iowait + s2.irq + s2.softirq
	dtotal := total2 - total1
	didle := s2.idle - s1.idle

	if dtotal == 0 {
		return 0.0
	}
	return float64(dtotal-didle) / float64(dtotal) * 100
}

func ramUsedMB() int {
	total := readMemField("MemTotal")
	avail := readMemField("MemAvailable")
	return (total - avail) / 1024
}

func ramTotalMB() int {
	return readMemField("MemTotal") / 1024
}

func diskUsedGB() int {
	out := internal.RunShell(`df -BG / | awk 'NR==2 { gsub(/G/,""); print $3 }'`)
	val, _ := strconv.Atoi(strings.TrimSpace(out))
	return val
}

func diskTotalGB() int {
	out := internal.RunShell(`df -BG / | awk 'NR==2 { gsub(/G/,""); print $2 }'`)
	val, _ := strconv.Atoi(strings.TrimSpace(out))
	return val
}

func loadAverage() [3]float64 {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return [3]float64{}
	}
	parts := strings.Fields(string(data))
	if len(parts) < 3 {
		return [3]float64{}
	}
	var avg [3]float64
	for i := range 3 {
		avg[i], _ = strconv.ParseFloat(parts[i], 64)
	}
	return avg
}

func pm2Count() int {
	if _, err := exec.LookPath("pm2"); err != nil {
		return 0
	}
	out := internal.RunShell(`pm2 jlist 2>/dev/null | python3 -c "import sys,json; print(len(json.load(sys.stdin)))" 2>/dev/null || echo 0`)
	val, _ := strconv.Atoi(strings.TrimSpace(out))
	return val
}
