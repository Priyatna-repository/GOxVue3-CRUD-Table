package main

// "package main" artinya file ini bagian dari program yang bisa dijalankan langsung
// bukan sekedar library yang di import orang lain. INI WAJIB ADA DI FILE ENTRY POINT.
import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	// sync = pinjam library bawaan Go buat urusan sinkronisasi data di banyak goroutine. ini yang nyediain Mutex.
)

// import "encoding/json" = pinjam library bawaan Go buat urusan encode/decode data JSON. kalau mau pakai library lain, tinggal ganti nama librarynya aja.
// import "fmt"  = pinjam library bawaan Go buat urusan print/format teks ke layar. kalau mau pakai library lain, tinggal ganti nama librarynya aja.
// import "net/http" = pinjam library bawaan Go buat bikin web server. kalau mau pakai library lain, tinggal ganti nama librarynya aja.
type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// "struct" = cara Go bikin bentuk data custom. mirip "interface"/"type" di TypeScript, "class" di Java, "object" di JavaScript, dan sebagainya.
// Field harus diawali huruf besar (ID,Name,Price) supaya bisa diakses dari luar package  "exported". kalau huruf kecil, cuma bisa diakses dari dalam package.
// kalau ditulis huruf kecil (id, name, price), field itu private dan TIDAK AKAN muncul di json hasil encode. jadi kalau mau field itu muncul di json, harus diawali huruf besar.
// `json:"id"` dst = tag, ngasih tau library json: "pas di-convert ke JSON, file ini namya id (huruf kecil),"
// Tanpa tag ini, hasil JSON-nya jadi "ID" bukan "id" - konversi JSON biasanya lowercase/camelCase.
/* Poin penting buat diinget:

Struct field harus capital letter biar exported — ini bakal sering banget muncul, dan penyebab bug klasik pemula Go ("kok field-nya gak muncul di JSON?" → karena lupa capital).
json:"..." tag itu yang ngontrol nama field di output JSON, terpisah dari nama field Go-nya.
Content-Type: application/json wajib di-set manual di Go (beda dari framework kayak Express yang otomatis).
*/

var (
	products = []Product{
		{ID: 1, Name: "Kopi Susu", Price: 18000},
		{ID: 2, Name: "Roti Bakar", Price: 15000},
	}
	nextID = 3
	mu     sync.Mutex
)

// mu = "gembok". Sebelum baca/tulis "products" atau "nextID", WAJIB Lock() dulu.
// Selesai baca/tulis, WAJIB Unlock() biar goroutine lain bisa gantian pegang gemboknya.
// Dikelompokkan pakai var(...) karena products, nextID, dan mu ini SATU KESATUAN state yang saling terkait.
// "[]Product" = slice (array yang ukurannya bisa berubah-ubah, nambah/berkurang) isi Product.
// Slice adalah tipe data list paling umum dipakai di Go (mirip array di JS, tapi lebih fleksibel dari array Go biasa).
//
// "var products = ..." ditulis DI LUAR fungsi manapun (level package) —
// artinya variabel ini hidup selama program jalan dan bisa diakses dari fungsi mana saja di file ini.
// Untuk sekarang, INI peran sementara sebagai "database" kita: cuma nyimpen di RAM,
// datanya HILANG setiap kali server di-restart. Nanti ini yang bakal kita ganti jadi database beneran.
/*Poin penting:

{ID: 1, Name: "...", Price: ...} ini disebut struct literal — cara bikin instance struct langsung dengan isi nilainya.
Variabel di level package (di luar func) itu package-scoped, beda sama variabel di dalam fungsi yang cuma hidup selama fungsi itu jalan. Nanti pas tes wawancara, ini penting buat jelasin kenapa data "nyantol" di antar-request.
Kalau ditanya "ini bukannya database?" — jawab jujur: ini in-memory storage, dipakai buat belajar/prototyping cepat, di production harus diganti database beneran (Postgres/MySQL/dst) — tapi pola kodenya nanti gak jauh beda.*/
// "slice" = array yang bisa berubah ukuran (beda dari array biasa yang ukurannya fix).
// Dideklarasi di LEVEL PACKAGE (di luar function manapun) supaya:
// 1. Bisa diakses dari handler manapun tanpa perlu dioper sebagai parameter
// 2. Isinya "hidup" terus selama program jalan -> ini "database" sementara kita (in-memory)
// Catatan: ini SEMENTARA buat belajar. Kalau server di-restart, data balik ke 2 item awal ini.

// var nextID = 3

// counter manual buat nentuin ID product baru pas ada yang di-create.
// dimulai dari 3 karena ID 1 dan 2 udah kepake data awal diatas.

