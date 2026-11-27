package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"task-management/config"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("file .env tidak ditemukan, pakai environment sistem")
	}

	name := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	password := os.Getenv("ADMIN_PASSWORD")

	if name == "" || email == "" || len(password) < 6 {
		log.Fatal("ADMIN_NAME, ADMIN_EMAIL, dan ADMIN_PASSWORD (min 6 karakter) wajib diisi di .env")
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("gagal konek database: ", err)
	}
	defer db.Close()

	ctx := context.Background()

	var count int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM users WHERE email = ?`, email,
	).Scan(&count); err != nil {
		log.Fatal("gagal cek email: ", err)
	}
	if count > 0 {
		log.Println("email sudah ada, seeder dilewati")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("gagal hash password: ", err)
	}

	_, err = db.ExecContext(ctx,
		`INSERT INTO users (name, email, password, role, is_active)
		 VALUES (?, ?, ?, 'ADMIN', 1)`,
		name, email, string(hash),
	)
	if err != nil {
		log.Fatal("gagal membuat admin: ", err)
	}

	log.Println("admin berhasil dibuat:", email)
}
