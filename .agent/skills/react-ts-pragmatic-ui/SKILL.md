---
name: react-ts-pragmatic-ui
description: Standar pengembangan frontend React + TypeScript dengan TanStack Query, state handling lengkap (loading/error/empty), validasi input nilai, dan UI akademik yang bersih. Gunakan saat membangun halaman, form, tabel, atau state management di /frontend.
---

# React TypeScript Pragmatic UI (`/frontend`)

## 1. TypeScript & Data Fetching
- Wajib **TypeScript strict mode** tanpa penggunaan tipe `any` (gunakan tipe domain eksplisit, `unknown` dengan type guard bila perlu).
- Gunakan **TanStack Query** (`useQuery`, `useMutation`, `queryClient.invalidateQueries`) untuk seluruh server-state fetching, caching, dan sinkronisasi data.

## 2. Tiga State Wajib di Setiap Halaman / Tabel
Setiap view yang memuat data dari API wajib menangani dan merender 3 state secara eksplisit:
1. **Loading State:** Tampilkan skeleton atau spinner yang rapi saat `isLoading`/`isPending`.
2. **Error State:** Tampilkan pesan error API yang informatif beserta tombol **Retry** (`refetch`).
3. **Empty State:** Tampilkan informasi yang jelas dan membantu ketika array data kosong atau hasil pencarian/filter nihil.

## 3. Form Penilaian Dosen & Validasi Client-Side
- Tabel/form input nilai dosen wajib memvalidasi angka pada rentang **`0–100`** per sel sebelum dikirim ke API (tampilkan feedback error langsung pada sel yang tidak valid).
- Tampilkan indikator status per komponen (`LULUS` / `PERLU REMEDIAL` / `TIDAK LULUS`) secara jelas dan real-time berdasarkan batas lulus komponen (termasuk batas `70` untuk `OSCE` dan cap remedial `70`).
- Halaman blok & komponen wajib menampilkan indikator real-time total bobot (harus `100%`).

## 4. Prinsip Desain UI
- Desain bersih, profesional, dan **kontras tinggi** (WCAG AA) dengan fokus pada keterbacaan tabel akademik, status badge, dan hierarki informasi.
- Hindari animasi berlebihan, efek dekoratif yang mengganggu, atau layout yang padat tanpa ruang bernapas.
