# Task Management System

Aplikasi web pengelolaan tugas dengan dua peran: **USER** dan **ADMIN**.
Backend Golang (Gin) + MySQL dengan raw SQL (tanpa ORM), frontend HTML, CSS, dan JavaScript.

## Fitur

- **USER**: registrasi, login, CRUD task dan kategori milik sendiri, search, filter, sorting, pagination, dan dashboard pribadi.
- **ADMIN**: dashboard statistik global, kelola user (ubah peran, aktif/nonaktif), dan monitoring semua task (hapus untuk moderasi).
- Autentikasi JWT + bcrypt, otorisasi RBAC lewat middleware buatan sendiri.

## Teknologi

| Komponen | Teknologi |
| --- | --- |
| Backend | Golang, Gin |
| Database | MySQL, `database/sql` (raw SQL, tanpa ORM) |
| Autentikasi | JWT (`golang-jwt/jwt/v5`), bcrypt |
| Otorisasi | Middleware RBAC buatan sendiri (`RequireRole`) |
| Frontend | HTML, CSS, JavaScript (fetch API) |

## Prasyarat

- Go 1.21 atau lebih baru
- MySQL 8.0.16 atau lebih baru (misalnya lewat XAMPP)
- Git
- VS Code dengan ekstensi Live Server

## Struktur folder

```
task-management/
├── backend/
│   ├── cmd/main.go            # server API
│   ├── cmd/seed/main.go       # seeder admin pertama
│   ├── config/                # koneksi database
│   ├── internal/              # handler, service, repository, model, dto, middleware
│   ├── routes/routes.go
│   ├── migrations/            # file SQL
│   └── .env.example
├── frontend/                  # halaman login, user, dan admin
└── docs/erd.png
```

Alur: Middleware (JWT, lalu Role) → Handler → Service → Repository → MySQL.

## Konfigurasi `.env`

Salin `backend/.env.example` menjadi `backend/.env`, lalu isi:

```
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASS=
DB_NAME=task_management
JWT_SECRET=isi-dengan-teks-acak-yang-panjang
ADMIN_NAME=Admin Utama
ADMIN_EMAIL=admin@email.com
ADMIN_PASSWORD=isi-password-admin
CORS_ORIGINS=http://127.0.0.1:5500,http://localhost:5500
```

File `.env` tidak di-commit ke repository.

## Cara menjalankan

**1. Database.** Jalankan MySQL, lalu eksekusi berurutan lewat phpMyAdmin (tab SQL) atau MySQL CLI:

1. `backend/migrations/001_create_tables.sql`
2. `backend/migrations/002_add_role_to_users.sql`

**2. Backend.**

```
cd backend
go mod tidy
go run cmd/seed/main.go    # membuat admin pertama dari .env
go run cmd/main.go         # server di http://localhost:8080
```

**3. Frontend.** Buka folder proyek di VS Code, klik kanan `frontend/login.html`, pilih **Open with Live Server**.

## Peran dan akses

| Fitur | Tanpa login | USER | ADMIN |
| --- | --- | --- | --- |
| Registrasi dan login | Ya | Ya | Login saja |
| Task dan kategori milik sendiri | Tidak | Ya | Tidak (403) |
| Dashboard pribadi | Tidak | Ya | Tidak (403) |
| Dashboard global, kelola user | Tidak | Tidak (403) | Ya |
| Lihat semua task, hapus (moderasi) | Tidak | Tidak (403) | Ya |

- Admin pertama dibuat lewat seeder, bukan registrasi publik.
- Admin berikutnya dibuat dengan mengubah peran user lewat halaman Kelola User.

## Endpoint API

Base URL: `http://localhost:8080/api/v1` (format JSON, token dikirim lewat header `Authorization: Bearer <token>`).

| Method | Endpoint | Deskripsi | Role |
| --- | --- | --- | --- |
| POST | `/auth/register` | Registrasi (selalu role USER) | Publik |
| POST | `/auth/login` | Login, mengembalikan token dan data user | Publik |
| GET | `/auth/me` | Profil user yang login | USER, ADMIN |
| GET | `/dashboard` | Ringkasan task milik user | USER |
| GET, POST | `/tasks` | Daftar (dengan filter) dan buat task | USER |
| GET, PUT, DELETE | `/tasks/:id` | Detail, ubah, hapus task | USER |
| GET, POST | `/categories` | Daftar dan buat kategori | USER |
| GET, PUT, DELETE | `/categories/:id` | Detail, ubah, hapus kategori | USER |
| GET | `/admin/dashboard` | Statistik global | ADMIN |
| GET | `/admin/users` | Daftar user | ADMIN |
| GET | `/admin/users/:id` | Detail user dan ringkasan task | ADMIN |
| PATCH | `/admin/users/:id/role` | Ubah peran (body: `{"role":"ADMIN"}`) | ADMIN |
| PATCH | `/admin/users/:id/status` | Aktif atau nonaktif (body: `{"is_active":false}`) | ADMIN |
| GET | `/admin/tasks` | Semua task beserta nama pemilik | ADMIN |
| GET | `/admin/tasks/:id` | Detail task | ADMIN |
| DELETE | `/admin/tasks/:id` | Hapus task (moderasi) | ADMIN |

Parameter daftar:

- `/tasks`: `page`, `limit`, `search`, `status`, `priority`, `category_id`, `sort_by` (`created_at`, `due_date`, `title`), `sort_order`
- `/admin/tasks`: parameter di atas ditambah `user_id`
- `/admin/users`: `page`, `limit`, `search`, `role`, `is_active`, `sort_by` (`created_at`, `name`), `sort_order`

Contoh body membuat task:

```json
{
  "title": "Belajar Golang",
  "description": "Mempelajari REST API dan SQL",
  "category_id": 1,
  "priority": "HIGH",
  "status": "TODO",
  "due_date": "2026-12-20"
}
```

Kode status: `200` berhasil, `201` dibuat, `400` input tidak valid, `401` belum login atau token salah, `403` role tidak diizinkan atau akun nonaktif, `404` data tidak ditemukan (termasuk data milik user lain), `409` konflik (misalnya email sudah dipakai), `500` kesalahan server.

## Keamanan

- Password di-hash dengan bcrypt, JWT diverifikasi di setiap request privat.
- Identitas dan peran diambil dari token yang diverifikasi, dan peran dicek ulang ke database tiap request.
- Registrasi mengabaikan field `role`.
- Query memakai parameterized query, kolom `ORDER BY` memakai whitelist.
- Kepemilikan data dicek di query SQL (`WHERE id = ? AND user_id = ?`).
- Akun nonaktif tidak bisa login dan tokennya ditolak. Admin tidak bisa mengubah akun sendiri, dan sistem menjaga minimal satu admin aktif lewat transaksi.
- CORS hanya mengizinkan origin yang terdaftar di `.env`.

## ERD

![ERD](docs/erd.png)
