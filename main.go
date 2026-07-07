// SysGuard - CLI monitoring & backup automation sederhana untuk server Linux.
//
// Dibuat sebagai portofolio yang mendemonstrasikan:
//   - Administrasi Linux (cek CPU, memory, disk, status service systemd)
//   - Administrasi MySQL dasar (backup otomatis + rotasi)
//   - Troubleshooting & dokumentasi (logging terstruktur ke file)
//
// Penggunaan:
//
//	sysguard check              -> jalankan health check sekali, tampilkan ke layar
//	sysguard backup             -> jalankan backup MySQL sekali
//	sysguard monitor --interval 60  -> jalankan health check berulang tiap N detik
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg, err := LoadConfig("config.json")
	if err != nil {
		log.Fatalf("gagal load konfigurasi: %v", err)
	}

	logFile, err := os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatalf("gagal membuka log file: %v", err)
	}
	defer logFile.Close()
	logger := log.New(logFile, "", log.LstdFlags)

	switch os.Args[1] {
	case "check":
		runHealthCheck(cfg, logger, true)
	case "backup":
		runBackup(cfg, logger)
	case "monitor":
		monitorCmd := flag.NewFlagSet("monitor", flag.ExitOnError)
		interval := monitorCmd.Int("interval", 60, "interval pengecekan dalam detik")
		monitorCmd.Parse(os.Args[2:])
		runMonitorLoop(cfg, logger, *interval)
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`SysGuard - CLI monitoring & backup automation

Penggunaan:
  sysguard check                    Jalankan health check sekali
  sysguard backup                   Jalankan backup MySQL sekali
  sysguard monitor --interval 60    Jalankan health check berulang tiap N detik

Konfigurasi dibaca dari config.json di direktori kerja saat ini.`)
}

// runHealthCheck menjalankan seluruh pemeriksaan (CPU, memory, disk, service)
// lalu mencetak hasilnya ke stdout (jika verbose) dan mencatat ke log file.
func runHealthCheck(cfg *Config, logger *log.Logger, verbose bool) {
	var results []HealthResult

	if r, err := checkCPULoad(cfg.Thresholds.CPUPercent); err == nil {
		results = append(results, r)
	} else {
		logger.Printf("ERROR cek CPU: %v", err)
	}

	if r, err := checkMemUsage(cfg.Thresholds.MemPercent); err == nil {
		results = append(results, r)
	} else {
		logger.Printf("ERROR cek memory: %v", err)
	}

	if r, err := checkDiskUsage(cfg.Thresholds.DiskPercent); err == nil {
		results = append(results, r)
	} else {
		logger.Printf("ERROR cek disk: %v", err)
	}

	for _, svc := range cfg.Services {
		results = append(results, checkService(svc))
	}

	anyProblem := false
	for _, r := range results {
		status := "OK"
		if !r.OK {
			status = "WARNING"
			anyProblem = true
		}

		var line string
		if r.Unit != "" {
			line = fmt.Sprintf("[%s] %s: %.1f%s %s", status, r.Name, r.Value, r.Unit, r.Message)
		} else {
			line = fmt.Sprintf("[%s] %s: %s", status, r.Name, r.Message)
		}

		if verbose {
			fmt.Println(line)
		}
		logger.Println(line)
	}

	if anyProblem {
		logger.Println("--- Ditemukan satu atau lebih kondisi WARNING pada pengecekan ini ---")
		if verbose {
			fmt.Println("\n⚠ Ada kondisi yang perlu diperhatikan, lihat log untuk detail.")
		}
	}
}

func runBackup(cfg *Config, logger *log.Logger) {
	path, err := runMySQLBackup(cfg)
	if err != nil {
		logger.Printf("ERROR backup: %v", err)
		fmt.Printf("Backup gagal: %v\n", err)
		os.Exit(1)
	}
	msg := fmt.Sprintf("Backup berhasil disimpan di: %s", path)
	logger.Println(msg)
	fmt.Println(msg)
}

func runMonitorLoop(cfg *Config, logger *log.Logger, intervalSeconds int) {
	fmt.Printf("SysGuard monitor berjalan, interval %ds. Tekan Ctrl+C untuk berhenti.\n", intervalSeconds)
	logger.Printf("--- Monitor dimulai, interval %ds ---", intervalSeconds)

	ticker := time.NewTicker(time.Duration(intervalSeconds) * time.Second)
	defer ticker.Stop()

	runHealthCheck(cfg, logger, true)
	for range ticker.C {
		fmt.Println("---")
		runHealthCheck(cfg, logger, true)
	}
}
