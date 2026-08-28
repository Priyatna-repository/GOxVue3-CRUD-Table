/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_URL: string
}
// Ini "ngajarin" TypeScript: "import.meta.env.VITE_API_URL itu tipenya string".
// Tanpa ini, TypeScript nganggep import.meta.env.VITE_API_URL tipenya "any",
// gak ada autocomplete dan gak ke-detect kalau kamu salah ketik nama variabelnya.

interface ImportMeta {
  readonly env: ImportMetaEnv
}
