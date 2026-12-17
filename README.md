# TAMENG — Sistem Keamanan Siber (Go + Vue/Tabler)

Platform orkestrasi keamanan siber dan audit kerentanan otomatis berbasis **Golang (Gin + GORM)** dan **Vue 3 / Tabler UI**.

## Arsitektur Utama

- `backend-go`: Control Plane API, Native Docker Scanner Worker (20 engine keamanan), Cloudflare Dual-Agent Semantic Security Auditor, NeuroLink Continuous Learning, dan PDF Report Generator (berjalan di port `8001`).
- `frontend-tabler`: Antarmuka SOC & Portal Developer berbasis Vue 3 + Vite + Tabler (berjalan di port `5174`).
- `docker-compose.yml`: Infrastruktur database **MySQL 8.4** (port host `3307`) dan **Redis 7** (port host `6380`).

## 20 Security Engine Terintegrasi di Go

Seluruh 20 engine dikelola secara native oleh `backend-go/internal/scanner` dan dikonfigurasi melalui `backend-go/.env` (lihat `backend-go/.env.example`):

- **SAST & Code Analysis**: `semgrep` (+ custom CVE-2026 rules di `backend-go/rules/semgrep`), `codeql`, `sonarqube`
- **Secret Detection**: `gitleaks`, `trufflehog`
- **SCA, Dependency & SBOM**: `trivy`, `osv`, `dependency_check`, `syft`
- **Container & IaC**: `grype`, `hadolint`, `checkov`, `kubescape`
- **Web DAST, API Fuzzing, Mobile & TLS**: `zap`, `nuclei` (+ custom CVE-2026 templates di `backend-go/rules/nuclei`), `nikto`, `wapiti`, `wuppiefuzz`, `mobsf`, `testssl`
- **AI Semantic Verification**: Cloudflare Dual-Agent (Phase 1 Recon → Phase 2 Hunter → Phase 3 Verifier + Cross-Engine Verifier)

## Menjalankan Layanan

1. Jalankan MySQL & Redis:
   ```bash
   docker compose up -d
   ```
2. Salin dan sesuaikan konfigurasi Go Backend:
   ```bash
   cp backend-go/.env.example backend-go/.env
   ```
3. Build dan jalankan Go Backend:
   ```bash
   cd backend-go
   go test ./...
   go build -o bin/server cmd/server/main.go
   go build -o bin/migrate cmd/migrate/main.go
   ./bin/migrate --status
   sudo systemctl restart tameng-go.service
   ```
   > `tameng-go` otomatis menjalankan migrasi skema & seeding default idempoten saat startup, atau dapat dijalankan manual via `cd backend-go && go run ./cmd/migrate`.
4. Build dan jalankan Frontend Tabler:
   ```bash
   cd frontend-tabler
   npm install
   npm run build
   sudo systemctl restart tameng-tabler.service
   ```

## Healthcheck

```bash
curl http://127.0.0.1:8001/api/health
```
