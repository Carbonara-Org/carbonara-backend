# Carbonara Backend

Fondasi backend Go berbasis **Modular Monolith + Clean Architecture** dengan Uber Fx, Fiber v3, PostgreSQL (`pgx/v5`), Redis (`go-redis/v9`), RabbitMQ (`amqp091-go`), OpenTelemetry, dan OpenAPI/Swagger.

## Quick Start

### 1. Setup Konfigurasi Lokal
```bash
make setup
# atau secara manual:
cp config/config.example.json config/config.json
```

### 2. Jalankan dengan Docker Compose
```bash
make up
make logs
```

### 3. Jalankan Secara Lokal (Go)
```bash
go mod tidy
go run main.go migrate   # jalankan migrasi SQL di migrations/
go run main.go serve     # jalankan HTTP server (port 8080)
```

## Endpoint Operasional Bawaan
- `GET /health/livez` — Liveness probe
- `GET /health/readyz` — Readiness probe (cek koneksi PostgreSQL & Redis)
- `GET /swagger` / `GET /api/swagger` — Swagger UI (aktif saat `environment` = `dev`/`development`)
- `GET /swagger/doc.json` — Embedded OpenAPI spec (diproses oleh `tools/swaggerpost`)
- `POST /storage/upload` & `GET /storage/*` — Upload & akses berkas (pluggable storage: local, S3, GCS, Azure Blob, Cloudinary)

## Perintah Umum (`Makefile` — Linux/macOS/WSL2)
- `make setup` — salin `config/config.example.json` ke `config/config.json`
- `make up` / `make down` / `make restart` — kelola stack Docker Compose (`app`, `db`, `redis`, `rabbitmq`)
- `make migrate` — jalankan migrasi SQL (`migrations/*.up.sql`)
- `make seed` — jalankan seeder SQL idempoten (`seeders/runall.sql`)
- `make swag` — regenerasi OpenAPI + jalankan `tools/swaggerpost`
- `make swag-check` — verifikasi dokumen OpenAPI sinkron dengan anotasi kode
- `make timezone` / `make verify-tz` — set & verifikasi timezone `Asia/Jakarta`

## Menjalankan di Windows (PowerShell — Tanpa Install `make`)

Jika bekerja langsung di PowerShell Windows tanpa WSL2 atau `make`, jalankan perintah berikut dari dalam folder `carbonara-backend/`:

### 1. Setup Konfigurasi Lokal
```powershell
Copy-Item config\config.example.json config\config.json
```

### 2. Jalankan dengan Docker Compose
```powershell
docker compose build
docker compose up -d
docker compose ps
docker compose logs -f app
```

Untuk menghentikan atau membersihkan container & volume:
```powershell
docker compose down      # stop & hapus container
docker compose down -v   # stop & hapus container beserta volume database/redis
```

### 3. Jalankan Secara Lokal (Go)
Pastikan PostgreSQL (dan Redis/RabbitMQ jika diaktifkan di `config/config.json`) sudah berjalan:
```powershell
go mod tidy
go run main.go migrate   # jalankan migrasi SQL di migrations/
go run main.go serve     # jalankan HTTP server (port 8080)
```

### 4. Migrasi & Seeding via Container Docker
```powershell
# Migrasi
docker compose exec app ./carbonara-backend migrate

# Seeding (idempoten via psql)
docker compose exec -w /app/seeders -T app sh -c 'PGPASSWORD=$APP_POSTGRES_PASSWORD psql -h $APP_POSTGRES_HOST -p $APP_POSTGRES_PORT -U $APP_POSTGRES_USER -d $APP_POSTGRES_DB -v ON_ERROR_STOP=1 -f runall.sql'
```

### 5. Regenerasi Dokumentasi OpenAPI / Swagger
```powershell
# Install swag sekali saja (jika belum terpasang)
go install github.com/swaggo/swag/cmd/swag@v1.16.6

# Generate docs + post-process response examples
swag init -g cmd/serve.go --parseDependency --parseInternal -o docs --outputTypes go,json,yaml
go run ./tools/swaggerpost
```

### 6. Set & Verifikasi Timezone (`Asia/Jakarta`) via Docker
```powershell
docker compose exec -T db psql -U postgres -d carbonara -c "ALTER DATABASE carbonara SET timezone TO 'Asia/Jakarta';"
docker compose exec -T db psql -U postgres -d carbonara -c "SHOW timezone;"
```