func withCORS(next http.Handler) http.Handler {
	// ini pola "middleware": fungsi yang menerima satu handler, dan ME-RETURN henaler baru
	// yang menjalankan logic tambahan SEBELUM memanggil handler aslinya (next)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-control-Allow-Origin", "*")
		// "*" = izinkan request dari origin manapun. Buat belajar/tes ini oke.
		// di production biasanya diganti domain spesifik (misal= "https://app.com")

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		// kasih tau browser: method dan header apa saja yang boleh dipakai buat manggil API ini

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		// browser, SEBELUM kirim request beneran (misal POST) suka kirim "preflight request"
		// pakai method OPTIONS dulu buat nanya "boleh ga nih saya kirim POST kesini?".
		// kalau kita tidak jawab dengan OPTIONS dengan benar, request aslinya gak akan pernah dikirim
		// browser sama sekali (gagal di sisi browser, sebelum sempat nyampe ke server logic kamu).

		next.ServeHTTP(w, r)
		// kalau bukan OPTIONS, lanjutkan ke handler asli (routing mux kita yang biasa)
	})
}

func main() {
	// func main() TITIK MASUK program. ketika program dijalankan, maka fungsi main() ini yang pertama kali dieksekusi.
	// namanya harus sama persis "main" gak boleh diganti.
	// fmt.Println("Hello World")
	// Println = perintah untuk menampilkan teks ke layar. "Hello World" = teks yang mau ditampilkan.
	// mirip console.log() di JavaScript, System.out.println() di Java, print() di Python, echo di PHP, dan sebagainya.

	/// ROUTES
	// http.HandleFunc("/", helloHandler)
	// // HandleFunc = "daftarkan": kalau ada request masuk ke path "/" jalankan fungsi helloHandler()
	// // ini seperti bikin route di Express.js
	// http.HandleFunc("/products", productsHandler)
	// daftarkan route baru: kalau ada request masuk ke path "/product" jalankan fungsi productHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", listProducts)
	mux.HandleFunc("POST /products", createProduct)
	mux.HandleFunc("GET /products/{id}", getProduct)
	mux.HandleFunc("PUT /products/{id}", updateProduct)
	mux.HandleFunc("DELETE /products/{id}", deleteProduct)
	// bikin "router" baru (ServeMux) biar bisa daftarin route lebih dari 1.
	// nanti kita kasih router ini ke ListenAndServe() biar servernya tau route mana yang dipake.
	fmt.Println("Server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", withCORS(mux))
	// Sekarang kita oper "mux" (bukan nil kayak sebelumnya), supaya server pakai
	// routing table yang baru kita susun di atas.
	// sekarang kita TANGKAP hasil error-nya ke variabel "err"
	if err != nil {
		log.Fatal("Error starting server:", err)
		// log.Fatal = kalau ada error, tulis errornya ke layar dan langsung hentikan program. mirip panic() di Go.
		// jadi kalau port kepakai lagi, akan LIHAT penjelasannya di layar, tapi program langsung berhenti. ini lebih baik daripada program jalan terus tapi servernya gak bisa jalan.

	}
	// ListenAndServe = nyalain server, "dengerin" request yang masuk di port 8080
	// baris ini BLOCKING, artinya program akan berhenti di baris ini dan menunggu request masuk. Jadi kalau ada baris kode lain di bawahnya, baris itu TIDAK AKAN DIEKSEKUSI.
	// selama server nyala. itu normal buat web server, memang harus terus hidup nunggu request.
}

// func helloHandler(w http.ResponseWriter, r *http.Request) {
// 	// setiap handler WAJIB punya signature persis seperti ini: (w http.ResponseWriter, r *http.Request)
// 	// w = "wadah" buat menulis response yang mau dikirim balik ke client
// 	// r = data request yang masuk (method, body, url, header, dll)
// 	fmt.Fprintln(w, "Hello World")
// 	// Fprintln = sama kayak Println, tapi outputnya ditulis ke "wadah" w, bukan ke layar. Jadi nanti teks "Hello World" ini dikirim balik ke client.
// }

// func productsHandler(w http.ResponseWriter, r *http.Request) {
// 	// bikin contoh data product
// 	// product := Product{
// 	// 	ID:    1,
// 	// 	Name:  "Contoh Produk",
// 	// 	Price: 10000.0,
// 	// }
// 	// // untuk sekarang data masihh hardcode.

// 	// Satu url "/products" ini bakal nanganin DUA metod berbeda:
// 	//  GET /products = ambil semua product
// 	//  POST /products = bikin product baru
// 	// makanya kita cek r.Method dulu, baru lempar ke fungsi yang sesuai.
// 	switch r.Method {
// 	case http.MethodGet:
// 		listProducts(w, r)
// 	case http.MethodPost:
// 		createProduct(w, r)
// 	default:
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		// http.Error = helper bawaan buat kirim error singkat + status code sekaligus
// 	}
// }

