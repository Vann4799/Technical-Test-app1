# Sistem Manajemen Data Mahasiswa

Aplikasi full-stack untuk mengelola data mahasiswa dan jurusan. Project ini dibuat sebagai technical test dengan fokus pada arsitektur REST API, validasi data, PostgreSQL, dokumentasi Swagger, Docker Compose, UI responsif, dan kode yang mudah dibaca oleh developer lain.

## Ringkasan

Sistem ini memakai React sebagai frontend, Go/Gin sebagai backend, dan PostgreSQL sebagai database. Frontend hanya bertugas sebagai consumer REST API. Semua akses database, validasi utama, relasi data, search, filter, sorting, pagination, dan business logic tetap berada di backend.

```text
React Frontend
  -> REST API via Axios
Go Backend with Gin
  -> GORM Repository
PostgreSQL
```

## Fitur Utama

- Dashboard ringkasan akademik.
- CRUD data jurusan.
- CRUD data mahasiswa.
- Relasi mahasiswa ke jurusan.
- Search data jurusan dan mahasiswa.
- Filter mahasiswa berdasarkan jurusan.
- Sorting dan pagination.
- Validasi input di frontend dan backend.
- Error handling untuk duplicate NIM dan duplicate nama jurusan.
- Export data ke Excel, PDF, CSV, dan JSON.
- Swagger/OpenAPI documentation.
- Docker Compose untuk menjalankan frontend, backend, dan database.
- UI responsif dengan tampilan dashboard operasional.

## AI Agent Extension

Project ini juga memiliki halaman AI Agent sebagai fitur tambahan. Agent dapat membantu membaca prompt user, membuat action plan, melakukan CRUD melalui backend whitelist, memproses upload CSV/XLSX/PDF, dan export data.

Safety rule AI Agent:

- API key AI hanya berada di backend.
- Frontend tidak pernah menerima API key.
- Agent tidak boleh menjalankan raw SQL.
- Agent tidak boleh query database langsung dari frontend.
- Semua aksi tetap melewati backend service, repository, dan validasi PRD.
- Preview Mode membuat action plan terlebih dahulu.
- Full Access Mode dapat mengeksekusi aksi, tetapi tetap dibatasi whitelist backend.

## Tech Stack

Frontend:

- React
- Vite
- React Router DOM
- Axios
- TanStack Query
- React Hook Form
- Zod
- Tailwind CSS
- Lucide React

Backend:

- Go
- Gin
- GORM
- PostgreSQL Driver
- Swagger
- godotenv

Database dan deployment:

- PostgreSQL 16 Alpine
- Docker
- Docker Compose

## Struktur Project

```text
.
|-- backend/
|   |-- cmd/                 # entrypoint backend
|   |-- config/              # config env dan database
|   |-- controllers/         # HTTP controller
|   |-- docs/                # generated Swagger docs
|   |-- middleware/          # CORS middleware
|   |-- models/              # GORM models
|   |-- repositories/        # query database via GORM
|   |-- routes/              # route registration
|   |-- services/            # business logic dan validation flow
|   `-- utils/               # response dan query helper
|-- frontend/
|   |-- public/              # static assets
|   `-- src/
|       |-- api/             # API client
|       |-- components/      # reusable UI components
|       |-- layouts/         # app shell dan navigation
|       |-- pages/           # route pages
|       |-- schemas/         # Zod validation schemas
|       `-- utils/           # formatter dan export helper
|-- docker-compose.yml
|-- prd.md
`-- README.md
```

## Environment Variables

Backend env tersedia di `backend/.env.example`:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=mahasiswa_db
PORT=8080
DEEPSEEK_API_KEY=
DEEPSEEK_BASE_URL=https://api.deepseek.com
DEEPSEEK_MODEL=deepseek-v4-flash
```

Frontend env tersedia di `frontend/.env.example`:

```env
VITE_API_BASE_URL=http://localhost:8080/api
```

Catatan: `.env` asli tidak perlu di-commit. Gunakan `.env.example` sebagai panduan setup.

## Menjalankan Dengan Docker Compose

Pastikan Docker Desktop sudah aktif.

```bash
docker compose up --build
```

Jika ingin menjalankan AI Agent dengan DeepSeek, set API key sebelum menjalankan compose.

PowerShell:

```powershell
$env:DEEPSEEK_API_KEY="isi_api_key_kamu"
docker compose up --build
```

Bash:

```bash
DEEPSEEK_API_KEY=isi_api_key_kamu docker compose up --build
```

URL aplikasi:

- Frontend: `http://localhost:5173`
- Backend API: `http://localhost:8080/api`
- Swagger: `http://localhost:8080/swagger/index.html`

