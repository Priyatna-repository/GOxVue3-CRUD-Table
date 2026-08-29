package main

import (
	"fmt"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"golearn/structured-version/config"
	"golearn/structured-version/database"
	"golearn/structured-version/handlers"
	"golearn/structured-version/repository"
	// config, database, repository -- SEMUA diimpor dari "structured-version",
	// TIDAK ADA satupun kode baru buat 3 hal itu. Cuma handlers & main yang baru.
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)
	defer db.Close()
	fmt.Println("berhasil connect ke PostgreSQL")

	productRepo := repository.NewPostgresProductRepository(db)
	productHandler := handlers.NewProductHandler(productRepo)

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/products", productHandler.List)
	r.POST("/products", productHandler.Create)
	r.GET("/products/:id", productHandler.Get)
	r.PUT("/products/:id", productHandler.Update)
	r.DELETE("/products/:id", productHandler.Delete)

	fmt.Println("Server structured-version run at :http://localhost:8084")
	log.Fatal(r.Run(":8084"))
}

// package main

// import (
// 	"fmt"
// 	"log"
// 	"net/http"

// 	"golearn/structured-version/config"
// 	"golearn/structured-version/database"
// 	"golearn/structured-version/handlers"
// 	"golearn/structured-version/middleware"
// 	"golearn/structured-version/repository"
// )

// func main() {
// 	cfg := config.Load()
// 	db := database.Connect(cfg)
// 	defer db.Close()
// 	fmt.Println("berhasil connect ke PostgreSQL")

// 	productRepo := repository.NewPostgresProductRepository(db)
// 	productHandler := handlers.NewProductHandler(productRepo)
// 	// Ini yang disebut "dependency injection" manual: repository di-"suntik" ke handler
// 	// lewat parameter constructor. Handler gak pernah bikin repository sendiri.

// 	mux := http.NewServeMux()
// 	mux.HandleFunc("GET /products", productHandler.List)
// 	mux.HandleFunc("POST /products", productHandler.Create)
// 	mux.HandleFunc("GET /products/{id}", productHandler.Get)
// 	mux.HandleFunc("PUT /products/{id}", productHandler.Update)
// 	mux.HandleFunc("DELETE /products/{id}", productHandler.Delete)

// 	fmt.Println("Server jalan di http://localhost:8083")
// 	log.Fatal(http.ListenAndServe(":8083", middleware.CORS(mux)))
// }

// // Perhatikan main.go ini SANGAT PENDEK -- gak ada logic bisnis, gak ada SQL,
// // cuma "merakit" potongan-potongan dari folder lain. Ini ciri khas struktur yang rapi.
