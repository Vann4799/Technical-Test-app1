# Product Requirements Document

## Sistem Manajemen Data Mahasiswa

Dokumen ini menjadi acuan utama implementasi project technical test. Jika konteks percakapan habis, baca file ini terlebih dahulu sebelum menulis atau mengubah kode.

## 1. Ringkasan Proyek

Nama proyek: Sistem Manajemen Data Mahasiswa

Tujuan: membangun aplikasi full-stack untuk mengelola data mahasiswa dan jurusan menggunakan React, Golang, PostgreSQL, REST API, Swagger, dan Docker.

Aplikasi harus memperlihatkan kemampuan sebagai senior software developer: struktur rapi, API jelas, validasi kuat, UI mudah digunakan, dan seluruh akses database hanya dilakukan oleh backend.

## 2. Sumber Requirement

Requirement berasal dari:

- Diagram technical test Lambda Technology Solution.
- PDF `Prd Mahasiswa Management App.pdf`.

Jika ada perbedaan kecil antara diagram dan PDF, keputusan scope project ini adalah:

- Field pada diagram menjadi kebutuhan inti technical test.
- Requirement tambahan dari PDF seperti search, filter, sorting, pagination, dashboard, Swagger, Docker, dan struktur kode profesional tetap diimplementasikan.
- Field `email` dari PDF boleh ditambahkan sebagai field opsional/profesional, tetapi tidak boleh menghilangkan field inti dari diagram.

## 3. Tech Stack Wajib

Frontend:

- React.js
- Vite
- React Router DOM
- Axios
- Tailwind CSS
- React Hook Form
- Zod
- TanStack Query direkomendasikan untuk caching, refetch, loading state, dan error state.

Backend:

- Go / Golang
- Gin Framework
- GORM
- PostgreSQL Driver
- godotenv
- CORS middleware
- Swagger documentation

Database:

- PostgreSQL

Deployment:

- Docker
- Docker Compose untuk menjalankan frontend, backend, dan PostgreSQL.

## 4. Prinsip Arsitektur

Frontend hanya menjadi consumer API.

Frontend tidak boleh melakukan query database secara langsung.

Semua business logic, validasi server-side, query, relasi, search, filter, sorting, dan pagination dilakukan di backend.

Alur sistem:

```text
React Frontend
  -> HTTP Request via Axios
Golang Backend with Gin
  -> GORM
PostgreSQL Database
```

## 5. Modul Utama

### 5.1 Dashboard

Dashboard menampilkan:

- Total mahasiswa.
- Total jurusan.
- Statistik sederhana, misalnya jumlah mahasiswa per jurusan.

### 5.2 Modul Jurusan

Fitur:

- Tambah jurusan.
- Edit jurusan.
- Hapus jurusan.
- Lihat daftar jurusan.
- Lihat detail jurusan.
- Search jurusan berdasarkan nama jurusan, fakultas, atau jenjang.

### 5.3 Modul Mahasiswa

Fitur:

- Tambah mahasiswa.
- Edit mahasiswa.
- Hapus mahasiswa.
- Lihat daftar mahasiswa.
- Lihat detail mahasiswa.
- Relasi mahasiswa ke jurusan.
- Search berdasarkan nama atau NIM.
- Filter berdasarkan jurusan.
- Sorting.
- Pagination.

## 6. Desain Database

### 6.1 Tabel `jurusan`

Field:

| Field | Type | Constraint |
| --- | --- | --- |
| id | SERIAL / BIGSERIAL | Primary Key |
| nama_jurusan | VARCHAR(100) | Unique, Not Null |
| fakultas | VARCHAR(100) | Not Null |
| jenjang | VARCHAR(20) | Not Null |
| created_at | TIMESTAMP | Managed by backend |
| updated_at | TIMESTAMP | Managed by backend |

Catatan: diagram menggunakan label `id_jurusan`. Implementasi backend boleh memakai `id` sebagai primary key internal GORM, tetapi API response harus jelas bahwa field tersebut adalah ID jurusan.

