package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// HealthResult menampung hasil satu pemeriksaan kesehatan sistem.
type HealthResult struct {
	Name    string
	Value   float64
	Unit    string
	OK      bool
	Message string
}

// checkDiskUsage membaca persentase pemakaian disk root ("/") memakai perintah `df`.
// Pendekatan ini dipilih karena portable di berbagai distro Linux (Ubuntu, AlmaLinux, Rocky, CentOS)
// tanpa perlu parsing /proc yang formatnya bisa berbeda antar kernel.
func checkDiskUsage(thresholdPercent float64) (HealthResult, error) {
	out, err := exec.Command("df", "--output=pcent", "/").Output()
	if err != nil {
		return HealthResult{}, fmt.Errorf("gagal menjalankan df: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 {
		return HealthResult{}, fmt.Errorf("output df tidak sesuai format")
	}

	raw := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(lines[1]), "%"))
	pct, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return HealthResult{}, fmt.Errorf("gagal parsing persentase disk: %w", err)
	}

	res := HealthResult{Name: "Disk usage (/)", Value: pct, Unit: "%"}
	res.OK = pct < thresholdPercent
	if !res.OK {
		res.Message = fmt.Sprintf("melebihi ambang batas %.1f%%", thresholdPercent)
	}
	return res, nil
}

// checkMemUsage menghitung persentase pemakaian RAM dari /proc/meminfo.
func checkMemUsage(thresholdPercent float64) (HealthResult, error) {
	f, err := exec.Command("sh", "-c", "cat /proc/meminfo").Output()
	if err != nil {
		return HealthResult{}, fmt.Errorf("gagal membaca /proc/meminfo: %w", err)
	}

	var total, available float64
	scanner := bufio.NewScanner(strings.NewReader(string(f)))
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			total, _ = strconv.ParseFloat(fields[1], 64)
		case "MemAvailable:":
			available, _ = strconv.ParseFloat(fields[1], 64)
		}
	}

	if total == 0 {
		return HealthResult{}, fmt.Errorf("tidak dapat membaca MemTotal")
	}

	usedPercent := (1 - (available / total)) * 100
	res := HealthResult{Name: "Memory usage", Value: usedPercent, Unit: "%"}
	res.OK = usedPercent < thresholdPercent
	if !res.OK {
		res.Message = fmt.Sprintf("melebihi ambang batas %.1f%%", thresholdPercent)
	}
	return res, nil
}

// checkCPULoad mengambil load average 1 menit sebagai indikator beban CPU.
// Load average dibagi jumlah core agar hasilnya sebanding dengan threshold persentase.
func checkCPULoad(thresholdPercent float64) (HealthResult, error) {
	out, err := exec.Command("sh", "-c", "cat /proc/loadavg").Output()
	if err != nil {
		return HealthResult{}, fmt.Errorf("gagal membaca /proc/loadavg: %w", err)
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return HealthResult{}, fmt.Errorf("format loadavg tidak dikenali")
	}
	load1, _ := strconv.ParseFloat(fields[0], 64)

	cpuOut, err := exec.Command("sh", "-c", "nproc").Output()
	cores := 1.0
	if err == nil {
		if c, perr := strconv.ParseFloat(strings.TrimSpace(string(cpuOut)), 64); perr == nil && c > 0 {
			cores = c
		}
	}

	pct := (load1 / cores) * 100
	res := HealthResult{Name: "CPU load (1 min avg)", Value: pct, Unit: "%"}
	res.OK = pct < thresholdPercent
	if !res.OK {
		res.Message = fmt.Sprintf("melebihi ambang batas %.1f%%", thresholdPercent)
	}
	return res, nil
}

// checkService memeriksa status sebuah service systemd (aktif/tidak).
func checkService(name string) HealthResult {
	out, err := exec.Command("systemctl", "is-active", name).Output()
	status := strings.TrimSpace(string(out))

	res := HealthResult{Name: fmt.Sprintf("Service: %s", name)}
	if err == nil && status == "active" {
		res.OK = true
		res.Message = "active"
	} else {
		res.OK = false
		if status == "" {
			status = "unknown"
		}
		res.Message = status
	}
	return res
}
