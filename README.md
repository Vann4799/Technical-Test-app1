# Sistem Manajemen Data Mahasiswa

Full-stack technical test app untuk mengelola data jurusan dan mahasiswa.

## Stack

- Frontend: React, Vite, React Router, Axios, TanStack Query, React Hook Form, Zod, Tailwind CSS
- Backend: Go, Gin, GORM, PostgreSQL, Swagger
- Deployment: Docker Compose

## Struktur

```text
backend/   REST API, business logic, GORM models, Swagger docs
frontend/  React dashboard, list, form, validation, API consumer
prd.md     Product Requirements Document sebagai source of truth
```

## Menjalankan dengan Docker

Pastikan Docker Desktop sudah aktif, lalu jalankan:

```bash
docker compose up --build
```

URL:

- Frontend: `http://localhost:5173`
- Backend API: `http://localhost:8080/api`
- Swagger: `http://localhost:8080/swagger/index.html`

## Menjalankan Manual

Backend membutuhkan PostgreSQL dengan konfigurasi seperti `backend/.env.example`.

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

## Verifikasi

```bash
cd backend
go test ./...
go build ./cmd
```

```bash
cd frontend
npm run lint
npm run build
```