### 6.2 Tabel `mahasiswa`

Field:

| Field | Type | Constraint |
| --- | --- | --- |
| id | SERIAL / BIGSERIAL | Primary Key |
| nim | VARCHAR(20) | Unique, Not Null |
| nama | VARCHAR(100) | Not Null |
| umur | INTEGER | Not Null, lebih dari 0 |
| tanggal_lahir | DATE | Not Null |
| alamat | TEXT | Not Null |
| email | VARCHAR(100) | Unique, optional jika mengikuti PDF penuh |
| jurusan_id | INTEGER / BIGINT | Foreign Key ke `jurusan.id`, Not Null |
| created_at | TIMESTAMP | Managed by backend |
| updated_at | TIMESTAMP | Managed by backend |

### 6.3 Relasi

Relasi:

```text
Jurusan (1) ---- (N) Mahasiswa
```

Satu jurusan dapat memiliki banyak mahasiswa. Satu mahasiswa hanya memiliki satu jurusan.

## 7. API Contract

Base URL:

```text
/api
```

### 7.1 Endpoint Jurusan

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| GET | `/api/jurusan` | Ambil semua jurusan dengan search/sort/pagination jika diperlukan |
| GET | `/api/jurusan/:id` | Ambil detail jurusan |
| POST | `/api/jurusan` | Buat jurusan baru |
| PUT | `/api/jurusan/:id` | Update jurusan |
| DELETE | `/api/jurusan/:id` | Hapus jurusan |

Query parameters untuk list jurusan:

- `search`
- `sort`
- `order=asc|desc`
- `page`
- `limit`

### 7.2 Endpoint Mahasiswa

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| GET | `/api/mahasiswa` | Ambil semua mahasiswa dengan search/filter/sort/pagination |
| GET | `/api/mahasiswa/:id` | Ambil detail mahasiswa |
| POST | `/api/mahasiswa` | Buat mahasiswa baru |
| PUT | `/api/mahasiswa/:id` | Update mahasiswa |
| DELETE | `/api/mahasiswa/:id` | Hapus mahasiswa |

Query parameters untuk list mahasiswa:

- `search` untuk nama atau NIM.
- `jurusan_id` untuk filter jurusan.
- `sort` untuk sorting berdasarkan `nama`, `nim`, atau `created_at`.
- `order=asc|desc`.
- `page`.
- `limit`.

Contoh:

```text
GET /api/mahasiswa?search=ivan&jurusan_id=1&page=1&limit=10&sort=nama&order=asc
```

### 7.3 Endpoint Dashboard

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| GET | `/api/dashboard/summary` | Ambil total mahasiswa, total jurusan, dan statistik sederhana |

## 8. Format Response API

Success response:

```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": [],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 100,
    "total_pages": 10
  }
}
```

Error response:

```json
{
  "success": false,
  "message": "Validation failed",
  "errors": {
    "nim": "NIM already exists"
  }
}
```

Untuk endpoint detail atau create/update, `data` berisi object. Untuk endpoint list, `data` berisi array.

## 9. Validasi

### 9.1 Validasi Jurusan

- `nama_jurusan` wajib.
- `nama_jurusan` minimal 3 karakter.
- `nama_jurusan` harus unik.
- `fakultas` wajib.
- `jenjang` wajib.

### 9.2 Validasi Mahasiswa

- `nim` wajib.
- `nim` harus unik.
- `nama` wajib.
- `umur` wajib dan harus lebih dari 0.
- `tanggal_lahir` wajib dan harus format tanggal valid.
- `alamat` wajib.
- `jurusan_id` wajib dan harus merujuk ke jurusan yang ada.
- `email` harus format email valid jika field email digunakan.

Validasi wajib dilakukan di frontend dan backend. Backend tetap menjadi sumber validasi final.

## 10. Frontend Pages

Struktur halaman:

- Dashboard.
- Jurusan List.
- Jurusan Create Form.
- Jurusan Edit Form.
- Mahasiswa List.
- Mahasiswa Create Form.
- Mahasiswa Edit Form.
- Not Found.

