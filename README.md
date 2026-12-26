# Golang Portfolio Template

Template website portfolio sederhana yang dibuat menggunakan **Go**,
`net/http`, dan `gorilla/mux`.
<img width="1280" height="800" alt="tampilan-home" src="https://github.com/user-attachments/assets/2400c167-206c-4515-aa20-9bde1802d58d" />

## Fitur

- Halaman Home, About, Projects, dan Blog
- Routing menggunakan `gorilla/mux`
- Template HTML terpisah berdasarkan halaman
- Asset CSS, JavaScript, dan gambar dari folder `static`
- Dukungan endpoint detail project dan blog post

## Persyaratan

- Go 1.20 atau versi yang lebih baru
- Git (opsional)

Periksa instalasi Go dengan:

```bash
go version
```

Jika Windows menampilkan pesan bahwa `go` tidak dikenali, tutup lalu buka
kembali VS Code atau PowerShell setelah instalasi Go selesai.

## Menjalankan Project

### 1. Buka folder project

```powershell
cd "D:\WEBSITEKU\golang-portfolio-template-master\golang-portfolio-template-master"
```

### 2. Inisialisasi Go module

Jalankan satu kali saja untuk membuat `go.mod`:

```bash
go mod init portfolio
```

### 3. Install dependency

```bash
go get github.com/gorilla/mux github.com/coreos/go-systemd/daemon
go mod tidy
```

### 4. Jalankan server

```bash
go run .
```

Server berjalan di:

```text
http://127.0.0.1:5000
```

Buka alamat tersebut di browser. Hentikan server dengan menekan `Ctrl+C`.

> Jalankan perintah dari folder utama project agar folder `templates` dan
> `static` dapat ditemukan dengan benar.

## Daftar Halaman

| URL | Keterangan |
| --- | --- |
| `/` | Halaman utama |
| `/about` | Halaman tentang pemilik portfolio |
| `/contact` | Form kontak (pesan disimpan di `data/pesan.jsonl`) |
| `/projects` | Daftar project |
| `/projects/sampleproject` | Detail project contoh |
| `/blog` | Daftar artikel |
| `/blog/samplepost` | Detail artikel contoh |
| `/404` | Halaman error 404 |

## Struktur Folder

```text
.
+-- main.go                  # Konfigurasi server dan routing
+-- handlers.go              # Handler halaman dan template
+-- templates/
|   +-- components/          # Komponen HTML bersama
|   +-- general/             # Halaman utama website
|   +-- blogposts/           # Artikel blog
|   `-- projectposts/        # Detail project
`-- static/
    +-- css/                 # Style website
    +-- js/                  # JavaScript
    `-- images/              # Gambar
```

## Kustomisasi

1. Ubah isi halaman utama di `templates/general/index.html`.
2. Ubah informasi profil di `templates/general/about.html`.
3. Tambahkan project baru di `templates/projectposts/`.
4. Tambahkan artikel baru di `templates/blogposts/`.
5. Sesuaikan tampilan di `static/css/theme.css`.
6. Perbarui menu navigasi di `templates/components/navbar.html`.

## Catatan

Project ini menggunakan `go-systemd/daemon` untuk notifikasi status dan
watchdog ketika dijalankan di lingkungan systemd. Pada Windows, fitur tersebut
tidak diperlukan untuk menjalankan website secara lokal.

## Lisensi

Lihat file [LICENSE](LICENSE) untuk informasi lisensi.
