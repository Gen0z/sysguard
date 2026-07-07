# SysGuard

CLI sederhana untuk **monitoring kesehatan server Linux** dan **automasi backup MySQL**, ditulis dalam Go tanpa dependency eksternal (hanya pakai standard library).

Dibuat sebagai portofolio yang relevan dengan tugas seorang System Administrator: memantau server, mengamankan database, dan mendokumentasikan hasilnya secara otomatis lewat log.

## Fitur

- **Health check** — CPU load, penggunaan memory, dan penggunaan disk, dibandingkan terhadap ambang batas yang bisa dikonfigurasi.
- **Service check** — status service systemd (nginx, mysql, php-fpm, dll) dicek satu per satu.
- **Backup MySQL otomatis** — `mysqldump` dikompresi gzip, dengan rotasi otomatis (backup lama dihapus, hanya N terakhir yang disimpan).
- **Logging terstruktur** — semua hasil pengecekan dicatat dengan timestamp ke file log, jadi ada jejak audit untuk troubleshooting.
- **Mode monitor** — jalan terus-menerus dengan interval yang bisa diatur, cocok dijalankan sebagai systemd service.

## Cara pakai

```bash
go build -o sysguard .

./sysguard check                 # jalankan pengecekan sekali, tampilkan ke layar
./sysguard backup                # jalankan backup MySQL sekali
./sysguard monitor --interval 60 # jalankan pengecekan berulang tiap 60 detik
```

Konfigurasi dibaca dari `config.json` di direktori kerja. Copy dulu dari template:

```bash
cp config.example.json config.json
```

Lalu atur ambang batas CPU/memory/disk, daftar service yang dipantau, dan kredensial MySQL untuk backup. `config.json` sengaja masuk `.gitignore` supaya kredensial asli tidak pernah ter-commit.

## Kenapa desainnya seperti ini

- **Tanpa dependency eksternal**: pakai `encoding/json`, bukan library YAML pihak ketiga, supaya build tidak bergantung pada akses internet ke package registry — penting untuk server yang jaringannya dibatasi.
- **Password MySQL lewat env var `MYSQL_PWD`**, bukan flag `-p` di command line, supaya tidak bocor lewat `ps aux`.
- **`pipefail` di shell backup**: tanpa ini, kegagalan `mysqldump` di awal pipe `mysqldump | gzip` tidak akan terdeteksi karena shell hanya mengecek exit code perintah terakhir (`gzip`, yang tetap "berhasil" walau inputnya kosong). Ini bug nyata yang saya temukan dan perbaiki saat testing — file backup rusak akan otomatis dihapus jika terjadi kegagalan.

## Rencana pengembangan lanjutan

- Kirim notifikasi (webhook/Telegram) saat status WARNING
- Tambah pengecekan sertifikat SSL yang mendekati expired
- Deploy sebagai systemd service dengan unit file

## Relevansi dengan pekerjaan System Administrator

| Kebutuhan pekerjaan | Bagian di project ini |
|---|---|
| Administrasi Linux (Ubuntu/AlmaLinux/Rocky/CentOS) | `health.go` — baca `/proc/meminfo`, `/proc/loadavg`, `df` |
| Administrasi MySQL dasar (backup, restore) | `backup.go` — backup otomatis + rotasi |
| Troubleshooting & dokumentasi | Logging terstruktur ke `sysguard.log` |
| Monitoring | Command `monitor` dengan ambang batas dikonfigurasi |