func listProducts(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	// Lock di awal fungsi, Unlock DIJAMIN jalan pas fungsi ini selesai (defer),
	// baik selesai normal maupun karena "return" di tengah (misal kena error).
	// Ini kenapa "defer mu.Unlock()" jadi pola WAJIB, bukan cuma gaya-gayaan.

	// set header Content-Type ke application/json supaya client tau kalau response ini JSON
	w.Header().Set("Content-Type", "application/json")
	// encode data products ke JSON dan tulis ke response
	json.NewEncoder(w).Encode(products)
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	// bikin struct baru buat nampung data product yang dikirim client
	var input Product
	// decode JSON dari request body ke struct input
	err := json.NewDecoder(r.Body).Decode(&input)
	// r.Body = isi request yang dikirim client (JSON dari body POST-nya)
	// Decode(&input) = baca JSON dari body, lalu ISI ke variabel input.
	// Pakai &input (pointer) karena Decode perlu NULIS LANGSUNG ke variabel kita,
	// bukan cuma dapat copy-nya.
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
		// "return" di sini PENTING: kalau body-nya rusak/bukan JSON valid,
		// kita harus berhenti di sini, jangan lanjut proses data yang gak jelas isinya.
	}
	mu.Lock()
	defer mu.Unlock()

	input.ID = nextID
	nextID++
	// kasih ID baru ke product yang dikirim client, terus naikkan counter nextID biar unik.

	products = append(products, input)
	// tambahkan product baru ke slice products (database sementara kita)
	// append() = built-in function Go buat nambah item ke slice.
	// WAJIB ditampung ulang ke "products" (products = append(...)) karena append
	// bisa aja bikin slice baru di memory kalau kapasitas lama udah penuh.

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// StatusCreated = HTTP 201, konvensi standar REST buat response setelah create sukses.
	// PENTING: WriteHeader harus dipanggil SEBELUM Encode, karena begitu ada tulisan
	// pertama ke response, status code otomatis "terkunci" ke 200.
	json.NewEncoder(w).Encode(input)
}

func findProductIndex(id int) int {
	// PENTING BANGET: fungsi ini SENGAJA TIDAK Lock/Unlock sendiri.
	// Dia cuma helper yang selalu dipanggil dari DALAM handler yang SUDAH pegang lock.
	// Kalau di sini ikut Lock() lagi -> DEADLOCK: mutex yang sama dikunci dobel,
	// program nge-hang selamanya nunggu gembok yang dia pegang sendiri.
	// helper kecil: cari posisi (index) produk di slice berdasarkan ID.
	// dipakai berkali-kali (get/update/delete), jadi kita bikin fungsi terpisah biar gak bolak-balik nulis loop yang sama. -> prinsip DRY (Don't Repeat Yourself)
	for i, p := range products {
		if p.ID == id {
			return i
		}
	}
	return -1 // kalau gak ketemu, return -1
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	// PathValue("id") = ambil value dari path parameter ":id" (misal /products/3 → "3") tapi tipe nya string.
	// strconv.Atoi = convert string ke int. kalau gagal (misal "abc"), return error.
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()

	idx := findProductIndex(id)
	if idx == -1 {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products[idx])
}

func updateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()

	idx := findProductIndex(id)
	if idx == -1 {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	var input Product
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	input.ID = id         // pastikan ID tetap sama
	products[idx] = input // tanpa data lama di posisi idx dengan data baru

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(input)
}

func deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()

	idx := findProductIndex(id)
	if idx == -1 {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	// hapus produk dari slice dengan cara bikin slice baru tanpa item di posisi idx
	products = append(products[:idx], products[idx+1:]...)
	// Trik standar Go buat HAPUS item slice di posisi idx:
	// gabungin elemen SEBELUM idx (products[:idx]) + elemen SETELAH idx (products[idx+1:])
	// "..." di sini nge-spread slice kedua satu-satu, biar hasilnya tetap slice datar (bukan nested)
	w.WriteHeader(http.StatusNoContent) // HTTP 204: sukses tapi gak ada content dikirim balik
}

/*Kalau kamu coba hapus mu.Lock()/mu.Unlock() dari createProduct terus ulangin test ini, go run -race bakal teriak WARNING: DATA RACE lengkap sama stack trace-nya. Dengan mutex terpasang, harusnya bersih tanpa warning.

Poin penting buat interview:

Race condition ≠ selalu error, itu kadang jalan normal, kadang korup — makanya bahaya, susah ke-reproduce.
defer mu.Unlock() = pola wajib biar lock selalu kelepas walau ada error di tengah jalan.
Helper function yang dipanggil dari dalam kode yang sudah locked → jangan lock lagi (deadlock).
go run -race = tool built-in buat nemuin race condition, gak perlu install apapun.*/
