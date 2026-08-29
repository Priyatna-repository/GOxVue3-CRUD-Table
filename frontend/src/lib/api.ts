import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})
// axios.create() = bikin "instance" axios dengan config default.
// baseURL di-set SEKALI di sini -- semua pemanggilan lewat "api" nanti
// otomatis nempel ke URL ini, gak perlu tulis ulang API_URL di tiap function.

export default api
