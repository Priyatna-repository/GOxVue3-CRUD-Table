package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

var db *sql.DB

func withCORS(next http.Handler) http.Handler {
	// SAMA PERSIS kayak middleware CORS di main.go (net/http version) sebelumnya.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("tidak menemukan file .env, pakai environment variable sistem")
	}
	// godotenv.Load() baca file ".env" di working directory, lalu "suntikkan" isinya
	// jadi environment variable buat proses ini -- efeknya SAMA kayak kamu ngetik
	// "export DB_HOST=localhost" dst manual di terminal sebelum run program.
	// Kalau file-nya gak ketemu, kita cuma WARNING (bukan Fatal) -- karena di
	// production nanti env var biasanya di-set langsung oleh platform hosting-nya
	// (Railway/Docker/dst), bukan dari file .env yang notabene gak ikut ke-deploy.

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)
	// os.Getenv("X") = baca environment variable "X", balikin string kosong kalau gak ketemu.
	// Connection string sekarang DIRAKIT dari env var, bukan ditulis literal di source code.
	// Ganti isi .env buat pindah dari database dev ke staging/production TANPA ubah kode sama sekali.

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("gagal connect ke database: ", err)
	}
	fmt.Println("berhasil connect ke PostgreSQL")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", listProducts)
	mux.HandleFunc("POST /products", createProduct)
	mux.HandleFunc("GET /products/{id}", getProduct)
	mux.HandleFunc("PUT /products/{id}", updateProduct)
	mux.HandleFunc("DELETE /products/{id}", deleteProduct)

	fmt.Println("Server with net/http run at :http://localhost:8082")
	log.Fatal(http.ListenAndServe(":8082", withCORS(mux)))
	// mux dibungkus withCORS(mux) -- sama pola persis kayak di main.go sebelumnya
}

func listProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, price FROM products ORDER BY id")
	// db.Query dipakai kalau hasilnya BISA lebih dari 1 baris
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	// WAJIB ditutup, kalau lupa -> koneksi di pool "bocor" (connection leak), lama-lama pool habis

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price); err != nil {
			// Scan = "tuang" 1 baris hasil query ke variabel Go, urutan HARUS sama
			// persis kayak urutan kolom di SELECT (id, name, price)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	var input Product
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id",
		input.Name, input.Price,
	).Scan(&input.ID)
	// QueryRow dipakai kalau hasilnya PASTI cuma 1 baris (atau 0).
	// "$1, $2" = PARAMETERIZED QUERY -- nilai input.Name/input.Price dikirim TERPISAH
	// dari teks SQL-nya, bukan digabung jadi satu string. Ini WAJIB dipakai buat
	// mencegah SQL INJECTION. JANGAN PERNAH nulis query pakai fmt.Sprintf gabungin
	// input user langsung ke SQL string -- itu celah keamanan klasik.
	// "RETURNING id" = trik Postgres, langsung dapetin ID yang di-generate SERIAL
	// tanpa perlu query terpisah lagi.
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(input)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var p Product
	err = db.QueryRow("SELECT id, name, price FROM products WHERE id = $1", id).Scan(&p.ID, &p.Name, &p.Price)
	if err == sql.ErrNoRows {
		// sql.ErrNoRows = error KHUSUS yang dibalikin kalau query gak nemu baris sama sekali.
		// Ini pengganti "findProductIndex return -1" di versi in-memory dulu.
		http.Error(w, "product not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func updateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var input Product
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("UPDATE products SET name = $1, price = $2 WHERE id = $3", input.Name, input.Price, id)
	// db.Exec dipakai buat query yang GAK ngembaliin baris data (UPDATE/DELETE/INSERT tanpa RETURNING)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	// RowsAffected = berapa baris yang KEUBAH. Kalau 0, berarti ID-nya gak ada -> not found.
	// Ini pengganti "findProductIndex" buat ngecek exist-nya data di versi SQL.
	if rowsAffected == 0 {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	input.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(input)
}

func deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("DELETE FROM products WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
