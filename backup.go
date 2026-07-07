package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"time"
)

// runMySQLBackup menjalankan mysqldump ke file terkompresi gzip dengan nama
// berbasis timestamp, lalu memanggil rotateBackups untuk membersihkan backup lama.
func runMySQLBackup(cfg *Config) (string, error) {
	if !cfg.MySQL.Enabled {
		return "", fmt.Errorf("backup MySQL tidak diaktifkan di config.yaml")
	}

	if err := os.MkdirAll(cfg.MySQL.BackupDir, 0o755); err != nil {
		return "", fmt.Errorf("gagal membuat folder backup: %w", err)
	}

	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("%s-%s.sql.gz", cfg.MySQL.Database, timestamp)
	fullPath := filepath.Join(cfg.MySQL.BackupDir, filename)

	// Pipe mysqldump ke gzip. Password dilewatkan lewat env var MYSQL_PWD
	// agar tidak muncul di daftar proses (ps aux), lebih aman dibanding -p inline.
	// "set -o pipefail" WAJIB di sini: tanpa ini, shell hanya mengecek exit code
	// dari perintah terakhir (gzip), sehingga kegagalan mysqldump di awal pipe
	// tidak akan terdeteksi dan backup kosong/rusak akan dianggap "berhasil".
	cmdStr := fmt.Sprintf("set -o pipefail; mysqldump -u %s %s | gzip > %s",
		cfg.MySQL.User, cfg.MySQL.Database, fullPath)

	cmd := exec.Command("bash", "-c", cmdStr)
	cmd.Env = append(os.Environ(), fmt.Sprintf("MYSQL_PWD=%s", cfg.MySQL.Password))

	if out, err := cmd.CombinedOutput(); err != nil {
		os.Remove(fullPath) // bersihkan file parsial/rusak akibat kegagalan di tengah pipe
		return "", fmt.Errorf("mysqldump gagal: %w (output: %s)", err, string(out))
	}

	if err := rotateBackups(cfg.MySQL.BackupDir, cfg.MySQL.Database, cfg.MySQL.KeepLatest); err != nil {
		return fullPath, fmt.Errorf("backup berhasil tapi rotasi gagal: %w", err)
	}

	return fullPath, nil
}

// rotateBackups menghapus file backup terlama jika jumlah file melebihi keepLatest.
func rotateBackups(dir, dbName string, keepLatest int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var backups []os.DirEntry
	for _, e := range entries {
		if !e.IsDir() {
			backups = append(backups, e)
		}
	}

	sort.Slice(backups, func(i, j int) bool {
		infoI, _ := backups[i].Info()
		infoJ, _ := backups[j].Info()
		return infoI.ModTime().Before(infoJ.ModTime())
	})

	if len(backups) <= keepLatest {
		return nil
	}

	toDelete := backups[:len(backups)-keepLatest]
	for _, f := range toDelete {
		if err := os.Remove(filepath.Join(dir, f.Name())); err != nil {
			return fmt.Errorf("gagal menghapus backup lama %s: %w", f.Name(), err)
		}
	}
	return nil
}
