# Golearn Frontend

Frontend Vue 3 + TypeScript buat CRUD "Product", terhubung ke backend Go ([../backend](../backend)). Nampilin tabel produk dengan search, pagination, dan form Create/Update/Delete (icon + tooltip).

## Fitur

- List produk dalam tabel (fetch dari REST API)
- Tambah produk baru (form muncul lewat tombol `+`)
- Edit produk (klik icon pensil di baris tabel, form ke-isi otomatis)
- Hapus produk (klik icon tempat sampah, ada konfirmasi)
- Search/filter produk berdasarkan nama
- Pagination client-side (5 baris per halaman)

## Stack

- Vue 3 (Composition API, `<script setup>`) or axios
- TypeScript
- Vite

## Persiapan

### 1. Install dependency
```bash
npm install
```

### 2. Setup `.env`
Copy `.env.example` jadi `.env`, isi dengan URL backend yang mau dipakai:
```
VITE_API_URL=http://localhost:8080
```

Ganti port sesuai versi backend yang mau di-tes (lihat [../backend/README.md](../backend/README.md)):

| Port | Versi backend |
|---|---|
| 8080 | `main.go` — in-memory |
| 8081 | `gin-version` — Gin + Postgres |
| 8082 | `db-version` — net/http + Postgres |
| 8083 | `structured-version` — layered + Postgres |

**Penting:** Vite cuma baca `.env` sekali pas server nyala. Kalau `.env` diubah, `npm run dev` harus di-restart (`Ctrl+C` lalu jalankan lagi).

### 3. Pastikan backend jalan
Backend harus running duluan di port yang sesuai `.env` (lihat [../backend/README.md](../backend/README.md)), kalau tidak tabel bakal kosong / muncul error CORS atau `Failed to fetch` di console browser.

## Menjalankan

```bash
npm run dev
```
Buka `http://localhost:5173`.

## Build production

```bash
npm run build
```
Jalanin type-check (`vue-tsc`) + compile ke folder `dist/`.

## Struktur penting

```
src/
├── App.vue       <- seluruh UI & logic CRUD ada di sini (1 komponen)
└── main.ts        <- entry point, mount App.vue ke DOM
```

## Konsep Vue yang dipakai (referensi cepat)

| Konsep | Kegunaan di project ini |
|---|---|
| `ref()` | data reactive tunggal (`products`, `editingId`, `currentPage`, dst) |
| `reactive()` | object form (`newProduct`) |
| `computed()` | data turunan: `filteredProducts`, `totalPages`, `paginatedProducts` |
| `watch()` | reset `currentPage` ke 1 tiap kali `searchQuery` berubah |
| `onMounted()` | fetch data produk pertama kali komponen muncul |
| `v-model` | binding form input ↔ state |
| `v-for` / `v-if` | render list tabel & tampil/sembunyi form |
| `import.meta.env` | baca `VITE_API_URL` dari `.env` |

## Recommended IDE Setup

[VS Code](https://code.visualstudio.com/) + [Vue (Official)](https://marketplace.visualstudio.com/items?itemName=Vue.volar) (matikan Vetur kalau masih terpasang).
