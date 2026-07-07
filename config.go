package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config menampung seluruh pengaturan SysGuard yang dibaca dari config.json
type Config struct {
	Thresholds struct {
		CPUPercent  float64 `json:"cpu_percent"`
		MemPercent  float64 `json:"mem_percent"`
		DiskPercent float64 `json:"disk_percent"`
	} `json:"thresholds"`

	Services []string `json:"services"`

	MySQL struct {
		Enabled    bool   `json:"enabled"`
		User       string `json:"user"`
		Password   string `json:"password"`
		Database   string `json:"database"`
		BackupDir  string `json:"backup_dir"`
		KeepLatest int    `json:"keep_latest"`
	} `json:"mysql"`

	LogFile string `json:"log_file"`
}

// LoadConfig membaca dan mem-parsing file konfigurasi JSON dari path yang diberikan.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("gagal parsing config: %w", err)
	}

	// Nilai default jika tidak diset di config.yaml
	if cfg.LogFile == "" {
		cfg.LogFile = "sysguard.log"
	}
	if cfg.MySQL.KeepLatest == 0 {
		cfg.MySQL.KeepLatest = 7
	}

	return &cfg, nil
}
