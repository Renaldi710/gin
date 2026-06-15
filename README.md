# Gin Backend Boilerplate

Boilerplate backend menggunakan Golang dan framework Gin, dirancang dengan arsitektur *Clean Architecture* berstandar industri. Boilerplate ini dilengkapi dengan Graceful Shutdown, konfigurasi berbasis Viper, dan *structured logging* menggunakan Zap.

## 🚀 Persiapan dan Instalasi

### 1. Clone Repository
Gunakan perintah berikut untuk mengkloning proyek ini ke komputer lokal Anda:
```bash
git clone https://github.com/username/gin-backend.git
cd gin-backend
```

### 2. Install Dependencies
Aplikasi ini menggunakan Go Modules. Unduh semua dependensi dengan:
```bash
go mod download
```

### 3. Konfigurasi
Aplikasi menggunakan file konfigurasi `configs/config.yaml`. Anda bisa menyesuaikan port dan URL database di sana. Jika perlu menimpa variabel lewat *Environment Variables*, Anda bisa mengatur variabel seperti `APP_PORT` atau `DB_URL`.

## 💻 Development

Untuk menjalankan aplikasi di tahap *development*:
```bash
make run
```
Aplikasi akan berjalan di `localhost:8080`. Coba akses HTTP GET ke `http://localhost:8080/ping`.

Untuk melakukan *build* versi *production*:
```bash
make build
./bin/api
```

Untuk menjalankan semua *unit test*:
```bash
make test
```

## 🏗️ Alur Kerja (The Flow) & Arsitektur

Untuk menjaga codebase tetap bersih dan mudah dites (Unit Testing), urutan pemanggilannya harus selalu **satu arah**:

**`Gin Router`** -> **`Delivery/Handler`** -> **`Usecase`** -> **`Repository`**

### `internal/domain/` (Pusat Kontrak)
Semua struct tabel database dan interface (kontrak fungsi) didefinisikan di sini. Ini menjadi acuan utama untuk layer lainnya.

### `internal/delivery/http/` (Gin Handler)
Fungsi di sini menerima `*gin.Context`. Tugasnya **hanya** validasi input request (JSON/Query), lalu memanggil fungsi di Usecase, dan mengembalikan `c.JSON()` ke client. **Jangan ada logika perhitungan di sini.**

### `internal/usecase/` (The Brain)
Otak aplikasinya. Menerima data bersih dari Handler, melakukan kalkulasi, pengecekan aturan bisnis, lalu menyuruh Repository untuk menyimpan atau mengambil data.

### `internal/repository/` (Database Layer)
Fungsi yang murni isinya query (misal pakai GORM atau raw query). Tempat eksekusi SELECT, INSERT, UPDATE, dsb.

---

### Kenapa Pakai Folder `internal/` dan `pkg/`?

Ini adalah fitur keamanan dari compiler Go.
- Apapun yang ditaruh di dalam folder **`internal/`** akan dikunci. Kalau ada orang lain yang menjadikan repository ini sebagai library di aplikasi mereka, mereka tidak akan bisa memanggil kode dari folder ini.
- Sebaliknya, **`pkg/`** didesain untuk kode yang *reusable* (bisa dipakai ulang) seperti helper format tanggal, *logger*, atau standarisasi *response*. 

Kombinasi ini sangat ideal untuk standar *enterprise* karena batasan aksesnya jelas dari level compiler.
