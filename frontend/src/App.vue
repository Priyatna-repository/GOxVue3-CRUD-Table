<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import axios from 'axios'
import api from './lib/api'
// // import instance axios yang sudah dikonfigurasi

interface Product {
  id: number
  name: string
  price: number
}
// notif interface
interface Toast {
  id: number
  message: string
  type: 'success' | 'error'
}

// const API_URL = import.meta.env.VITE_API_URL // jika menggunakan axios tidak dipakai lagi ini line

const products = ref<Product[]>([])

const newProduct = reactive({
  name: '',
  price: 0,
})

const editingId = ref<number | null>(null)
const showForm = ref(false)
const searchQuery = ref('')
const currentPage = ref(1)
const itemsPerPage = 10

const toasts = ref<Toast[]>([])
let toastCounter = 0

function showToast(message: string, type: Toast['type'] = 'success') {
  const id = toastCounter++
  toasts.value.push({ id, message, type })
  setTimeout(() => {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }, 3000)
}

function extractErrorMessage(err: unknown): string {
  if (axios.isAxiosError(err) && err.response?.data?.error) {
    return err.response.data.error
  }
  return 'Terjadi kesalahan, coba lagi.'
}

const sortBy = ref<'name' | 'price' | null>(null)
const sortOrder = ref<'asc' | 'desc'>('asc')
const sortedProducts = computed(() => {
  if (!sortBy.value) return filteredProducts.value
  const sorted = [...filteredProducts.value]
    sorted.sort((a, b) => {
    let result = 0

    if (sortBy.value === 'name') {
      result = a.name.localeCompare(b.name)
      // localeCompare = cara yang BENAR buat bandingin string di JS.
      // Balikin angka negatif kalau a duluan secara alfabet, positif kalau b duluan, 0 kalau sama.
      // JANGAN pakai "a.name > b.name" -- itu bandingin berdasarkan urutan kode karakter
      // (unicode), bisa salah buat huruf besar/kecil campur atau karakter non-ASCII.
    } else if (sortBy.value === 'price') {
      result = a.price - b.price
      // buat angka, tinggal dikurangin: hasil negatif = a lebih kecil = a duluan
    }

    return sortOrder.value === 'asc' ? result : -result
    // buat descending, tinggal DIBALIK TANDANYA (dikali -1).
    // Trik ini ngehindarin nulis 2 fungsi compare terpisah buat asc vs desc.
  })

  return sorted
})

const filteredProducts = computed(() => {
  const query = searchQuery.value.toLowerCase().trim()
  if (!query) return products.value
  return products.value.filter((p) => p.name.toLowerCase().includes(query))
})

const totalPages = computed(() => {
  return Math.max(1, Math.ceil(filteredProducts.value.length / itemsPerPage))
})

const paginatedProducts = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  return sortedProducts.value.slice(start, start + itemsPerPage)
  // <- sebelumnya "filteredProducts.value.slice(...)", sekarang dari sortedProducts
})


watch(searchQuery, () => {
  currentPage.value = 1
})

function nextPage() {
  if (currentPage.value < totalPages.value) currentPage.value++
}

function prevPage() {
  if (currentPage.value > 1) currentPage.value--
}

function openCreateForm() {
  resetForm()
  showForm.value = true
}

function toggleSort(field: 'name' | 'price'){
  if (sortBy.value === field){ 
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = field
    sortOrder.value = 'asc'
  }
}
function nameSortTooltip() {
  if (sortBy.value !== 'name') return 'A-Z'
  // belum ada sorting di kolom Nama -> klik bakal mulai dari A-Z
  return sortOrder.value === 'asc' ? 'Z-A' : 'A-Z'
  // udah aktif -> tawarin kebalikannya (itu yang bakal kejadian kalau diklik)
}

function priceSortTooltip() {
  if (sortBy.value !== 'price') return 'low'
  return sortOrder.value === 'asc' ? 'high' : 'low'
}


// async function fetchProducts() {
//   const res = await fetch(`${API_URL}/products`)
//   products.value = await res.json()