Routing:

```text
/
├── dashboard
├── jurusan
│   ├── /
│   ├── create
│   └── edit/:id
└── mahasiswa
    ├── /
    ├── create
    └── edit/:id
```

## 11. Frontend Components

Shared components:

- Layout utama.
- Sidebar.
- Navbar.
- DataTable.
- SearchInput.
- Pagination.
- ConfirmDialog.
- LoadingSpinner.
- EmptyState.
- ErrorState.
- Toast notification.

Form components:

- InputField.
- SelectField.
- SubmitButton.
- Form error message.

UI harus clean, responsive, dan fokus pada kebutuhan aplikasi operasional, bukan landing page.

### 11.1 UI/UX Quality Standard

UI aplikasi harus terlihat lebih menarik, modern, dan profesional dibanding contoh wireframe dasar pada soal technical test.

Standar UI:

- Gunakan layout dashboard operasional yang rapi, bukan landing page.
- Gunakan sidebar navigation, top bar, tabel data, filter, form, dan action button yang konsisten.
- Gunakan spacing, typography, border, radius, icon, dan warna secara konsisten.
- Gunakan font modern yang rapi dan cocok untuk dashboard, seperti Plus Jakarta Sans, Rubik, Montserrat, Poppins, Inter, atau font sejenis.
- Prioritas font yang direkomendasikan: Plus Jakarta Sans sebagai pilihan utama, lalu Inter/Rubik sebagai fallback profesional.
- Hindari font browser default yang terasa mentah jika project sudah bisa memakai web font.
- Font harus terbaca jelas untuk tabel, form, label, angka statistik, tombol, dan pesan validasi.
- Gunakan font weight secara konsisten: regular untuk body, medium untuk label/table cell penting, semibold untuk heading dan action utama.
- Gunakan warna utama yang profesional, misalnya teal atau blue-green, dengan aksen sekunder secukupnya.
- Hindari tampilan terlalu polos, terlalu ramai, atau terlalu seperti template default.
- Hindari UI yang didominasi satu warna secara berlebihan.
- Gunakan icon untuk aksi umum seperti tambah, edit, hapus, search, save, reset, dan pagination.
- Table harus mudah discan: header jelas, row spacing nyaman, action button konsisten, dan state kosong/error/loading terlihat rapi.
- Form harus mudah dipahami: label jelas, error message dekat field terkait, input size konsisten, dan tombol aksi berada di posisi yang mudah ditemukan.
- Tampilan harus responsive untuk desktop dan mobile.
- Loading, empty state, error state, dan delete confirmation harus tampil sebagai bagian dari UX, bukan sekadar alert seadanya.
- Frontend harus tetap menjadi consumer API dan tidak boleh menyimpan query database atau logic database.

Kualitas visual dianggap memenuhi standar jika aplikasi tampak layak dipresentasikan sebagai technical test untuk perusahaan besar.

## 12. Backend Structure

Struktur folder backend:

```text
backend/
├── cmd/
│   └── main.go
├── config/
├── controllers/
├── models/
├── routes/
├── services/
├── repositories/
├── middleware/
├── utils/
├── docs/
├── .env.example
└── go.mod
```

Standar backend:

- Gunakan service dan repository pattern secara ringan.
- Controller hanya menangani HTTP request/response.
- Service menangani business logic dan validasi alur.
- Repository menangani query database via GORM.
- Response JSON konsisten.
- Swagger tersedia untuk dokumentasi API.
- Nama file, function, struct, variable, dan package harus deskriptif.
- Hindari function yang terlalu panjang; pecah logic jika mulai sulit dibaca.
- Error handling harus eksplisit dan tidak menelan error diam-diam.
- Hindari duplikasi logic validasi, pagination, dan response format.
- Komentar hanya digunakan untuk menjelaskan logic yang tidak langsung jelas, bukan untuk mengulang nama function.

## 13. Frontend Structure

Struktur folder frontend:

