# 📋 INSTRUKSI PENGEMBANGAN: API CRUD Pemesanan Makanan (Golang)

**Tujuan Dokumen:** Blueprint untuk diimplementasikan oleh Junior Developer (atau AI yang lebih murah).
**Status:** Perencanaan Arsitektur & Aturan Main oleh Senior Engineer.

---

## 🏗️ 1. Arsitektur: Clean Architecture (STRICT)

Sistem ini **wajib** menggunakan pola Clean Architecture untuk memisahkan *concern*. Proyek harus direstrukturisasi dengan standard layout (go-standard) dan dibagi menjadi layer-layer berikut:

1. **Domain Layer (`domain/`):**
   - Menampung `Struct` utama (Entitas).
   - Menampung `Interface` untuk *Repository* dan *Usecase/Service*.
   - **TIDAK BOLEH** bergantung atau meng-*import* *package* layer lain. 

2. **Repository Layer (`repository/`):**
   - Bertugas mengelola akses ke Database, eksekusi query PostgreSQL, dan konversi ke Domain Struct.
   - **TIDAK BOLEH** mengandung business logic.

3. **Usecase / Service Layer (`usecase/`):**
   - Inti dari aplikasi (*Business Logic*).
   - Bergantung kepada *Domain Interface* milik Repository.
   - Melakukan kalkulasi harga, hashing password register, validasi login, dsb.

4. **Delivery / Handler Layer (`delivery/http/`):**
   - Bertanggung jawab menerima request HTTP (termasuk validasi payload/JSON binding) dan memberikan response.
   - Panggil fungsi di *Usecase*.
   - **TIDAK BOLEH** mengeksekusi *business logic*.

---

## 💻 2. Tech Stack Definition

*Pelaksana wajib menggunakan teknologi berikut:*
- **Bahasa:** Go (Golang 1.20+)
- **Router/Framework:** `gin-gonic/gin` (Atau `echo` jika anda lebih nyaman, asalkan konsisten).
- **Database:** PostgreSQL (Driver: `lib/pq` atau ORM `gorm`).
- **Autentikasi:** JWT (`github.com/golang-jwt/jwt/v5`).
- **Security:** `golang.org/x/crypto/bcrypt` untuk *hashing* password.
- **Config:** `github.com/joho/godotenv` untuk membaca variabel `DB_DSN` dan `JWT_SECRET` dari file `.env`.

---

## 🗄️ 3. Skema / Entitas Database

Konversi entitas di bawah ini ke dalam bentuk **Struct** Go di layer `domain` dan **Tabel Database**.

**A. User**
- `ID` (UUID / Integer)
- `Name` (String)
- `Email` (String, Unique)
- `Password` (String, pastikan di-*hash* dengan `bcrypt`)

**B. Food**
- `ID` (UUID / Integer)
- `Name` (String)
- `Description` (String)
- `Price` (Float / Integer/Numeric)

**C. Order**
- `ID` (UUID / Integer)
- `UserID` (Foreign Key -> User.ID)
- `TotalPrice` (Float / Integer/Numeric)
- `Status` (String: contoh "pending", "paid", "delivered")

---

## 📌 4. Definisi Endpoint API & Access Control

### 🔐 4.1 Auth
Tidak perlu middleware pelindung untuk endpoint ini.
- **`POST /api/v1/register`**: Register User (Payload: Name, Email, Password. Usecase wajib *hash password* sebelum save).
- **`POST /api/v1/login`**: Login User (Payload: Email, Password. Usecase membandingkan *password hash* dengan user input memakai bcrypt. Bila sukses, return respon berisi *JWT Token*).

### 🍔 4.2 Food (Makananan)
- **`GET /api/v1/foods`**: Ambil semua list makanan. (Public Access).
- **`GET /api/v1/foods/:id`**: Ambil detail 1 makanan. (Public Access).
- **`POST /api/v1/foods`**: Menambah entri makanan. (**Akses: Butuh JWT Token**).
- **`PUT /api/v1/foods/:id`**: Ubah informasi makanan. (**Akses: Butuh JWT Token**).
- **`DELETE /api/v1/foods/:id`**: Hapus daftar makanan. (**Akses: Butuh JWT Token**).

### 🛒 4.3 Order (Pemesanan)
- **`POST /api/v1/orders`**: Memesan makanan (Payload: ID Makanan, Qty. Controller butuh membaca *UserID* dari *JWT Claims/Context*).
- **`GET /api/v1/orders`**: Membaca history pesanan (Hanya milik UserID terkait. *UserID* didapat dari Context/JWT).

---

## 🚀 5. Instruksi Langkah-Demi-Langkah (Action Plan pelaksana)

Jika Anda siap mengeksekusi, ikuti urutan berikut secara logis:

1. **Jalankan Setup:** Lakukan `go mod init <nama_module>`, siapkan `.env` base, buat `main.go` yang mengetes koneksi DB PostgreSQL.
2. **Setup Domain:** Buatkan file struct di folder `/domain/` (misal `domain/user.go`, `domain/food.go`). Letakkan semua `Interface` *Repository* dan *Usecase* di sini.
3. **Setup Repository:** Implementasi koneksi database PostgreSQL di folder `/repository/postgres/`. Terapkan semua query CRUD yang mematuhi `Interface` dari `domain`.
4. **Setup Usecase:** Buat *Business logic* di`/usecase/`. Lakukan implementasi `bcrypt` di *usecase user* dan logik harga kalkulasi *order* di *usecase order*.
5. **Setup Delivery & Middleware:** Buat file *Controller/Handler* di `/delivery/http/`. Daftarkan Endpoint. Buat *Middleware JWT* untuk melindungi `/orders` dan mutating data di `/foods`.
6. **Wiring:** Panggil semua di `main.go`. (Dependency Injection Manual: Mulai injeksi dari `db` -> `repository` -> `usecase` -> `handler` -> tempelkan ke `router/framework`).

---

**[Akhir Instruksi]** 
*Silakan eksekusi langkah 1 dan 2 terlebih dahulu dan tunjukkan source code Anda.*
