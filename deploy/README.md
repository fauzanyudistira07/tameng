# TAMENG Deployment Guide (Pure Go Backend)

## Prasyarat

- Docker Engine (untuk MySQL, Redis, dan 20 container scanner engine)
- Go 1.24+
- Node.js 20+ (untuk `frontend-tabler`)

## Instalasi & Menjalankan Layanan

1. Jalankan database MySQL 8.4 (`:3307`) & Redis 7 (`:6380`):
   ```bash
   docker compose up -d
   ```

2. Konfigurasi environment Go Backend:
   ```bash
   cp backend-go/.env.example backend-go/.env
   ```
   Sesuaikan kredensial `DB_*`, `REDIS_*`, `MAIL_*`, `GEMINI_API_KEY`, serta tag image 20 engine (`SECSYS_*_IMAGE`).

3. Build binary Go & restart systemd service:
   ```bash
   cd backend-go
   go vet ./...
   go test ./...
   go build -o bin/server cmd/server/main.go
   sudo systemctl restart tameng-go.service
   ```

4. Build & restart Frontend Tabler:
   ```bash
   cd frontend-tabler
   npm run build
   sudo systemctl restart tameng-tabler.service
   ```

## Verifikasi Healthcheck

```bash
curl http://127.0.0.1:8001/api/health
systemctl status tameng-go.service tameng-tabler.service
```

## Backup Database

```bash
docker exec secsys-mysql mysqldump -u secsys -p secsys > secsys_backup.sql
```
