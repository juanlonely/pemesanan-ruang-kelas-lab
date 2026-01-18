# Aplikasi Pemesanan Ruang Kelas & Laboratorium
Deskripsi Singkat :

Aplikasi Pemesanan Ruang Kelas & Laboratorium merupakan aplikasi backend berbasis Go (Golang) yang digunakan untuk mengelola proses pemesanan ruang kelas dan laboratorium di lingkungan kampus. Aplikasi ini ditujukan untuk admin program studi dan dosen dalam melakukan pemesanan ruang, melihat jadwal penggunaan ruang, serta menghasilkan laporan pemakaian ruang secara berkala.
Aplikasi ini tidak memiliki antarmuka pengguna (UI) dan diimplementasikan sepenuhnya dalam bentuk API backend, sesuai dengan ketentuan pada soal.


## Teknologi yang Digunakan 
Aplikasi ini dibangun menggunakan teknologi berikut :
- Go (Golang)
- MySQL (MySQL Workbench)
- Go Modules
- net/http
- Postman (pengujian endpoint API)
- SON & CSV (format laporan)
- Package testing bawaan Go


## Struktur Folder Project

pemesanan-ruang-kelas-lab/

  - config/        # Konfigurasi aplikasi & koneksi database
  - models/        # Struct data (Room, Booking, User)
  - repository/    # Operasi CRUD ke database MySQL
  - services/      # Logika bisnis (cek bentrok jadwal & laporan)
  - handlers/      # Handler HTTP (endpoint API)
  - tests/         # Unit testing
  - reports/       # Folder penyimpanan laporan JSON & CSV
  - main.go        # Entry point aplikasi
  - go.mod         # Go module
  - README.md


## Struktur Database
Aplikasi menggunakan database MySQL dengan tabel utama sebagai berikut :
- rooms (id, name, type, capacity, is_active)
-  (id, name, role, email)
- bookings (id, room_id, user_id, date, start_time, end_time, purpose, status)

Cara Menjalankan  :
1.Pastikan MySQL (Laragon) sudah berjalan
2.Pastikan database telah dibuat sesuai konfigurasi
3.perintah berikut di direktori project :

go run main.go

Jika berhasil, akan muncul output :
Booking berhasil dibuat (status: pending)
Laporan Januari 2026 berhasil dibuat


## Pengujian CRUD 
Pengujian operasi CRUD dilakukan menggunakan Postman dengan cara :
-request HTTP (GET, POST, DELETE) ke endpoint backend
-Memastikan response API sesuai
-Memverifikasi perubahan data pada MySQL Workbench

Contoh endpoint :
- GET /rooms
- POST /rooms
- POST /bookings


## Laporan Bulanan
Aplikasi dapat menghasilkan laporan pemakaian ruang bulanan dalam dua format :
- JSON = daftar lengkap pemesanan
- CSV = ringkasan total jam pemakaian per ruang

File laporan disimpan di folder reports/ dengan format :
- laporan_YYYYMM.json
- laporan_YYYYMM.csv


## Unit Testing
Unit testing dilakukan menggunakan package bawaan Go dengan perintah :

go test ./...

Pengujian mencakup :
- Pengecekan bentrok jadwal pemesanan
- Perhitungan total jam pemakaian ruang


## Konfigurasi Aplikasi (config.json)
Aplikasi menggunakan file config.json untuk menyimpan konfigurasi koneksi database dan pengaturan aplikasi.

{
  "db_user": "root",
  "db_pass": "",
  "db_host": "localhost",
  "db_port": "3306",
  "db_name": "booking_ruang",
  "report_path": "reports/"
}

Keterangan :
- db_user : Username MySQL
-  : Password MySQL
- db_host : Host database
- db_port : Port database
- db_name : Nama database
- report_path : Direktori penyimpanan laporan


## Kesimpulan
Aplikasi Pemesanan Ruang Kelas & Laboratorium ini telah memenuhi seluruh kebutuhan fungsional dan spesifikasi teknis sesuai dengan soal, meliputi :

- CRUD pemesanan ruang
- Pencegahan bentrok jadwal
- Pembuatan laporan bulanan (JSON & CSV)
- Struktur project berbasis Go Modules
- Unit testing untuk logika bisnis
