package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

var db *sql.DB

// var (
// 	products = []Product{
// 		{ID: 1, Name: "Kopi Susu", Price: 18000},
// 		{ID: 2, Name: "Roti Bakar", Price: 15000},
// 	}
// 	nextID = 3
// 	mu     sync.Mutex
// 	// PERHATIKAN: mutex-nya TETAP ADA, sama persis kayak versi net/http.
// 	// Gin gak menghilangkan kebutuhan proteksi race condition -- itu urusan
// 	// data kamu sendiri (shared slice), bukan urusan framework routing.
// )

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("tidak ditemukan file .env, pakai environment variable sistem")
	}
	// .env yang dibaca TETAP file backend/.env yang sama persis kayak db-version,
	// karena working directory-nya sama (kamu run dari folder backend/).
	// Gak perlu bikin .env baru buat versi Gin ini.
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("gagal koneksi ke database", err)
	}
	fmt.Println("berhasil koneksi ke PostgreSQL")

	r := gin.Default()
	// gin.Default() = gin.New() + Logger + Recovery middleware bikin router SEKALIGUS otomatis pasang 2 middleware bawaan:
	r.Use(cors.Default())

	r.GET("/products", listProducts)
	r.POST("/products", createProduct)
	r.GET("/products/:id", getProduct)
	r.PUT("/products/:id", updateProduct)
	r.DELETE("/products/:id", deleteProduct)

	r.Run("Server with Gin-version run at :8081")
	//  pakai port 8081 biar gak bentrok sama versi net/http yang jalan di 8080
}

func listProducts(c *gin.Context) {
	// perbedaan UTAMA: header gin cuma punya 1 parameter c *gin.Context, bukan 2 parameter (w http.ResponseWriter, r *http.Request) kayak net/http.
	// 	mu.Lock()
	// 	defer mu.Unlock()

	// 	c.JSON(http.StatusOK, products)
	// 	// c.JSON = gabungan dari 3 baris net/http (header set + WriteHeader + Encode) jadi satu baris
	// }
	rows, err := db.Query("SELECT id, name, price FROM products ORDER BY id")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		products = append(products, p)
	}

	c.JSON(http.StatusOK, products)
	// Query/Scan/rows.Next() -- SEMUA logic database-nya PERSIS SAMA kayak db-version,
	// yang beda cuma cara ngirim response-nya (c.JSON vs json.NewEncoder(w).Encode)
}

func createProduct(c *gin.Context) {
	// var input Product
	// if err := c.ShouldBindJSON(&input); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// 	return
	// }
	// // SouldBindJSON = helper bawaan gin yang otomatis decode JSON body request ke struct, plus validasi (kalau ada tag binding di struct). Kalau gagal decode/validasi, dia return error. atau versi gin
	// // bedanya kalau struct Product punya tag `binding:"required"` di field tertentu, gin otomatis validasi field itu harus ada. Kalau gak ada, dia return error.
	// // validasi field wajib diisi --di net/http tadi itu harus kita cek manual.
	// // gin.H{...} shortcut Gin buat map[string] interface{}. bisa dipakai
	// // buat bikin response JSON ad-hoc kayak pesan error gini

	// mu.Lock()
	// defer mu.Unlock()

	// input.ID = nextID
	// nextID++
	// products = append(products, input)

	// c.JSON(http.StatusCreated, input)
	// }
	var input Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	err := db.QueryRow(
		"INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id",
		input.Name, input.Price,
	).Scan(&input.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, input)
}

// func findProductIndex(id int) int {
// 	// fungsi ini sama persis kayak di net/http
// 	// logic murni Go (loop, slice) ga ada hubungannya dengan framework http yang dipakai

// 	for i, p := range products {
// 		if p.ID == id {
// 			return i
// 		}
// 	}
// 	return -1
// }

func getProduct(c *gin.Context) {
	// id, err := strconv.Atoi(c.Param("id"))
	// // c.Param("id") = versi GIn dari r.PathValue("id")
	// if err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
	// 	return
	// }

	// mu.Lock()
	// defer mu.Unlock()

	// idx := findProductIndex(id)
	// if idx == -1 {
	// 	c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
	// }
	// c.JSON(http.StatusOK, products[idx])
	// }
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var p Product
	err = db.QueryRow("SELECT id, name, price FROM products WHERE id = $1", id).Scan(&p.ID, &p.Name, &p.Price)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, p)
}

func updateProduct(c *gin.Context) {
	// 	id, err := strconv.Atoi(c.Param("id"))
	// 	if err != nil {
	// 		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
	// 		return
	// 	}
	// 	var input Product
	// 	if err := c.ShouldBind(&input); err != nil {
	// 		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
	// 		return
	// 	}

	// 	mu.Lock()
	// 	defer mu.Unlock()

	// 	idx := findProductIndex(id)
	// 	if idx == -1 {
	// 		c.JSON(http.StatusNotFound, gin.H{"error": "produk not found"})
	// 		return
	// 	}

	// 	input.ID = id
	// 	products[idx] = input

	// 	c.JSON(http.StatusOK, input)
	// }
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var input Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	result, err := db.Exec("UPDATE products SET name = $1, price = $2 WHERE id = $3", input.Name, input.Price, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	input.ID = id
	c.JSON(http.StatusOK, input)
}

func deleteProduct(c *gin.Context) {
	// 	id, err := strconv.Atoi(c.Param("id"))
	// 	if err != nil {
	// 		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
	// 		return
	// 	}

	// 	mu.Lock()
	// 	defer mu.Unlock()

	// 	idx := findProductIndex(id)
	// 	if idx == -1 {
	// 		c.JSON(http.StatusNotFound, gin.H{"error": "produk tidak ditemukan"})
	// 		return
	// 	}

	// 	products = append(products[:idx], products[idx+1:]...)

	// 	c.Status(http.StatusNoContent)
	// 	// c.status = versi GIn dari w.WriteHeader(status) doang tanpa body
	// }
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	result, err := db.Exec("DELETE FROM products WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	c.Status(http.StatusNoContent)
}
