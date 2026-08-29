# Golearn Backend

REST API CRUD "Product" (`id`, `name`, `price`), dibuat dalam beberapa versi untuk latihan — dari yang paling sederhana (in-memory) sampai yang lebih production-ready (PostgreSQL + layered architecture).

## Struktur project

| Folder | Port | Storage | Framework | Struktur kode |
|---|---|---|---|---|
| `main.go` | 8080 | in-memory | net/http | flat, 1 file |
| `gin-version/` | 8081 | PostgreSQL | Gin | flat, 1 file |
| `db-version/` | 8082 | PostgreSQL | net/http | flat, 1 file |
| `structured-version/` | 8083 | PostgreSQL | net/http / Gin | layered (`config` / `database` / `models` / `repository` / `handlers` / `middleware`) |

Semua versi ber-database (semua kecuali `main.go`) terhubung ke database yang sama: `golearn_db`, tabel `products`.

## Persiapan sekali di awal

### 1. Install dependency Go
```bash
go mod tidy
```

### 2. Setup database PostgreSQL
```bash
sudo -u postgres psql
```
```sql
CREATE ROLE golearn_user WITH LOGIN PASSWORD 'golearn123';
CREATE DATABASE golearn_db OWNER golearn_user;
\q
```

Buat tabelnya:
```bash
psql -h localhost -U golearn_user -d golearn_db
```
```sql
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    price NUMERIC NOT NULL
);
```

Insert Data dummy:
```bash
psql -h localhost -U golearn_user -d golearn_db
```
```sql
INSERT INTO products (name, price)
VALUES
    ('Laptop', 8500000),
    ('Keyboard Mechanical', 750000),
    ('Mouse Wireless', 350000),
    ('Monitor 24 Inch', 2200000),
    ('USB-C Hub', 450000);
```

Cek hasilnya:
```bash
SELECT * FROM products;
```

### 3. Setup `.env`
Copy `.env.example` jadi `.env`, isi sesuai kredensial di atas:
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=golearn_user
DB_PASSWORD=golearn123
DB_NAME=golearn_db
```
`.env` **tidak boleh** ke-commit ke Git (sudah ada di `.gitignore`).

## Menjalankan server

```bash
go run .                     # main.go        -> in-memory,        port 8080
go run ./gin-version         # gin-version     -> Gin + Postgres,   port 8081
go run ./db-version          # db-version      -> net/http + Postgres, port 8082
go run ./structured-version  # structured-version -> layered + Postgres, port 8083
```

## API Endpoints

| Method | Path | Deskripsi |
|---|---|---|
| GET | `/products` | List semua produk |
| GET | `/products/{id}` | Get 1 produk by ID |
| POST | `/products` | Tambah produk baru |
| PUT | `/products/{id}` | Update produk |
| DELETE | `/products/{id}` | Hapus produk |

## Test cepat via curl

```bash
curl http://localhost:8080/products
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Kopi Susu","price":18000}'
curl http://localhost:8080/products/1
curl -X PUT http://localhost:8080/products/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Kopi Susu Gula Aren","price":20000}'
curl -X DELETE http://localhost:8080/products/1 -i
```

## Cek database via DBeaver

| Field | Isi |
|---|---|
| Host | `localhost` |
| Port | `5432` |
| Database | `golearn_db` |
| Username | `golearn_user` |
| Password | `golearn123` |

## Referensi perintah Go

```bash
go mod init <nama_module>   # inisialisasi module baru (sekali di awal project), mirip package.json
go mod tidy                 # sinkronin go.mod & go.sum sesuai import yang benar-benar dipakai
go get <package>             # install package luar, otomatis update go.mod & go.sum
go run .                     # compile + langsung jalankan, dari folder saat ini
go run ./<folder>            # jalankan package main yang ada di folder tertentu
go build -o <output> .       # compile jadi binary, TIDAK langsung dijalankan
```
