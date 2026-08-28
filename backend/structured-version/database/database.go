package database

import (
	"database/sql"
	"fmt"
	"log"

	"golearn/structured-version/config"
	// import package LOKAL, path-nya "<nama module>/<folder>/<subfolder>"
	// nama module "golearn" diambil dari go.mod kamu

	_ "github.com/lib/pq"
)

func Connect(cfg config.Config) *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("gagal connect ke database: ", err)
	}

	return db
}

// Fungsi ini SATU-SATUNYA tempat di seluruh project yang tau cara "menyalakan" koneksi DB.
// Setup role & database
// Ini butuh password sudo kamu, jadi jalankan sendiri di terminal:

// sudo -u postgres psql
// Setelah masuk prompt postgres=#, jalankan:

// CREATE ROLE golearn_user WITH LOGIN PASSWORD 'golearn123';
// CREATE DATABASE golearn_db OWNER golearn_user;
// \q
// Penjelasan: ROLE di Postgres = user/akun yang bisa login. OWNER golearn_user = database ini "dimiliki" oleh role itu, jadi otomatis punya semua izin di dalamnya. Password golearn123 cuma buat belajar, jangan dipakai di production.

// 12b. Buat tabel

// psql -h localhost -U golearn_user -d golearn_db
// (masukkan password golearn123 saat diminta), lalu di prompt golearn_db=#:

// CREATE TABLE products (
//     id SERIAL PRIMARY KEY,
//     name TEXT NOT NULL,
//     price NUMERIC NOT NULL
// );

// INSERT INTO products (name, price) VALUES ('Kopi Susu', 18000), ('Roti Bakar', 15000);
// \q
// SERIAL PRIMARY KEY = auto-increment ID, persis kayak nextID manual yang kita bikin sendiri sebelumnya — bedanya sekarang Postgres yang urus.

// 12c. Install driver Go buat Postgres
// Dari root golearn:

// go get github.com/lib/pq
// lib/pq = driver, jembatan antara database/sql (library bawaan Go yang generic buat SQL apapun) dengan protokol PostgreSQL secara spesifik. Pola ini sama buat MySQL (go-sql-driver/mysql), SQLite, dst — kode database/sql kamu nyaris gak berubah, cuma driver-nya beda.
