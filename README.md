# Gorilla Mux & PostgreSQL CRUD App

Project sederhana menggunakan Go dengan Gorilla Mux untuk routing dan PostgreSQL sebagai database.

## Struktur Project

```
.
├── go.mod                    - Go module file
├── go.sum                    - Go module checksums
├── main.go                   - Main application entry point
├── internal/                 - Private application code
│   ├── handlers/             - HTTP handlers
│   │   └── user_handler.go   - User-related HTTP handlers
│   ├── models/               - Data models
│   │   └── user.go           - User struct definition
│   └── storage/              - Database operations
│       └── database.go       - Database connection and setup
└── README.md                 - Documentation
```

## Fitur

Aplikasi ini menyediakan operasi CRUD (Create, Read, Update, Delete) untuk mengelola data pengguna:

- **GET /users** - Mendapatkan semua pengguna
- **GET /users/{id}** - Mendapatkan pengguna berdasarkan ID
- **POST /users** - Membuat pengguna baru
- **PUT /users/{id}** - Mengupdate data pengguna
- **DELETE /users/{id}** - Menghapus pengguna

## Struktur Data Pengguna

```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "age": 30
}
```

## Setup Database

1. Install PostgreSQL di sistem Anda
2. Buat database baru:
   ```sql
   CREATE DATABASE yourdb;
   ```
3. Buat user (opsional):
   ```sql
   CREATE USER youruser WITH PASSWORD 'yourpassword';
   GRANT ALL PRIVILEGES ON DATABASE yourdb TO youruser;
   ```

## Konfigurasi Koneksi Database

Update string koneksi database di file `internal/storage/database.go` pada fungsi `InitDB()`:

```go
connStr := "user=postgres password=yourpassword dbname=yourdb sslmode=disable"
```

Ganti dengan detail koneksi database Anda:

- `user`: username PostgreSQL
- `password`: password user
- `dbname`: nama database
- `sslmode`: mode SSL (disable untuk development lokal)

## Cara Menjalankan

1. Install dependensi:

   ```bash
   go mod tidy
   ```

2. Jalankan aplikasi:

   ```bash
   go run main.go
   ```

3. Server akan berjalan di `http://localhost:8080`

## Contoh Penggunaan API

### Mendapatkan semua pengguna

```bash
curl http://localhost:8080/users
```

### Mendapatkan pengguna berdasarkan ID

```bash
curl http://localhost:8080/users/1
```

### Membuat pengguna baru

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","age":30}'
```

### Mengupdate pengguna

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane Doe","email":"jane@example.com","age":25}'
```

### Menghapus pengguna

```bash
curl -X DELETE http://localhost:8080/users/1
```

## Dependensi

- [gorilla/mux](https://github.com/gorilla/mux) - HTTP router
- [lib/pq](https://github.com/lib/pq) - PostgreSQL driver untuk Go

## Arsitektur

Project ini mengikuti best practices Go dengan struktur:

- **internal/**: Kode private aplikasi yang tidak bisa diimport oleh project lain
- **handlers/**: Logic untuk menangani HTTP requests
- **models/**: Struktur data yang digunakan aplikasi
- **storage/**: Logic untuk interaksi dengan database

Pendekatan ini memisahkan concerns dan membuat kode lebih mudah di-maintain dan di-test.