```text
frontend/
├── src/
│   ├── api/
│   ├── components/
│   ├── pages/
│   ├── hooks/
│   ├── schemas/
│   ├── store/
│   ├── layouts/
│   ├── routes/
│   ├── utils/
│   └── main.jsx
```

Standar frontend:

- Gunakan functional components.
- Gunakan custom hooks jika membantu.
- API call dipusatkan di folder `api`.
- Validasi form memakai Zod.
- Form memakai React Hook Form.
- Data fetching direkomendasikan memakai TanStack Query.
- Komponen UI reusable harus dipisahkan dari halaman.
- Halaman bertugas menyusun workflow, bukan menampung seluruh detail UI dalam satu file besar.
- File API client, schema validation, formatter, dan layout harus punya responsibility yang jelas.
- State loading, error, empty, dan success harus ditangani secara konsisten.
- Hindari inline logic yang membuat JSX sulit dibaca.
- Hindari magic string berulang; gunakan helper atau konstanta jika nilai dipakai di banyak tempat.

## 13.1 Code Quality Standard

Kode harus rapi, profesional, dan mudah dipahami oleh senior developer lain.

Standar umum:

- Ikuti struktur project yang tertulis di PRD ini.
- Setiap file harus memiliki satu responsibility utama.
- Gunakan naming yang jelas dan konsisten sesuai domain: `Mahasiswa`, `Jurusan`, `Dashboard`, `Repository`, `Service`, `Controller`.
- Jangan membuat abstraction yang tidak diperlukan, tetapi pecah file/function ketika kompleksitas mulai mengganggu readability.
- Business logic backend tidak boleh bocor ke frontend.
- Query database hanya boleh berada di repository backend.
- Validasi penting wajib ada di backend meskipun frontend juga melakukan validasi.
- Response API harus selalu mengikuti format success/error yang konsisten.
- Kode harus lolos formatter, linter, build, dan test yang tersedia.
- Tambahkan test untuk behavior penting, terutama validasi dan business rule.
- Jangan meninggalkan dead code, console log debugging, file build sementara, atau asset template default yang tidak dipakai.
- Dokumentasi singkat seperti `README.md` dan `.env.example` harus cukup untuk menjalankan project dari kondisi fresh.

Kualitas kode dianggap memenuhi standar jika developer lain dapat membaca struktur folder, memahami alur data, dan melanjutkan pengembangan tanpa perlu membongkar ulang arsitektur.

## 14. Environment Variables