## Menjalankan Manual

Backend membutuhkan PostgreSQL aktif dan env sesuai `backend/.env.example`.

```bash
cd backend
go mod tidy
go run ./cmd
```

Frontend:

```bash
cd frontend
npm install
npm run dev
```

## API Utama

Base URL:

```text
http://localhost:8080/api
```

Endpoint utama:

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| GET | `/dashboard/summary` | Ringkasan dashboard |
| GET | `/jurusan` | List jurusan dengan search/sort/pagination |
| POST | `/jurusan` | Tambah jurusan |
| GET | `/jurusan/:id` | Detail jurusan |
| PUT | `/jurusan/:id` | Update jurusan |
| DELETE | `/jurusan/:id` | Hapus jurusan |
| GET | `/mahasiswa` | List mahasiswa dengan search/filter/sort/pagination |
| POST | `/mahasiswa` | Tambah mahasiswa |
| GET | `/mahasiswa/:id` | Detail mahasiswa |
| PUT | `/mahasiswa/:id` | Update mahasiswa |
| DELETE | `/mahasiswa/:id` | Hapus mahasiswa |
| POST | `/ai/agent` | Generate action plan atau eksekusi AI Agent |
| POST | `/ai/agent/execute` | Eksekusi action plan Preview Mode |

Dokumentasi lengkap tersedia di Swagger.

## Validasi Data

Jurusan:

- `nama_jurusan` wajib, minimal 3 karakter, dan unik.
- `fakultas` wajib.
- `jenjang` wajib.

Mahasiswa:

- `nim` wajib dan unik.
- `nama` wajib.
- `umur` wajib dan lebih dari 0.
- `tanggal_lahir` wajib dan harus valid.
- `alamat` wajib.
- `jurusan_id` wajib dan harus merujuk jurusan yang ada.
- `email` opsional, tetapi harus valid jika diisi.

## Testing dan Verifikasi

Backend:

```bash
cd backend
go test ./...
go build ./cmd
```

Frontend:

```bash
cd frontend
npm run lint
npm run build
```

Docker:

```bash
docker compose ps
```

Checklist smoke test yang sudah diverifikasi:

- Docker service frontend, backend, dan postgres berjalan.
- PostgreSQL healthy.
- CRUD jurusan berjalan.
- CRUD mahasiswa berjalan.
- Search, filter, sorting, dan pagination berjalan.
- Duplicate NIM ditolak dengan error jelas.
- Duplicate nama jurusan ditolak dengan error jelas.
- Swagger dapat dibuka.
- AI Agent Preview Mode menghasilkan action plan.
- Upload PDF AI Agent dapat menghasilkan action plan `bulk_create_mahasiswa`.
- Frontend route utama dapat diakses.

## Demo Flow

1. Jalankan `docker compose up --build`.
2. Buka Swagger untuk menunjukkan endpoint API.
3. Buka dashboard frontend.
4. Tambah jurusan.
5. Tambah mahasiswa dan pilih jurusan.
6. Tampilkan relasi mahasiswa ke jurusan.
7. Coba search mahasiswa berdasarkan nama atau NIM.
8. Coba filter mahasiswa berdasarkan jurusan.
9. Coba sorting dan pagination.
10. Edit data mahasiswa.
11. Hapus data dengan confirm dialog.
12. Export data ke CSV, Excel, PDF, atau JSON.
13. Coba AI Agent dalam Preview Mode.

## Catatan Deployment

Deployment yang sudah tersedia di project ini adalah Docker Compose. Jika technical test meminta Minikube/Kubernetes, manifest Kubernetes dapat ditambahkan sebagai tahap deployment berikutnya tanpa mengubah alur aplikasi, karena service sudah terpisah menjadi frontend, backend, dan postgres.

## Source of Truth

File `prd.md` menjadi acuan requirement dan batasan arsitektur project. Jika konteks pengembangan hilang, baca `prd.md` terlebih dahulu sebelum melakukan perubahan.