//   if (currentPage.value > totalPages.value) {
//     currentPage.value = totalPages.value
//   }
// }
async function fetchProducts() {
  try {
    const res = await api.get<Product[]>('/products')
    // api.get<Product[]>(...) = generic TypeScript, ngasih tau axios "response.data
    // itu tipenya Product[]", jadi res.data langsung ke-type tanpa perlu cast manual.
    products.value = res.data
    // res.data = hasil JSON yang SUDAH di-parse otomatis. Gak ada lagi "await res.json()"
    // kayak versi fetch -- ini yang paling kerasa bedanya.

    if (currentPage.value > totalPages.value) {
      currentPage.value = totalPages.value
    }
  } catch (err) {
    // console.error('Gagal mengambil data produk:', err)
    showToast(extractErrorMessage(err), 'error')
  }
}

function resetForm() {
  newProduct.name = ''
  newProduct.price = 0
  editingId.value = null
  showForm.value = false
}

function startEdit(product: Product) {
  newProduct.name = product.name
  newProduct.price = product.price
  editingId.value = product.id
  showForm.value = true
}

// async function saveProduct() {
//   if (editingId.value === null) {
//     await fetch(`${API_URL}/products`, {
//       method: 'POST',
//       headers: { 'Content-Type': 'application/json' },
//       body: JSON.stringify(newProduct),
//     })
//   } else {
//     await fetch(`${API_URL}/products/${editingId.value}`, {
//       method: 'PUT',
//       headers: { 'Content-Type': 'application/json' },
//       body: JSON.stringify(newProduct),
//     })
//   }
//   resetForm()
//   await fetchProducts()
// }
async function saveProduct() {
  const isEdit = editingId.value !== null
  try {
    if (editingId.value === null) {
      await api.post('/products', newProduct)
      // POST: langsung kasih object-nya sebagai parameter kedua, TANPA JSON.stringify
      // manual dan TANPA nulis header Content-Type -- axios yang urus otomatis.
    } else {
      await api.put(`/products/${editingId.value}`, newProduct)
    }
    resetForm()
    await fetchProducts()
    showToast(isEdit ? 'Produk berhasil diupdate' : 'Produk berhasil ditambahkan')
  } catch (err) {
    // console.error('Gagal menyimpan produk:', err)
    // alert('Gagal menyimpan produk, coba lagi.')
    showToast(extractErrorMessage(err), 'error')
  }
}

// async function deleteProduct(id: number) {
//   const confirmed = confirm('Yakin mau hapus produk ini?')
//   if (!confirmed) return

//   await fetch(`${API_URL}/products/${id}`, {
//     method: 'DELETE',
//   })
//   await fetchProducts()
// }

// onMounted(() => {
//   fetchProducts()
// })
async function deleteProduct(id: number) {
  const confirmed = confirm('Yakin mau hapus produk ini?')
  if (!confirmed) return

  try {
    await api.delete(`/products/${id}`)
    await fetchProducts()
     showToast('Produk berhasil dihapus')
  } catch (err) {
    // console.error('Gagal menghapus produk:', err)
    // alert('Gagal menghapus produk, coba lagi.')
     showToast(extractErrorMessage(err), 'error')
  }
}

onMounted(() => {
  fetchProducts()
})
</script>