Backend:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=mahasiswa_db
PORT=8080
```

Frontend:

```env
VITE_API_BASE_URL=http://localhost:8080/api
```

## 15. Docker Requirement

Project harus bisa dijalankan dengan Docker Compose.

Service yang diperlukan:

- `postgres`
- `backend`
- `frontend`

Database harus memiliki volume agar data tidak hilang saat container restart.

Backend harus menunggu database siap sebelum melakukan koneksi.

## 16. Swagger Requirement

Backend wajib menyediakan Swagger/OpenAPI documentation.

Swagger minimal mendokumentasikan:

- Endpoint jurusan.
- Endpoint mahasiswa.
- Endpoint dashboard.
- Request body create/update.
- Response success.
- Response error.
- Query parameters search, filter, sort, order, page, dan limit.

## 17. Development Phases

### Phase 1 - Project Setup

- Init frontend dengan Vite React.
- Init backend Golang.
- Setup PostgreSQL.
- Setup environment variables.
- Setup Docker Compose.

### Phase 2 - Database and Backend Foundation

- Buat model jurusan.
- Buat model mahasiswa.
- Setup GORM connection.
- Setup migration.
- Setup shared response format.

### Phase 3 - Backend API

- CRUD jurusan.
- CRUD mahasiswa.
- Search, filter, sorting, pagination.
- Dashboard summary.
- Swagger documentation.

### Phase 4 - Frontend UI

- Layout utama.
- Dashboard.
- Halaman list jurusan.
- Form jurusan.
- Halaman list mahasiswa.
- Form mahasiswa.

### Phase 5 - Integration

- Connect frontend ke API.
- Implement loading state.
- Implement error state.
- Implement delete confirmation.
- Implement toast notification.

### Phase 6 - Testing and Polish

- Manual testing seluruh CRUD.
- Test search/filter/sorting/pagination.
- Test validasi frontend dan backend.
- Test Docker Compose dari kondisi fresh.

## 18. Testing Checklist

Project dianggap siap demo jika checklist berikut lulus:

- Create jurusan berhasil.
- Update jurusan berhasil.
- Delete jurusan berhasil.
- List jurusan tampil.
- Search jurusan bekerja.
- Create mahasiswa berhasil.
- Update mahasiswa berhasil.
- Delete mahasiswa berhasil.
- List mahasiswa tampil.
- Detail mahasiswa menampilkan data jurusan terkait.
- Search mahasiswa berdasarkan nama bekerja.
- Search mahasiswa berdasarkan NIM bekerja.
- Filter mahasiswa berdasarkan jurusan bekerja.
- Sorting mahasiswa bekerja.
- Pagination mahasiswa bekerja.
- Validasi required field bekerja di frontend.
- Validasi required field bekerja di backend.
- Error duplicate NIM ditangani dengan pesan jelas.
- Error duplicate nama jurusan ditangani dengan pesan jelas.
- Frontend tidak memiliki query database langsung.
- Swagger dapat dibuka.
- Docker Compose dapat menjalankan seluruh service.

## 19. Success Criteria

Project selesai jika:

- Semua CRUD jurusan berjalan.
- Semua CRUD mahasiswa berjalan.
- Data tersimpan di PostgreSQL.
- Frontend hanya mengakses REST API.
- Backend menjadi satu-satunya layer yang mengakses database.
- Search, filter, sorting, dan pagination berfungsi.
- Validasi berjalan di frontend dan backend.
- Swagger tersedia.
- Seluruh layanan dapat dijalankan dengan Docker.
- Aplikasi siap dipresentasikan dengan alur demo yang jelas.

## 20. Demo Flow

Alur demo yang disarankan:

1. Jalankan aplikasi dengan Docker Compose.
2. Buka Swagger dan tunjukkan endpoint API.
3. Buka frontend dashboard.
4. Tambah jurusan.
5. Tambah mahasiswa dan pilih jurusan.
6. Tampilkan relasi mahasiswa ke jurusan.
7. Coba search mahasiswa.
8. Coba filter berdasarkan jurusan.
9. Coba sorting dan pagination.
10. Edit data mahasiswa.
11. Hapus data dengan confirm dialog.
12. Tunjukkan data berubah di dashboard.

## 21. Git Commit Suggestion

Contoh commit:

```text
chore: initialize project structure
feat: add backend database connection
feat: add jurusan CRUD API
feat: add mahasiswa CRUD API
feat: add search filter sorting pagination
feat: add frontend layout and dashboard
feat: integrate frontend with backend API
chore: add docker compose setup
docs: add swagger api documentation
```

## 22. AI Agent Extension

AI Agent adalah fitur tambahan untuk mempercepat pengelolaan data mahasiswa dan jurusan melalui prompt natural language, tanpa mengubah workflow inti aplikasi.

Fitur AI Agent harus tetap mengikuti prinsip utama PRD:

- Frontend hanya menjadi consumer API.
- AI Agent tidak boleh mengakses database langsung.
- Semua aksi CRUD tetap dieksekusi melalui backend service dan repository yang sudah ada.
- Backend tetap menjadi satu-satunya layer yang mengakses PostgreSQL.
- Validasi backend tetap wajib dan menjadi validasi final.
- AI Agent hanya boleh menjalankan tool/action yang di-whitelist oleh backend.
- AI Agent tidak boleh menjalankan raw SQL, shell command, atau akses file/env secara bebas.

### 22.1 Model dan Environment

AI Agent menggunakan DeepSeek melalui backend.

Environment backend:

```env
DEEPSEEK_API_KEY=
DEEPSEEK_BASE_URL=https://api.deepseek.com
DEEPSEEK_MODEL=deepseek-v4-pro
```

API key DeepSeek tidak boleh disimpan atau dikirim ke frontend.

### 22.2 Halaman Frontend

Tambahkan halaman baru:

- AI Agent.

Sidebar order:

1. Dashboard.
2. AI Agent.
3. Jurusan.
4. Mahasiswa.

Halaman AI Agent berisi:

- Chat prompt.
- Mode selector: `Preview Mode` dan `Full Access Mode`.
- Upload area untuk file PDF, CSV, dan Excel.
- Panel action plan.
- Panel execution result.
- Riwayat percakapan session berjalan.

### 22.3 Agent Modes

Preview Mode:

- Mode default.
- AI hanya membuat action plan dan preview data.
- AI tidak boleh melakukan create/update/delete sebelum user menekan tombol approve.
- Cocok untuk bulk create dari PDF/CSV/Excel.

Full Access Mode:

- AI boleh langsung menjalankan action yang diminta user.
- Tetap hanya boleh memakai backend tool yang di-whitelist.
- Tetap melalui service backend dan validasi backend.
- Tetap tidak boleh query database langsung.
- Untuk operasi berisiko seperti delete/update massal, backend harus tetap mengembalikan ringkasan aksi yang jelas.

### 22.4 Whitelisted Agent Tools

Tool awal yang diperbolehkan:

- `list_jurusan`
- `search_jurusan`
- `create_jurusan`
- `list_mahasiswa`
- `search_mahasiswa`
- `create_mahasiswa`
- `bulk_create_mahasiswa`
- `update_mahasiswa`
- `delete_mahasiswa`
- `dashboard_summary`
- `analyze_uploaded_file`

Tool di atas harus memanggil service backend yang sesuai, bukan repository langsung dari controller AI.

### 22.5 API Contract AI Agent

Endpoint:

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| POST | `/api/ai/agent` | Kirim prompt dan optional file, lalu hasilkan response/action plan atau eksekusi langsung sesuai mode |
| POST | `/api/ai/agent/execute` | Eksekusi action plan yang sudah disetujui user pada Preview Mode |

Format request awal:

```json
{
  "mode": "preview",
  "prompt": "Buatkan 20 mahasiswa jurusan Teknik Informatika",
  "conversation_id": "optional-session-id"
}
```

Mode valid:

- `preview`
- `full_access`

Response Preview Mode:

```json
{
  "success": true,
  "message": "Action plan generated",
  "data": {
    "reply": "Saya menyiapkan rencana pembuatan data.",
    "requires_approval": true,
    "action_plan": {
      "actions": []
    },
    "warnings": []
  }
}
```

Response Full Access Mode:

```json
{
  "success": true,
  "message": "Agent action executed",
  "data": {
    "reply": "Data berhasil dibuat.",
    "requires_approval": false,
    "execution_result": {
      "created": 20,
      "updated": 0,
      "failed": 0
    },
    "warnings": []
  }
}
```

### 22.6 File Upload Scope

File upload AI Agent mendukung:

- CSV.
- Excel `.xlsx`.
- PDF text-based jika parser tersedia.

Jika PDF tidak dapat diparse secara reliable, backend harus mengembalikan error yang jelas dan tidak membuat data.

### 22.7 Safety and Validation

AI Agent wajib:

- Memvalidasi semua payload sebelum eksekusi.
- Menolak data yang tidak memenuhi schema mahasiswa/jurusan.
- Menangani duplicate NIM dan duplicate nama jurusan dengan pesan jelas.
- Menampilkan warning jika data dari file ambigu.
- Menjaga action plan agar dapat dibaca user sebelum approve.
- Tidak mengubah requirement inti aplikasi.

## 23. Non-Goals

Hal yang tidak wajib untuk technical test ini:

- Authentication dan authorization.
- Role admin/user.
- File upload.
- Export Excel/PDF.
- Unit test lengkap seluruh layer.
- CI/CD pipeline.

Fitur di atas boleh ditambahkan hanya jika fitur inti sudah selesai dan stabil.
