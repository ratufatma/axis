# Axis

Axis adalah kerangka backend berbasis Go untuk pengguna **pemula maupun profesional** yang ingin merasakan alur kerja ala Django, tetapi fokus pada **RESTful API** (tanpa templating server-side).

## Tujuan
- Pengalaman developer yang nyaman, opiniated, dan cepat dipakai.
- Struktur yang rapi (handler/service/repository) seperti pola framework matang.
- Fokus pada API-first: validasi input, respons JSON konsisten, dan middleware dasar.

## Fitur awal (v0)
- HTTP server dengan graceful shutdown.
- Routing API versi (`/api/v1`).
- Endpoint kesehatan: `/healthz`.
- Endpoint contoh: `GET /api/v1/hello?name=...`.
- Response JSON terstandar (`success`, `message`, `data`, `error`).

## Menjalankan lokal
```bash
go run ./cmd/api
```

Default server berjalan pada `:8080`.

## Endpoint contoh
### Health check
```bash
curl -s http://localhost:8080/healthz
```

### Hello API
```bash
curl -s "http://localhost:8080/api/v1/hello?name=Ratu"
```

## Arah berikutnya
- Tambah package internal (`internal/http`, `internal/service`, `internal/repository`).
- Tambah validasi request yang lebih ketat.
- Tambah autentikasi (JWT/session token) sesuai kebutuhan produk.
- Tambah migration + persistence (PostgreSQL).
- Tambah testing dan CI pipeline.