<template>
  <div class="container">
    <div class="header">
      <h1>Daftar Produk</h1>
      <button
        type="button"
        class="icon-btn primary tooltip"
        data-tooltip="Tambah produk baru"
        @click="openCreateForm"
      >
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
          <line x1="12" y1="5" x2="12" y2="19" />
          <line x1="5" y1="12" x2="19" y2="12" />
        </svg>
      </button>
    </div>

    <div v-if="showForm" class="form-card">
      <form @submit.prevent="saveProduct" class="form">
        <input v-model="newProduct.name" type="text" placeholder="Nama produk" required />
        <input v-model.number="newProduct.price" type="number" placeholder="Harga" required />
        <button type="submit" class="btn primary">{{ editingId ? 'Update' : 'Simpan' }}</button>
        <button type="button" class="btn" @click="resetForm">Batal</button>
      </form>
    </div>

    <input
      v-model="searchQuery"
      type="text"
      placeholder="Cari produk berdasarkan nama..."
      class="search-input"
    />

    <table>
      <thead>
        <tr>
          <th>ID</th>
          <th @click="toggleSort('name')" class="sortable tooltip" :data-tooltip="nameSortTooltip()">
            Nama
            <span v-if="sortBy === 'name'">{{ sortOrder === 'asc' ? '▲' : '▼' }}</span>
          </th>
          <th @click="toggleSort('price')" class="sortable tooltip" :data-tooltip="priceSortTooltip()">
            Harga
            <span v-if="sortBy === 'price'">{{ sortOrder === 'asc' ? '▲' : '▼' }}</span>
          </th>

          <th>Aksi</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="product in paginatedProducts" :key="product.id">
          <td>{{ product.id }}</td>
          <td>{{ product.name }}</td>
          <td>Rp{{ product.price.toLocaleString('id-ID') }}</td>
          <td class="actions">
            <button
              type="button"
              class="icon-btn tooltip"
              data-tooltip="Edit produk"
              @click="startEdit(product)"
            >
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M12 20h9" />
                <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
              </svg>
            </button>
            <button
              type="button"
              class="icon-btn danger tooltip"
              data-tooltip="Hapus produk"
              @click="deleteProduct(product.id)"
            >
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <polyline points="3 6 5 6 21 6" />
                <path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" />
                <path d="M10 11v6" />
                <path d="M14 11v6" />
              </svg>
            </button>
          </td>
        </tr>
        <tr v-if="paginatedProducts.length === 0">
          <td colspan="4" class="empty">Tidak ada produk ditemukan</td>
        </tr>
      </tbody>
    </table>

    <div class="pagination">
      <button type="button" class="btn" :disabled="currentPage === 1" @click="prevPage">‹ Sebelumnya</button>
      <span>Halaman {{ currentPage }} dari {{ totalPages }}</span>
      <button type="button" class="btn" :disabled="currentPage === totalPages" @click="nextPage">Berikutnya ›</button>
    </div>
     <div class="toast-container">
      <div v-for="toast in toasts" :key="toast.id" class="toast" :class="toast.type">
        {{ toast.message }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.container {
  max-width: 800px;
  margin: 40px auto;
  font-family: sans-serif;
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.form-card {
  background: #f9fafb;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 16px;
  margin-bottom: 16px;
}

.form {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.form input {
  flex: 1;
  min-width: 140px;
}

input {
  padding: 8px 10px;
  border: 1px solid #ddd;
  border-radius: 6px;
}

.search-input {
  width: 100%;
  margin-bottom: 16px;
  box-sizing: border-box;
}

table {
  border-collapse: collapse;
  width: 100%;
}

th, td {
  border: 1px solid #eee;
  padding: 10px 12px;
  text-align: left;
}

th {
  background: #f4f4f4;
}

.empty {
  text-align: center;
  color: #999;
  padding: 24px;
}

.actions {
  display: flex;
  gap: 6px;
}

.btn {
  padding: 6px 14px;
  border: 1px solid #ddd;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
}

.btn:hover:not(:disabled) {
  background: #f0f0f0;
}

.btn.primary {
  background: #2563eb;
  color: #fff;
  border-color: #2563eb;
}

.btn.primary:hover {
  background: #1d4ed8;
}

.btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  border: 1px solid #ddd;
  background: #fff;
  cursor: pointer;
  color: #444;
}

.icon-btn:hover {
  background: #f0f0f0;
}

.icon-btn.primary {
  background: #2563eb;
  color: #fff;
  border-color: #2563eb;
}

.icon-btn.primary:hover {
  background: #1d4ed8;
}

.icon-btn.danger:hover {
  background: #fee2e2;
  color: #dc2626;
  border-color: #dc2626;
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  margin-top: 16px;
}

.tooltip {
  position: relative;
}

.tooltip::after {
  content: attr(data-tooltip);
  position: absolute;
  bottom: 125%;
  left: 50%;
  transform: translateX(-50%);
  background: #333;
  color: #fff;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  white-space: nowrap;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.15s ease;
  z-index: 10;
}

.tooltip:hover::after {
  opacity: 1;
}

.sortable {
  cursor: pointer;
  user-select: none;
  /* user-select: none = biar teks header gak ke-select pas diklik berkali-kali */
}

.sortable:hover {
  background: #e5e5e5;
}

.toast-container {
  position: fixed;
  top: 20px;
  right: 20px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  z-index: 100;
}

.toast {
  padding: 12px 18px;
  border-radius: 8px;
  color: #fff;
  font-size: 14px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  animation: toast-in 0.2s ease;
}

.toast.success {
  background: #16a34a;
}

.toast.error {
  background: #dc2626;
}

@keyframes toast-in {
  from {
    transform: translateX(24px);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}
</style>
<!-- Konsep paling penting buat dipahami di step ini (favorit ditanya interview Vue):

<script setup lang="ts"> = Composition API — semua yang dideklarasi di sini (variable, function) otomatis bisa dipakai langsung di <template>, gak perlu return {} manual kayak Options API versi lama.
ref() = cara Vue bikin data "reactive". Di dalam <script> harus pakai .value, tapi di dalam <template> Vue otomatis unwrap, jadi ditulis product.id bukan product.id.value. Ini sering bikin bingung pemula, hafalin aturannya.
onMounted = salah satu lifecycle hook, jalan pas komponen "menempel" ke DOM. Ada juga onUnmounted, dst — tapi buat CRUD sederhana ini yang paling sering dipakai.
<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
// ref = fungsi buat bikin data REACTIVE (Vue otomatis update tampilan kalau nilainya berubah)
// onMounted = "lifecycle hook", jalan SEKALI pas komponen ini pertama kali muncul di layar

const API_URL = import.meta.env.VITE_API_URL
// import.meta.env = objek bawaan Vite berisi semua env var yang diawali VITE_.
// Ditarik jadi 1 konstanta di sini, biar gampang dipakai berkali-kali di bawah.

interface Product {
  id: number
  name: string
  price: number
}
// interface TypeScript ini HARUS cocok sama struct Product di Go kamu (field: id, name, price)
// karena ini bentuk data yang dikirim balik sebagai JSON dari API.

const products = ref<Product[]>([])
// products = variable reactive berisi ARRAY dari Product, mulai dari array kosong.
//di dalam <script>, akses/ubah nilainya pakai products.value (WAJIB pakai .value di sini).

const newProduct = reactive({
  name: '',
  price: 0,
})
// reactive() vs ref(); reactive() dipakai buat OBJECT yang field-nya banyak dan saling terkait
// (di sini: form input). Aksesnya LANGSUNG tanpa .value (newProduct.name, bukan newProducet.value.name).
// bedanya dengan ref(): reactive gak bisa di-REASSIGN seluruh object-nya (newProduct = {...} akan ERROR),
// harus ubah field satu-satu (newProduct.name = "..."). kalau butuh reassign seluruh value, pakai ref.

const editingId = ref<number | null>(null)
  // null = lagi mode "ceate" (tambah baru)
  // ada isinya (angka ID) = lagi mode "Edit" produk dengan ID tersebut.
  // pola ini umum banget: 1 form dipakai buat 2 fungsi (create dan update)
  // dibedakan lewat 1 state ini, ketimbang bikin form terpisah double.

// async function fetchProducts(){
//   const res = await fetch('http://localhost:8082/products')
//   // fetch() = dungsi bawaan browser buat manggil API, sama konsepnya kayak curl tapi dari JS.
//   // await = tunggu response-nya selesai dulu sebelum lanjut baris berikutnya  (async/await).

//   products.value = await res.json()
//   // res.json() = parse body response (string JSON) jadi object/array JS biasa.
//   // hasilnya ditaruh ke products.value -> otomatis bikin tabel dibawah re-render sendiri.
// }


function resetForm() {
  newProduct.name = ''
  newProduct.price = 0
  editingId.value = null
}

function startEdit(product: Product) {
  newProduct.name = product.name
  newProduct.price = product.price
  editingId.value = product.id
  // isi form pakai data produk yang di klik, tandai kita lagi edit produk ID ini
}

// async function saveProduct() {
//   if (editingId.value === null){
//     //MODE CREATE
//     await fetch('http://localhost:8082/products', {
//       method: 'POST',
//       headers: {'Content-type': 'application/json'},
//       body: JSON.stringify(newProduct), // untuk create baru
//     })
//   } else {
//     // MODE UPDATE
//     await fetch(`http://localhost:8082/products/${editingId.value}`,{
//       method: 'PUT',
//       headers:{'Content-Type': 'application/json'},
//       body: JSON.stringify(newProduct),
//     })
//     // templet literal (backtik `` + ${...} buat nyisipakan ID ke URL.)
//     // ini pasangan persis dari r.pathValue("id") di backend yang baca ID dari path URL.
//   }
//   resetForm()
//   await fetchProducts()
// }


// async function deleteProduct(id:number) {
//   const confirmed = confirm('yakin hapus produk ini?')
//   if (!confirmed) return
//   // confirm() = dialog konfirmasi bawaan browser, return true/false tergantung user klik OKE/Cencle

//   await fetch(`http://localhost:8082/products/${id}`, {
//     method: 'DELETE'
//   })
//   await fetchProducts()
// }

// async function createProduct() {
//   await fetch('http://localhost:8082/products',{
//     method: 'POST',
//     headers: { 'Content-Type': 'application/json'},
//     body: JSON.stringify(newProduct),
//     // JSON.stringify = convert object JS jadi teks JSON, ini yang jadi "body" request POST-nya.
//   })

// newProduct.name = ''
// newProduct.price = 0
// //reset form setelah submit sukses

// await fetchProducts()
// // fetch ulang seluruh list produk biar tabel keupdate menampilkan produk baru + ID asli dari backend.
// // ini pendekatan paling simple dan aman: bukan yang paling optimal performa-nya 
// // tapi paling gampang dijelaskan dan paling kecil kemungkinan datanya "melesat" dari backend.
// }

async function fetchProducts() {
  const res = await fetch(`${API_URL}/products`)
  products.value = await res.json()
}

async function saveProduct() {
  if (editingId.value === null) {
    await fetch(`${API_URL}/products`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(newProduct),
    })
  } else {
    await fetch(`${API_URL}/products/${editingId.value}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(newProduct),
    })
  }
  resetForm()
  await fetchProducts()
}

async function deleteProduct(id: number) {
  const confirmed = confirm('yakin hapus produk ini?')
  if (!confirmed) return

  await fetch(`${API_URL}/products/${id}`, {
    method: 'DELETE',
  })
  await fetchProducts()
}

onMounted(() => {
  fetchProducts()
})
// begitu komponen ini muncul di layar (pas halaman pertama kali dibuka), langsung fetchProducts()

</script>

<template>
  <div class="container">
    <h1>Daftar Produk</h1>
    <form @submit.prevent="saveProduct" class="form">
      <!-- @submit = event listener buat event "submit" form
            . prevent = modifier, otomatis manggil event.preventDefault()
            supaya browser TIDAK reaload halaman (perilaku default HTML form submit)
      <input v-model="newProduct.name" type="text" placeholder="Nama Produk" required/>
      <input v-model.number="newProduct.price" type="number" placeholder="Harga Produk" required/>
      <!-- v-model = " two-way binding": input berubah -> newProduct.name ikut berubah, dan sebaliknya
            v-model.number = modifier tambahan, otomatis convert nilai input (string) jadi number
            biar newProduct.price beneran number bukan string "1800"
      <button type="submit">{{ editingId ? 'Update' : 'Tambah' }}</button>
      <!-- teks tombol berubah dinamis tergantung mode create/edit 
      <button v-if="editingId" type="button" @click="resetForm">Batal</button>
      <!-- v-if = tombol "Batal" cuma dirender kalau editingId ada isinya (lagi mode edit) 
    </form>
    <table>
      <thead>
        <tr>
          <th>ID</th>
          <th>Nama</th>
          <th>Harga</th>
          <th>Aksi</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="product in products" :key="product.id">
          <!-- v-for = loop, mirip .map() di React tapi langsung di template.
               :key WAJIB diisi (di sini pakai product.id) -> Vue butuh ini buat
               ngelacak elemen mana yang berubah, biar re-render efisien. 
          <td>{{ product.id }}</td>
          <td>{{ product.name }}</td>
          <td>{{ product.price }}</td>
          <!--n{{ }} = text interpolation, nampilkan nilai variable langsung di HTML 
           <td>
            <button type="button" @click="startEdit(product)">Edit</button>
            <button type="button" @click="deleteProduct(product.id)">Hapus</button>
            <!-- @click="fn(argumen)" -> cara manggil function dengan parameter dari template 
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
/* "scoped" artinya CSS ini CUMA berkau untuk komponen ini, ga bocor ke komponen lain */
.container{
  max-width: 700px;
  margin: 40px auto;
  font-family: sans-serif;
}
.form {
  display: flex;
  gap: 8px;
  margin-bottom: 20px;
}
input {
  paddding: 6px 6px;
}
table {
  border-colaps: collapse;
  width: 100%
}
th, td {
  border: 1px solid #ccc;
  padding:8px 12px;
  text-align: left;
}
th {
  background: #f4f4f4;
}
button {
  margin-right: 4px;
}
</style> -->