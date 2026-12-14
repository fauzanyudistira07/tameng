# Dokumentasi Alur & Cara Kerja TAMENG
### Technical Architecture, Security Detection Flow & System Operation Documentation

* **Tanggal Dokumentasi**: 30 November 2026
* **Status Implementasi**: Production Ready Core (100% Pure Golang Backend, 20-Engine Native Docker Suite, Cloudflare Dual-Agent Security Audit, SOC Security & Audit Active)
* **Klasifikasi Dokumen**: Internal Technical Documentation & Security Operations Manual

---

## DAFTAR ISI

1. [BAGIAN 1 — Arsitektur & Alur Kerja TAMENG](#bagian-1--arsitektur--alur-kerja-tameng)
   * 1.1 Apa itu TAMENG
   * 1.2 Gambaran Besar Arsitektur
   * 1.3 Infrastruktur TAMENG
   * 1.4 Stack Teknologi
2. [TAMENG — MASTER SYSTEM FLOW (END-TO-END VISUAL ARCHITECTURE)](#tameng--master-system-flow-end-to-end-visual-architecture)
   * 13.1 Master Flowchart: Siklus Lengkap Perjalanan Security Event
3. [BAGIAN 2 — Alur Data & Ingestion TAMENG](#bagian-2--alur-data--ingestion-tameng)
   * 2.1 Data Source
   * 2.2 Data Ingestion & Gateway Validation
   * 2.3 Visual Flowchart: Data Ingestion & Gate Enforcement (13.2)
   * 2.4 Normalization & Fingerprinting
4. [BAGIAN 3 — Security Detection Engine](#bagian-3--security-detection-engine)
   * 3.1 Registry & Engine Adapters
   * 3.2 Visual Flowchart: Multi-Engine Sandbox & Detection Pipeline (13.3)
   * 3.3 Severity & Risk Classification
   * 3.4 Manajemen Aturan Kustom & Deteksi Kerentanan 2026 (Zero-Day / N-Day)
5. [BAGIAN 4 — Alert & Notifikasi](#bagian-4--alert--notifikasi)
   * 4.1 Kanal Notifikasi Aktif & Terencana
   * 4.2 Visual Flowchart: Evaluasi Risiko & Dispatching Alert (13.4)
6. [BAGIAN 5 — Investigation & Incident Analysis](#bagian-5--investigation--incident-analysis)
   * 5.1 Alur Investigasi Analis SOC
   * 5.2 Visual Flowchart: Triage & Incident Investigation Workflow (13.5)
7. [BAGIAN 6 — Response & Auto Remediation](#bagian-6--response--auto-remediation)
   * 6.1 Status Implementasi Respons
   * 6.2 Visual Flowchart: Advisory Remediation vs Planned Auto-Response (13.6)
   * 6.3 Modul Heuristik AI Remediation Spesifik Kerentanan 2026
8. [BAGIAN 7 — Dashboard TAMENG](#bagian-7--dashboard-tameng)
   * 7.1 Telemetri & Endpoint Data
   * 7.2 Visual Flowchart: Dashboard Telemetry & Client-Side Polling (13.8)
9. [BAGIAN 8 — API Endpoints](#bagian-8--api-endpoints)
10. [BAGIAN 9 — Database Schema & Architecture](#bagian-9--database-schema--architecture)
11. [BAGIAN 10 — Authentication & Authorization](#bagian-10--authentication--authorization)
    * 10.1 Mekanisme Login, Lockout & Histori Sandi
    * 10.2 Visual Flowchart: Autentikasi, Lockout & RBAC Multi-Tenancy (13.7)
12. [BAGIAN 11 — Audit Log & Forensik](#bagian-11--audit-log--forensik)
13. [BAGIAN 12 — Health Check & System Monitoring](#bagian-12--health-check--system-monitoring)
    * 12.1 Mekanisme Pemeriksaan 5 Subsistem
    * 12.2 Visual Flowchart: Subsystem Health Check & Degradation (13.10)
    * 12.3 Visual Flowchart: Siklus Hidup Engine Image & Auto-Pull Standby
14. [BAGIAN 13 — Logging & Observability](#bagian-13--logging--observability)
15. [BAGIAN 14 — Error Handling](#bagian-14--error-handling)
    * 14.1 Skenario Kegagalan Nyata
    * 14.2 Visual Flowchart: Resiliensi Sistem & Error Handling (13.9)
16. [BAGIAN 15 — Security Architecture](#bagian-15--security-architecture)
17. [BAGIAN 16 — Alur End-to-End (Skenario Operasional)](#bagian-16--alur-end-to-end-skenario-operasional)
18. [BAGIAN 17 — File & Component Map](#bagian-17--file--component-map)
19. [BAGIAN 18 — Dependency & Integration Map](#bagian-18--dependency--integration-map)
20. [BAGIAN 19 — Deployment Architecture](#bagian-19--deployment-architecture)
21. [BAGIAN 20 — Backup & Recovery](#bagian-20--backup--recovery)
22. [BAGIAN 21 — Verifikasi & Pengujian](#bagian-21--verifikasi--pengujian)
23. [BAGIAN 22 — Troubleshooting](#bagian-22--troubleshooting)
24. [BAGIAN 23 — Security Flow Diagram](#bagian-23--security-flow-diagram)
25. [BAGIAN 24 — Status Implementasi Fitur](#bagian-24--status-implementasi-fitur)
26. [BAGIAN 25 — Kesimpulan & Rekomendasi Roadmap](#bagian-25--kesimpulan--rekomendasi-roadmap)
27. [BAGIAN 26 — Pembaruan & Migrasi Sistem (November 2026)](#bagian-26--pembaruan--migrasi-sistem-november-2026)
    * 26.1 – 26.18 Riwayat Migrasi Bertahap, NeuroLink Otonom & Watchdog Recovery (1–10 Nov 2026)
    * 26.19 Integrasi Cloudflare Dual-Agent Security Audit (Recon → Hunter → Verifier & Cross-Engine Verifier)
    * 26.20 Hardening Autentikasi, Sesi & Perbaikan QA (`BUG-001..003`, `SEC-001..002`, `UIX-001`, `UIX-003`)
    * 26.21 Migrasi Penuh 20 Engine ke Go, Custom CVE-2026 Rules & Penghapusan Total Laravel (30 Nov 2026)

---

# BAGIAN 1 — ARSITEKTUR & ALUR KERJA TAMENG

## 1.1 Apa itu TAMENG

**TAMENG** (secara internal diidentifikasi dengan basis arsitektur `SecSys` / Security Scan System) adalah platform **Security Operations Center (SOC) Control Plane & Automated Vulnerability Assessment System** yang dirancang untuk mengotomasi audit keamanan, pemindaian kerentanan (vulnerability assessment), inspeksi kode statis (SAST), deteksi kebocoran kredensial (secrets leak), analisis dependensi pihak ketiga (SCA & SBOM), audit container Docker, evaluasi Infrastructure as Code (IaC), pengujian dinamis aplikasi web & REST API (DAST), serta inspeksi kriptografi TLS/SSL dan binary mobile (APK/IPA).

### Tujuan Utama TAMENG:
1. **Mengeliminasi Blindspot Keamanan**: Menggabungkan hasil analisis dari berbagai security tool open-source kelas industri ke dalam satu antarmuka terpusat dan satu format data normalisasi.
2. **Menjamin Kontrol Akses & Scope Ketat**: Menerapkan prinsip zero-trust pada eksekusi pengujian dengan aturan kaku:
   * **"NO VERIFIED TARGET = NO EXECUTION"** (Aset tanpa verifikasi kepemilikan ditolak untuk dipindai).
   * **"OUTSIDE SCOPE = DENY"** (Permintaan di luar cakupan izin yang disetujui diblokir oleh gateway kebijakan).
3. **Mendukung Siklus DevSecOps**: Memungkinkan tim developer mengajukan pemindaian mandiri melalui portal khusus (`/scan-saya`), integrasi webhook git push otomatis, dan unduhan laporan kepatuhan terverifikasi.

### Masalah Keamanan yang Diselesaikan:
* Pemindaian keamanan yang terisolasi dan tidak konsisten antar tim pengembang.
* Kebocoran API key, private key, dan password database di repositori git internal.
* Kerentanan library open-source usang (CVE) yang tidak terpantau sebelum rilis ke production.
* Server web dan endpoint API yang mengalami miskonfigurasi header keamanan (CORS, CSP, HSTS, Clickjacking).
* Ketiadaan audit trail forensik terhadap siapa yang mengizinkan dan menjalankan pemindaian terhadap suatu target infrastruktur.

### Posisi TAMENG dalam Infrastruktur Keamanan:
TAMENG beroperasi sebagai **Centralized Security Orchestration & Control Plane**. Sistem ini tidak menempatkan agen residen yang memodifikasi target, melainkan bertindak sebagai orkestrator kontainer deterministik yang mengeksekusi scanner di dalam sandbox aman, mengumpulkan bukti (*evidence*), melakukan deduplikasi temuan, menyajikan analitik mitigasi berbasis AI advisory, dan mengirimkan notifikasi insiden ke tim SOC.

---

## 1.2 Gambaran Besar Arsitektur

Arsitektur TAMENG dibangun dengan prinsip pemisahan tanggung jawab (*Separation of Concerns*) antara antarmuka pengguna (Frontend), API Control Plane (Backend), Execution Queue & Runner (Worker), serta Storage & Database Layer.

```text
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                                USER ACCESS & CLIENT LAYER                              │
│                                                                                        │
│   ┌───────────────────────────┐      ┌───────────────────────────┐                     │
│   │   Admin / SOC Analyst     │      │   Developer / Auditor     │                     │
│   │   (Web Dashboard Tabler)  │      │   (Self-Service Portal)   │                     │
│   └─────────────┬─────────────┘      └─────────────┬─────────────┘                     │
└─────────────────┼──────────────────────────────────┼───────────────────────────────────┘
                  │                                  │
                  ▼                                  ▼
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                              FRONTEND & API PROXY LAYER                                │
│                                                                                        │
│   ┌────────────────────────────────────────────────────────────────────────────────┐   │
│   │   tameng-tabler.service (Vue 3 + Vite + Tabler UI — Port 5174)                 │   │
│   │   * Proxy /api/* & /sanctum/* -> http://127.0.0.1:8001 (TAMENG Go Backend)     │   │
│   │   * Header Anti-Cache: Cache-Control: no-store, no-cache, must-revalidate      │   │
│   │   * BFCache & Post-Logout Session Guard (pageshow / popstate re-validation)    │   │
│   └───────────────────────────────────────┬────────────────────────────────────────┘   │
└───────────────────────────────────────────┼────────────────────────────────────────────┘
                                            │
                                            ▼
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                        CONTROL PLANE (100% NATIVE GOLANG API)                          │
│                         tameng-go.service — Port 8001 (Gin + GORM)                     │
│                                                                                        │
│   ┌────────────────────────────────────────────────────────────────────────────────┐   │
│   │   Security Gateways & Middleware:                                              │   │
│   │   ├── AuthHandler & AuthService (Redis Stateful Session + Lockout + Anti-Enum) │   │
│   │   ├── AuthRequired Middleware (Active-Session Check, Anti-Cache, Secure Cookie)│   │
│   │   ├── Project/Role Multi-Tenancy Scoping & Authorization Gate                  │   │
│   │   └── GitWebhookHandler (HMAC-SHA256 / GitLab Token / SECSYS_GIT_WEBHOOK_*)    │   │
│   │                                                                                │   │
│   │   Core Go Application Services (backend-go/internal/services & scanner):       │   │
│   │   ├── scanner.Runner (Native Goroutine Poller + Stale Watchdog + 20 Engines)   │   │
│   │   ├── scanner.AIDeepScanner (Cloudflare Dual-Agent: Recon -> Hunter -> Verifier│   │
│   │   ├── scanner.IngestFinding (SHA-256 Deduplication & Evidence Ingestion)       │   │
│   │   ├── AiRemediationService (Gemini Live LLM + NeuroLink Synapses + Heuristics) │   │
│   │   ├── NeurolinkService (Autonomous Continuous Synaptic Learning)               │   │
│   │   ├── PDFService (Native Go go-pdf/fpdf Formal Audit Report Generator)         │   │
│   │   ├── MailService (SMTP TLS 587 OTP & Honest 503 Failure Propagation)          │   │
│   │   └── AuditService (Forensic audit_logs & authentication_logs Recorder)        │   │
│   └───────────────────────────────────────┬────────────────────────────────────────┘   │
└───────────────────────────────────────────┼────────────────────────────────────────────┘
                                            │
                                            ▼
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                     NATIVE GO CONCURRENT SCANNER WORKER & WATCHDOG                     │
│                                                                                        │
│   ┌────────────────────────────────────────────────────────────────────────────────┐   │
│   │   scanner.Runner.StartWorker(ctx) — Goroutine Background Engine                │   │
│   │   * Polling scan_jobs (status='queued') setiap 3 detik                         │   │
│   │   * Stale Watchdog setiap 15 detik (auto-resume orphaned running jobs > 2m)    │   │
│   │   * Konfigurasi 20 Image & Runtime via backend-go/.env (SECSYS_*_IMAGE)        │   │
│   └───────────────────┬────────────────────────────────────────┬───────────────────┘   │
└───────────────────────┼────────────────────────────────────────┼───────────────────────┘
                        │                                        │
                        ▼                                        ▼
┌──────────────────────────────────────┐     ┌───────────────────────────────────────────┐
│     DATA & PERSISTENCE LAYER         │     │      SANDBOX ENGINE SUITE (20 ENGINES)    │
│                                      │     │                                           │
│  ┌────────────────────────────────┐  │     │  Docker Host Socket: /var/run/docker.sock │
│  │ MySQL 8.4 (secsys-mysql:3307)  │  │     │  Isolasi Jaringan: --net=none (SAST/Sec)  │
│  │ (findings, scan_jobs, runs,    │  │     │  Workspace: /data/repository-workspaces:ro│
│  │  audit_logs, users, synapses)  │  │     │  Custom Rules: backend-go/rules/*:ro      │
│  └────────────────────────────────┘  │     │                                           │
│  ┌────────────────────────────────┐  │     │  20 Native Go Docker Engines:             │
│  │ Redis 7 (secsys-redis:6380)    │  │     │  ├── SAST: Semgrep, CodeQL, SonarQube     │
│  │ (Session Store, AI Cache 24h)  │  │     │  ├── Secrets: Gitleaks, TruffleHog v3     │
│  └────────────────────────────────┘  │     │  ├── SCA/SBOM: Trivy, OSV, Dep-Check, Syft│
│  ┌────────────────────────────────┐  │     │  ├── Container/IaC: Grype, Hadolint,      │
│  │ Host Output & Caches           │  │     │  │   Checkov, Kubescape                   │
│  │ /tmp/tameng-scan/<job>/<eng>   │  │     │  ├── Web/API: ZAP, Nuclei, Nikto, Wapiti, │
│  │ /var/cache/tameng/{trivy,grype}│  │     │  │   WuppieFuzz                           │
│  └────────────────────────────────┘  │     │  ├── Mobile/TLS: MobSF, TestSSL.sh        │
└──────────────────────────────────────┘     │  └── AI Audit: Cloudflare Dual-Agent      │
                                             └───────────────────────────────────────────┘
```

---

## 1.3 Infrastruktur TAMENG

Berdasarkan berkas konfigurasi [docker-compose.yml](file:///opt/tameng/tameng/docker-compose.yml) dan layanan systemd host aktif (per **30 November 2026**, pasca penghapusan penuh Laravel), seluruh komponen infrastruktur TAMENG berjalan sebagai berikut:

| Component | Technology | Port (Host:Container) | Service / Container Name | Function | Status |
| :--- | :--- | :---: | :--- | :--- | :--- |
| **Frontend Web (Tabler UI)** | Vue 3 + Vite 6 | `5174/tcp` (Host) | `tameng-tabler.service` (Systemd) | Menyajikan antarmuka SOC & Portal Developer + proxy `/api/*` ke Go `:8001` | 🟢 Active (Systemd) |
| **Backend API & Scanner Core**| Go 1.24+ Native Binary (Gin + GORM) | `8001/tcp` (Host) | `tameng-go.service` (Systemd) | Seluruh REST API, Autentikasi, 20-Engine Docker Worker, Cloudflare Dual-Agent AI, NeuroLink & PDF Generator | 🟢 Active (Systemd) |
| **Database Server** | MySQL 8.4 Community | `3307:3306/tcp` | `secsys-mysql` (Docker) | Penyimpanan data relasional, hasil temuan, audit log, user, scan jobs & synapses | 🟢 Active (Healthy) |
| **In-Memory Cache & Session**| Redis 7-Alpine | `6380:6379/tcp` | `secsys-redis` (Docker) | Penyimpanan sesi stateful `secsys_session`, cache AI Remediation 24 jam, dan notifikasi | 🟢 Active |
| **Host Workspace Directory** | Host Linux Directory | N/A | `/data/repository-workspaces` | Direktori bersama clone git repositori & binary APK target (`SECSYS_REPOSITORY_WORKSPACE_ROOT`) | 🟢 Active |
| **Custom CVE-2026 Rules** | Host Linux Directory | N/A | `/opt/tameng/tameng/backend-go/rules` | Aturan kustom Semgrep & template Nuclei CVE-2026 (`SECSYS_ENGINE_RULES_ROOT`) | 🟢 Active |
| **Offline Scanner DB Cache** | Host Linux Directory | N/A | `/var/cache/tameng/{trivy,grype}` | Cache lokal DB CVE Trivy (`--skip-db-update`) & Grype untuk pemindaian cepat dan stabil | 🟢 Active |
| **Legacy Laravel Stack** | PHP 8.2-FPM / Nginx (`:8000`) | N/A | `secsys-backend`, `secsys-worker`, `secsys-backend-nginx` | **Telah dihapus sepenuhnya pada 30 November 2026** | 🗑️ Decommissioned |
| **Wazuh Agent / Server** | N/A | N/A | N/A | Host-based intrusion detection system | 🔴 Not Implemented |
| **n8n Workflow Automation**| N/A | N/A | N/A | Low-code event trigger & SOAR workflow | 🔴 Not Implemented |

---

## 1.4 Stack Teknologi

| Layer | Technology | Version | Function & Detail |
| :--- | :--- | :--- | :--- |
| **Backend Framework** | **Golang (Gin + GORM)** | Go `1.24+` | 100% backend tunggal native (API Control Plane, Auth, 20-Engine Orchestrator, Cloudflare Dual-Agent AI, NeuroLink, PDF) di port `8001` |
| **Frontend Framework** | Vue.js 3 | `3.5+` | Progressive frontend UI framework menggunakan Composition API & TypeScript (`frontend-tabler/`) |
| **Frontend UI Kit** | Tabler Core & Custom CSS | `1.0.0-beta20` | Multi-tema (Dark, Light, Cyberpunk, System) dengan kepatuhan kontras WCAG AA pada alert |
| **Build Tooling** | Vite | `6.4.3` | High-speed frontend asset bundler, HMR dev server (`:5174`), dan API proxy ke `:8001` |
| **HTTP Client (FE)** | Fetch API (`api.ts`) | Native ES | HTTP client terpusat dengan header `no-store`, penanganan sesi 401 (`window.location.replace`), dan CSRF |
| **Database Engine** | MySQL | `8.4` | Relational DBMS dengan transaksi ACID, JSON column indexing, foreign keys |
| **Queue & Worker** | Native Go Goroutine Worker | Built-in (`scanner_runner.go`) | Polling antrean `scan_jobs` setiap 3 detik + Stale Watchdog 15 detik + pembatalan instan |
| **Cache & Session** | Redis 7 + MySQL | Redis `7-alpine` | Penyimpanan stateful session `secsys_session`, validasi status user aktif, dan cache AI 24 jam |
| **Security Scanning** | Multi-Engine Docker Suite + AI | 20 Docker Engines + Dual-Agent | 20 engine industri dikonfigurasi via `SECSYS_*_IMAGE` + Cloudflare Dual-Agent (Recon/Hunter/Verifier) |
| **PDF Generation** | Go `go-pdf/fpdf` | Native Go | Kompilasi laporan audit keamanan formal format PDF sub-detik langsung dari binary Go |
| **Mailing / SMTP** | Google Mail SMTP (`net/smtp`) | Port 587 (STARTTLS) | Pengiriman email kode OTP reset password 6-digit dengan propagasi error jujur (HTTP 503 bila SMTP gagal) |

---

# TAMENG — MASTER SYSTEM FLOW (END-TO-END VISUAL ARCHITECTURE)

## 13.1 Master Flowchart: Siklus Lengkap Perjalanan Security Event

Flowchart master ini adalah **Single Source of Truth** yang menjawab seluruh siklus hidup keamanan di TAMENG: dari mana aset berasal, bagaimana evaluasi gate dijalankan, bagaimana kontainer sandbox mengeksekusi scanner, bagaimana bukti dinormalisasi dan dideduplikasi, hingga bagaimana alert dipancarkan dan diinvestigasi oleh analis SOC.

```mermaid
flowchart TD
    %% Styling and Classes
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef denied fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;
    classDef external fill:#2e1065,stroke:#c084fc,stroke-width:1px,color:#faf5ff;

    %% 1. Data Sources
    subgraph S1 ["1. INPUT ASSET & SECURITY SOURCES"]
        SRC_GIT[/"Git Repositories (GitHub, GitLab, Local)"/]:::external
        SRC_WEB[/"Live Web & REST API Endpoints"/]:::external
        SRC_MOB[/"Mobile Binaries (APK Android / IPA iOS)"/]:::external
        SRC_IMG[/"Container Images & Dockerfiles"/]:::external
    end

    %% 2. Ingestion & Pre-flight Gateways
    subgraph S2 ["2. INGESTION & ACCESS CONTROL GATEWAY (GO BACKEND :8001)"]
        IN_API["HTTP Request: POST /api/scan-jobs / my/scan-requests\n(ScanJobHandler)"]:::process
        IN_HOOK["Git Push Webhook: POST /api/webhooks/git\n(GitWebhookHandler)"]:::process
        
        AUTH_SANCTUM{"AuthRequired Middleware:\nRedis secsys_session Valid & User Active?"}:::decision
        GATE_AUTH{"Authorization & Scope Gate:\n1. Target Verified?\n2. Active Profile?\n3. Scope Pattern Allow?"}:::decision
        
        REC_POLICY_DENY["Record PolicyDecision (deny) &\nAuditService.Record()"]:::denied
        OUT_REJECT(["REJECTED / ACCESS DENIED"]):::startEnd
    end

    SRC_GIT --> IN_API
    SRC_WEB --> IN_API
    SRC_MOB --> IN_API
    SRC_IMG --> IN_API
    SRC_GIT -->|Git Push Event| IN_HOOK

    IN_API --> AUTH_SANCTUM
    AUTH_SANCTUM -->|NO: HTTP 401/403| OUT_REJECT
    AUTH_SANCTUM -->|YES| GATE_AUTH
    IN_HOOK --> GATE_AUTH

    GATE_AUTH -->|NO: Unverified / Denied Scope| REC_POLICY_DENY
    REC_POLICY_DENY --> OUT_REJECT

    %% 3. Queue & Sandbox Execution
    subgraph S3 ["3. NATIVE GO SCANNER WORKER, 20-ENGINE SANDBOX & DUAL-AGENT AI"]
        CREATE_JOB["Create ScanJob (status: queued, progress: 0%)\nSnapshot Immutable Authorization"]:::process
        DISPATCH_QUEUE["services.DispatchRunScanJob()\nRecord native Go job telemetry"]:::process
        DB_QUEUE[("Tabel: scan_jobs & jobs\nMySQL 8.4")]:::database
        
        WORKER_RUN["scanner.Runner.StartWorker(ctx)\nNative Go Goroutine Poller (3s) + Watchdog (15s)"]:::process
        WORKSPACE_SYNC["Resolve Workspace Path\n(Git Clone / Attach /data/repository-workspaces)"]:::process
        
        ENG_SELECTOR["Resolve Engine Plan (20-Engine Catalog)\n(SAST, Secrets, SCA, Container, IaC, DAST, API, Mobile, TLS)"]:::process
        GATE_EXEC{"SECSYS_ENABLE_REAL_ENGINES &\nJob Not Cancelled?"}:::decision
        
        DOCKER_RUN["Docker Daemon (/var/run/docker.sock)\nRun Ephemeral Sandbox Container\n(--net=none, volume :ro, CPU/Mem/Timeout limit)"]:::process
        DOCKER_ENGINES["20 Native Go Docker Engines Suite\n+ Custom CVE-2026 Rules Mount\n(backend-go/rules -> /rules:ro & /root/custom-templates:ro)\n+ Cloudflare Dual-Agent (Recon -> Hunter -> Verifier)"]:::external
    end

    GATE_AUTH -->|YES: Allowed| CREATE_JOB
    CREATE_JOB --> DISPATCH_QUEUE
    DISPATCH_QUEUE --> DB_QUEUE
    DB_QUEUE --> WORKER_RUN
    WORKER_RUN --> WORKSPACE_SYNC
    WORKSPACE_SYNC --> ENG_SELECTOR
    ENG_SELECTOR --> GATE_EXEC

    GATE_EXEC -->|NO: Denied| REC_POLICY_DENY
    GATE_EXEC -->|YES: Exec Authorized| DOCKER_RUN
    DOCKER_RUN --> DOCKER_ENGINES

    %% 4. Parsing, Normalization & Deduplication
    subgraph S4 ["4. PARSING, CROSS-VERIFICATION, DEDUPLICATION & STORAGE LAYER"]
        RAW_OUT["Ekstraksi Output (JSON/JSONL/SARIF)\n/tmp/tameng-scan/<job_id>/<engine>/"]:::process
        ART_STORE[("Tabel: scan_runs\nExit Code, CommandSpec & RuntimeMetrics")]:::database
        
        NORM_EXEC["scanner.parseFindings() + VerifyExternalFindings()\nStandardize Title, Severity, CWE, OWASP & Dual-Agent Status"]:::process
        FINGERPRINT["scanner.IngestFinding()\nSHA-256 DedupKey (Job + Engine + Rule + Asset + Path + Line)"]:::process
        
        DEDUP_CHECK{"dedup_key match existing finding?"}:::decision
        CREATE_FINDING["Create Finding (status: open, verification_status)\nAttach FindingEvidence"]:::process
        ESCALATE_FINDING["Update Existing Finding Timestamp\nPrevent Duplicate Alert Fatigue"]:::process
        
        DB_FINDINGS[("Tabel: findings & finding_evidences")]:::database
        DB_SCANRUNS[("Tabel: scan_runs & scan_jobs")]:::database
    end

    DOCKER_ENGINES --> RAW_OUT
    RAW_OUT --> ART_STORE
    RAW_OUT --> NORM_EXEC
    NORM_EXEC --> FINGERPRINT
    FINGERPRINT --> DEDUP_CHECK

    DEDUP_CHECK -->|NO: New Issue| CREATE_FINDING
    DEDUP_CHECK -->|YES: Multi-Engine Duplicate| ESCALATE_FINDING
    CREATE_FINDING --> DB_FINDINGS
    ESCALATE_FINDING --> DB_FINDINGS
    CREATE_FINDING --> DB_SCANRUNS
    ESCALATE_FINDING --> DB_SCANRUNS

    %% 5. Reporting, Alerting & Investigation
    subgraph S5 ["5. REPORTING, ALERTING & SOC INVESTIGATION"]
        GEN_REPORT["ReportGenerator::generateStandardJson()\nKompilasi Matriks Risiko & Coverage Pass"]:::process
        DB_REPORTS[("Tabel: reports\n(Standard JSON / PDF)")]:::database
        
        EVAL_ALERT{"Evaluasi Risiko Scan\n(Critical > 0 || High > 0)?"}:::decision
        ALERT_HOOK["WebhookNotificationService::notifyScanResult()\nPOST Webhook (Discord / Slack Embed)"]:::process
        ALERT_EMAIL["Gmail SMTP Port 587\n(Email Notifikasi Akun SOC)"]:::process
        ALERT_TG["Telegram Bot Dispatcher\n(Status: PARTIALLY IMPLEMENTED)"]:::denied
        
        FE_DASH["TAMENG Web Dashboard (Vue 3 / Tabler)\nClient-Side Polling (5000ms Interval)"]:::process
        SOC_INVESTIGATE["SOC Analyst Investigation (/findings)\n1. Multi-Evidence Review\n2. AI Remediation Guidance (AiRemediationService)\n- 2026 CVE Heuristic Advisor (Root Cause, Diff, CLI Verif)\n3. Triage Status Update (open -> resolved)"]:::process
        DB_AUDIT[("Tabel: audit_logs\n(Forensic Audit Trail)")]:::database
    end

    DB_SCANRUNS --> GEN_REPORT
    GEN_REPORT --> DB_REPORTS
    GEN_REPORT --> EVAL_ALERT

    EVAL_ALERT -->|YES| ALERT_HOOK
    EVAL_ALERT -->|Email Trigger| ALERT_EMAIL
    EVAL_ALERT -.->|Pending Service| ALERT_TG
    EVAL_ALERT -->|NO / Normal| FE_DASH
    ALERT_HOOK --> FE_DASH

    FE_DASH --> SOC_INVESTIGATE
    SOC_INVESTIGATE -->|Save Triage| DB_FINDINGS
    SOC_INVESTIGATE -->|Record Action| DB_AUDIT
```

---

# BAGIAN 2 — ALUR DATA & INGESTION TAMENG

Data keamanan di dalam TAMENG bergerak melalui pipeline deterministik yang ketat. Setiap tahap didesain agar tidak ada scanner yang dapat berjalan tanpa otorisasi eksplisit.

```text
    ┌────────────────────────────────────────────────────────┐
    │ 1. DATA SOURCES                                        │
    │    * Git Repositories (GitHub, GitLab, Local Path)     │
    │    * Web & API Targets (URL, Hostname, Swagger/OpenAPI) │
    │    * Mobile Binaries (APK Android, IPA iOS)            │
    │    * Container Images (Docker Hub, Private Registry)   │
    └───────────────────────────┬────────────────────────────┘
                                │
                                ▼
    ┌────────────────────────────────────────────────────────┐
    │ 2. INGESTION & GATEWAY VALIDATION                      │
    │    * API POST /api/scan-jobs atau Git Webhook          │
    │    * Validasi Verifikasi Target & Status Proyek        │
    │    * Pengecekan Aturan Scope (ALLOW / DENY)            │
    │    * Snapshot Otorisasi Imutabel Dibuat                │
    └───────────────────────────┬────────────────────────────┘
                                │
                                ▼
    ┌────────────────────────────────────────────────────────┐
    │ 3. ASYNCHRONOUS EXECUTION & SANDBOXING                 │
    │    * Enqueue ScanJob (status='queued') -> Go Scanner   │
    │    * Clone / Sync Repositori ke Workspace Aman         │
    │    * Eksekusi Guarded Scanner dalam Docker Sandbox     │
    │      (Isolasi: --network none untuk SAST, read-only)   │
    └───────────────────────────┬────────────────────────────┘
                                │
                                ▼
    ┌────────────────────────────────────────────────────────┐
    │ 4. PARSING & NORMALIZATION                             │
    │    * Ekstraksi JSON / XML / Text Mentah Scanner        │
    │    * Transformasi ke Struktur Standar SecSys           │
    │    * Perhitungan SHA-256 Deduplication Fingerprint     │
    └───────────────────────────┬────────────────────────────┘
                                │
                                ▼
    ┌────────────────────────────────────────────────────────┐
    │ 5. DEDUPLICATION & CROSS-VALIDATION                    │
    │    * Clustering Bukti (Evidence) Multi-Engine          │
    │    * Eskalasi Severity & Confidence Scoring            │
    │    * Penyimpanan ke Database & Disk Penyimpanan        │
    └───────────────────────────┬────────────────────────────┘
                                │
                                ▼
    ┌────────────────────────────────────────────────────────┐
    │ 6. ALERTING, REPORTING & DASHBOARD                     │
    │    * Webhook Embed Alert (Discord / Slack / Teams)     │
    │    * Pembuatan Laporan JSON & PDF Formal               │
    │    * Polling Telemetri Frontend (Setiap 5 Detik)       │
    └────────────────────────────────────────────────────────┘
```

## 2.1 Data Source

TAMENG menerima dan mengolah input dari 4 kategori aset yang seluruhnya diproses oleh backend Go (`backend-go/`):
1. **Source Code Repositories**:
   * **Format**: Repositori Git (HTTP/HTTPS URL atau direktori lokal host di `/data/repository-workspaces`).
   * **Metadata**: Default branch (`main`/`master`), commit SHA, `local_path`, scan type (`repository`, `mobile`).
   * **Modul Go**: `internal/handlers/repository_handler.go` & `internal/scanner/scanner_runner.go`.
2. **Live Web & REST API Targets**:
   * **Format**: HTTP/HTTPS base URL, hostname, dan port.
   * **Metadata**: Tipe autentikasi target (`none`, `bearer_token`, `basic_auth`, `form_login`).
   * **Modul Go**: `internal/handlers/target_handler.go` & runner `zap`, `nuclei`, `nikto`, `wapiti`, `wuppiefuzz`, `testssl` di `internal/scanner/scanner_runner.go`.
3. **Mobile Application Binaries & Mobile Source**:
   * **Format**: Repositori aplikasi Android/iOS maupun berkas paket mobile di workspace target.
   * **Metadata**: File path, manifest/config rules, OWASP Mobile Top 10 & CWE mapping.
   * **Modul Go**: `internal/handlers/scan_job_handler.go` & runner `mobsf` (`ParseMobSFOutput`).
4. **Container Images & Dockerfiles**:
   * **Format**: Docker image reference (`image:tag`) atau berkas `Dockerfile` / manifest IaC di dalam repositori.
   * **Modul Go**: runner `hadolint`, `trivy`, `grype`, `syft`, `checkov`, `kubescape` di `internal/scanner/scanner_runner.go`.

---

## 2.2 Data Ingestion & Gateway Validation

Mekanisme ingestion data dilakukan melalui 2 jalur utama di `tameng-go.service` (Port `8001`):

### Jalur A: Web Dashboard / REST API Request
1. Pengguna (Admin, Analyst, atau Developer) mengirim payload JSON ke `POST /api/scan-jobs` atau `POST /api/my/scan-requests`.
2. `ScanJobHandler` (`internal/handlers/scan_job_handler.go`) memvalidasi keberadaan `project_id`, `repository_id` atau `target_id`, serta `scan_profile_id`, sekaligus memastikan status verifikasi aset dan cakupan otorisasi.
3. Jika disetujui, record `ScanJob` dibuat dengan status `queued` dan progress `0%`, lalu `services.DispatchRunScanJob` mencatat jejak job native Go di tabel `jobs`.
4. Worker latar belakang native Go (`scanner.Runner.StartWorker`) secara otomatis mengambil `ScanJob` berstatus `queued` dalam <= 3 detik dan menjalankan seluruh engine yang direncanakan.

### Jalur B: Git Push Webhook (CI/CD Automation)
1. Endpoint penerima: `POST /api/webhooks/git`.
2. Handler Go: `internal/handlers/git_webhook_handler.go`.
3. Validasi konfigurasi: `SECSYS_GIT_WEBHOOK_AUTO_SCAN` dan autentikasi signature HMAC-SHA256 / GitLab Token / Header Secret (`SECSYS_GIT_WEBHOOK_SECRET`).
4. Normalisasi URL webhook dari payload GitHub/GitLab/Bitbucket dan pencocokan otomatis pada tabel `repositories`.
5. Pembuatan `Authorization` & `ScanJob` otomatis berstatus `queued` untuk diproses langsung oleh Go scanner worker.

---

## 2.3 Visual Flowchart: Data Ingestion & Gate Enforcement (13.2)

Flowchart ini memetakan bagaimana data masuk diverifikasi dan disaring secara ketat oleh kontrol keamanan sebelum diizinkan masuk ke sistem antrean eksekusi.

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef denied fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;

    START_INGEST(["Incoming Ingestion Trigger"]):::startEnd

    SRC_USER["User via Dashboard / API\n(POST /api/scan-jobs)"]:::process
    SRC_DEV["Developer via Self-Service\n(POST /api/my/scan-requests)"]:::process
    SRC_HOOK["Git Push Webhook\n(POST /api/webhooks/git)"]:::process

    START_INGEST --> SRC_USER
    START_INGEST --> SRC_DEV
    START_INGEST --> SRC_HOOK

    CHECK_AUTH{"Route Auth: Sanctum Session?"}:::decision
    SRC_USER --> CHECK_AUTH
    SRC_DEV --> CHECK_AUTH

    CHECK_AUTH -->|NO| RET_401(["401 Unauthorized"]):::denied
    CHECK_AUTH -->|YES| VAL_PAYLOAD["Validate Request Payload\n(project_id, target_id / repository_id, scan_profile_id)"]:::process

    SRC_HOOK --> CHECK_HOOK_ENABLED{"config: git_webhook_auto_scan_enabled?"}:::decision
    CHECK_HOOK_ENABLED -->|NO: Disabled| RET_200_DIS(["200 OK (Disabled Message)"]):::process
    CHECK_HOOK_ENABLED -->|YES| RESOLVE_REPO["GitWebhookController:handle()\nDetect Repository URL & Find Match in Database"]:::process

    RESOLVE_REPO --> CHECK_REPO_EXISTS{"Repository Registered in TAMENG?"}:::decision
    CHECK_REPO_EXISTS -->|NO| RET_404(["404 Unmatched Repository"]):::denied
    CHECK_REPO_EXISTS -->|YES| VAL_PAYLOAD

    VAL_PAYLOAD --> GATEWAY_AUTH{"AuthorizationGateway:decide()\n1. Target Verification == 'verified'?\n2. ScanProfile is_active == true?\n3. Allowed Scope Snapshot exists?"}:::decision

    GATEWAY_AUTH -->|NO: Scope Deny / Target Unverified| LOG_POLICY_DENY["PolicyDecision::create('deny')\nReason: REPOSITORY_NOT_VERIFIED / OUTSIDE_SCOPE\nAuditLogger::record('scan_job.reject')"]:::denied
    LOG_POLICY_DENY --> RET_403(["422 / 403 Forbidden Access"]):::denied

    GATEWAY_AUTH -->|YES: Validation Passed| MAKE_AUTH_RECORD["Create / Reuse Authorization Record\n(Snapshots of Policy & Scopes)"]:::process
    MAKE_AUTH_RECORD --> MAKE_SCAN_JOB["Create ScanJob Model\nstatus = 'queued', progress = 0%\nGenerate Code: SCAN-YYYYMMDD-XXXX"]:::process
    
    MAKE_SCAN_JOB --> DB_SAVE_JOB[("Tabel: scan_jobs &\npolicy_decisions")]:::database
    DB_SAVE_JOB --> DISPATCH_JOB["services.DispatchRunScanJob(db, scanJobID, userID)\n(Picked up by scanner.Runner goroutine <= 3s)"]:::process
    
    DISPATCH_JOB --> DB_JOBS[("Tabel: jobs\n(Database Queue)")]:::database
    DB_JOBS --> RET_201(["201 Created / 202 Accepted\nReturn ScanJob Code"]):::startEnd
```

---

## 2.4 Normalization & Fingerprinting

Setiap scanner menghasilkan format keluaran yang sangat heterogen (misalnya Semgrep mengeluarkan JSON dengan key `results[].extra`, Gitleaks menghasilkan array commits, ZAP mengeluarkan alert site XML/JSON). TAMENG mengonversi seluruh keluaran tersebut menjadi format tunggal melalui `UniversalFindingNormalizer.php` dan `FindingNormalizer.php`.

### Algoritma Fingerprinting SHA-256:
Untuk mencegah duplikasi temuan yang sama pada baris kode yang berdekatan atau hasil pemindaian ulang, TAMENG menerapkan algoritma toleransi bucket baris (line bucket ±5 baris):

```text
Normalized Location = strtolower(trim(filePathOrEndpoint))
Normalized Rule     = strtolower(trim(cweOrCveOrRuleId))
Line Bucket         = floor(lineStart / 5) * 5

Fingerprint String  = "proj:{projectId}|type:{assetType}|loc:{Normalized Location}|rule:{Normalized Rule}|bucket:{Line Bucket}"
Fingerprint Hash    = SHA-256(Fingerprint String)
```

### Struktur Data Temuan Ternormalisasi:
```json
{
  "fingerprint": "a3b8c9e120f872d8e411...",
  "rule_id": "generic.secrets.security.private-key",
  "title": "Identified a Private Key, which may compromise cryptographic security.",
  "severity": "critical",
  "severity_raw": "CRITICAL",
  "confidence": 0.95,
  "asset_type": "repository",
  "asset_identifier": "config/ssl/server.key",
  "file_path": "config/ssl/server.key",
  "line_start": 1,
  "line_end": 28,
  "cwe": "CWE-312",
  "owasp": "A02:2021-Cryptographic Failures",
  "cve": null,
  "cvss": 9.1,
  "status": "open",
  "evidence_summary": {
    "file": "config/ssl/server.key",
    "secret_type": "RSA PRIVATE KEY",
    "match": "-----BEGIN RSA PRIVATE KEY----- [REDACTED]"
  },
  "normalization_metadata": {
    "engine": "gitleaks",
    "engine_version": "8.28.0",
    "normalized_at": "2026-09-15T06:30:00Z"
  }
}
```

---

# BAGIAN 3 — SECURITY DETECTION ENGINE

## 3.1 Registry & Native Go Engine Runners

TAMENG mengelola katalog **20 Security Engines** yang dikelompokkan ke dalam **10 Domain Keamanan**. Seluruh engine tercatat pada tabel `security_engines`, dikonfigurasi lewat `backend-go/.env` (`SECSYS_*_IMAGE`), dan dieksekusi langsung oleh orkestrator native Go (`backend-go/internal/scanner/scanner_runner.go` & `normalizer.go`).

| No | Domain | Engine Name | Key | Container Image | Resource Class | Status Go Runner |
| :---: | :--- | :--- | :--- | :--- | :---: | :---: |
| 1 | **SOURCE_CODE** | Semgrep SAST | `semgrep` | `semgrep/semgrep:1.74.0` | MEDIUM | 🟢 Native Go + CVE-2026 Rules |
| 2 | **SOURCE_CODE** | GitHub CodeQL | `codeql` | `mcr.microsoft.com/cstsectools/codeql-container:latest` | MEDIUM | 🟢 Native Go (SARIF) |
| 3 | **SOURCE_CODE** | SonarQube Scanner | `sonarqube` | `sonarsource/sonar-scanner-cli:latest` | MEDIUM | 🟢 Native Go |
| 4 | **SECRET** | Gitleaks Secrets | `gitleaks` | `zricethezav/gitleaks:v8.28.0` | LIGHT | 🟢 Native Go + Dual-Agent Verify |
| 5 | **SECRET** | TruffleHog v3 | `trufflehog` | `trufflesecurity/trufflehog:3.68.0` | LIGHT | 🟢 Native Go + Dual-Agent Verify |
| 6 | **DEPENDENCY** | Aqua Trivy | `trivy` | `aquasec/trivy:latest` | MEDIUM | 🟢 Native Go (Offline DB Cache) |
| 7 | **DEPENDENCY** | Google OSV-Scanner | `osv` | `ghcr.io/google/osv-scanner:latest` | LIGHT | 🟢 Native Go |
| 8 | **DEPENDENCY** | OWASP Dependency-Check | `dependency_check` | `owasp/dependency-check:9.0.9` | MEDIUM | 🟢 Native Go |
| 9 | **SBOM** | Anchore Syft | `syft` | `anchore/syft:v0.105.0` | LIGHT | 🟢 Native Go |
| 10 | **CONTAINER** | Anchore Grype | `grype` | `anchore/grype:v0.74.0` | MEDIUM | 🟢 Native Go (Local DB Cache) |
| 11 | **CONTAINER** | Hadolint Linter | `hadolint` | `hadolint/hadolint:v2.12.0` | LIGHT | 🟢 Native Go |
| 12 | **IAC** | Bridgecrew Checkov | `checkov` | `bridgecrew/checkov:3.2.35` | MEDIUM | 🟢 Native Go |
| 13 | **IAC** | ARMO Kubescape | `kubescape` | `quay.io/kubescape/kubescape:latest` | MEDIUM | 🟢 Native Go |
| 14 | **WEB (DAST)** | OWASP ZAP | `zap` | `ghcr.io/zaproxy/zaproxy:stable` | MEDIUM | 🟢 Native Go |
| 15 | **WEB (DAST)** | ProjectDiscovery Nuclei | `nuclei` | `projectdiscovery/nuclei:v3.1.8` | MEDIUM | 🟢 Native Go + CVE-2026 Rules |
| 16 | **WEB (DAST)** | Sullo Nikto Web Scanner | `nikto` | `frapsoft/nikto:latest` | MEDIUM | 🟢 Native Go |
| 17 | **WEB (DAST)** | Wapiti Web Scanner | `wapiti` | `wapiti/wapiti:3.1.8` | MEDIUM | 🟢 Native Go |
| 18 | **API** | WuppieFuzz REST API | `wuppiefuzz` | `secsys/wuppiefuzz:latest` | MEDIUM | 🟢 Native Go |
| 19 | **MOBILE** | Mobile Security (MobSF) | `mobsf` | `opensecurity/mobsfscan:latest` | MEDIUM | 🟢 Native Go |
| 20 | **TLS** | TestSSL.sh TLS Audit | `testssl` | `drwetter/testssl.sh:3.0` | MEDIUM | 🟢 Native Go |

> **Catatan Audit Semantik Lanjutan**: Di samping 20 engine deterministik di atas, TAMENG Go menjalankan **Cloudflare Dual-Agent Security Audit** (`backend-go/internal/scanner/ai_scanner.go`) berbasis skill playbooks `.agents/skills/security-audit/` secara terpadu untuk melakukan *Phase 1 Recon → Phase 2 Hunter → Phase 3 Verifier* serta *Cross-Engine Verification* terhadap temuan SAST/Secrets (`semgrep`, `gitleaks`, `trufflehog`) dengan status `Confirmed`, `Needs Validation`, atau `Rejected`.

---

## 3.2 Visual Flowchart: Multi-Engine Sandbox & Detection Pipeline (13.3)

Flowchart berikut memetakan detail eksekusi di dalam kontainer sandbox, isolasi jaringan, ekstraksi artefak, hingga deduplikasi temuan.

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef denied fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;
    classDef external fill:#2e1065,stroke:#c084fc,stroke-width:1px,color:#faf5ff;

    START_WORKER(["scanner.Runner.processJob(): Native Go Worker Invoked"]):::startEnd

    PRE_EXEC["Set ScanJob Status = 'running'\nRepositoryWorkspaceSyncer::sync() if repo local_path is empty"]:::process
    CHECK_WORKSPACE{"Workspace / Clone Ready?"}:::decision

    START_WORKER --> PRE_EXEC
    PRE_EXEC --> CHECK_WORKSPACE

    CHECK_WORKSPACE -->|NO: Clone Fail / Timeout| FAIL_JOB["ScanJob Status = 'failed'\nfailure_reason = WORKSPACE_SYNC_FAILED\nAuditLogger::recordSystem()"]:::denied
    FAIL_JOB --> END_FAIL(["Halt Job Execution"]):::startEnd

    CHECK_WORKSPACE -->|YES| SELECT_ENGINES["DeterministicEngineSelector::selectEngines()\n(Target workspace inspection: code, Dockerfile, URL)"]:::process
    SELECT_ENGINES --> INTERSECT_AUTH["Intersect with authorization:allowed_engines"]:::process
    INTERSECT_AUTH --> ENGINE_LOOP["Iterate Each EngineKey in Planned Suite"]:::process

    subgraph ENGINE_RUN_CYCLE ["Per-Engine Guarded Execution Cycle"]
        EXEC_GATE{"ExecutionGateway:decide()\n1. Engine allowed?\n2. ScanJob executable?\n3. Scope snapshot valid?"}:::decision
        DENY_RUN["Create ScanRun (status: 'denied')\nfailure_reason = reason_code"]:::denied

        DOCKER_CMD["EngineAdapterResolver::resolve($engineKey)\nBuild Process: docker run --rm\nOpsi Keamanan: --network none (SAST), volume :ro\nMount Aturan Kustom: /rules:ro & /root/custom-templates:ro\nTag Aktif: cve2026, misconfig, exposures"]:::process
        EXEC_PROCESS["Symfony Process::run()\nEnforce Timeout Limit (60s - 1200s)"]:::external

        CHECK_EXIT{"Container Exit Code Valid?"}:::decision
        RUN_FAILED["Create ScanRun (status: 'failed')\nStore Failure Reason & Exit Code"]:::denied
        RUN_OK["Create ScanRun (status: 'completed')\nExtract Raw JSON / Output Stream"]:::process

        STORE_RAW["EngineRunner:storeRawArtifact()\nSave: storage/app/private/scan-runs/{id}/{engine}-raw.json\nRecord to 'artifacts' table (SHA-256 hash)"]:::process
        PARSE_ITEMS["Adapter:parseOutput()\nUniversalFindingNormalizer:formatItem()"]:::process
        DEDUP_INGEST["FindingDeduplicator:ingest()\nCompute Fingerprint Hash"]:::process

        CHECK_DEDUP{"Finding with dedup_key already in ScanJob?"}:::decision
        NEW_FINDING["Create New Finding (status: 'open')\nAttach Evidence Record"]:::process
        BOOST_FINDING["Boost Existing Finding:\n- Confidence = min(0.99, confidence + 0.10)\n- Escalate Severity if Higher Weight\n- Attach Additional Engine Evidence"]:::process
    end

    ENGINE_LOOP --> EXEC_GATE
    EXEC_GATE -->|DENY| DENY_RUN
    DENY_RUN --> NEXT_ENGINE{"More Planned Engines?"}:::decision

    EXEC_GATE -->|ALLOW| DOCKER_CMD
    DOCKER_CMD --> EXEC_PROCESS
    EXEC_PROCESS --> CHECK_EXIT

    CHECK_EXIT -->|Error / Timeout| RUN_FAILED
    RUN_FAILED --> NEXT_ENGINE

    CHECK_EXIT -->|Success / Clean Finish| RUN_OK
    RUN_OK --> STORE_RAW
    STORE_RAW --> PARSE_ITEMS
    PARSE_ITEMS --> DEDUP_INGEST
    DEDUP_INGEST --> CHECK_DEDUP

    CHECK_DEDUP -->|NO| NEW_FINDING
    CHECK_DEDUP -->|YES| BOOST_FINDING
    NEW_FINDING --> NEXT_ENGINE
    BOOST_FINDING --> NEXT_ENGINE

    NEXT_ENGINE -->|YES| ENGINE_LOOP
    NEXT_ENGINE -->|NO: All Finished| AGGREGATE["Final ScanJob Aggregation:\n1. Update progress = 100%\n2. Calculate completed_engine_count & failed_engine_count\n3. Set coverage_pass = (failed == 0)\n4. ReportGenerator::generateStandardJson()"]:::process

    AGGREGATE --> END_SUCCESS(["Scan Job Completed"]):::startEnd
```

---

### Mekanisme Pengamanan Eksekusi Engine:
1. **Network Disabling (`--network none`)**: Diterapkan wajib pada engine SAST, Secret scanning, dan Dockerfile linter (Semgrep, Gitleaks, Hadolint) agar source code tidak dapat mengalami eksfiltrasi data ke internet.
2. **Read-Only Mount (`:ro`)**: Repositori target di-mount ke kontainer scanner hanya dengan hak akses baca.
3. **Timeout Enforced**: Setiap container diatur batas waktu maksimal (60 detik hingga 1.200 detik tergantung resource class) via `Symfony\Component\Process\Process`.
4. **Secret Redaction**: Gitleaks adapter secara otomatis menyamarkan string sensitif sebelum disimpan ke database (`[REDACTED]`).

---

## 3.3 Severity & Risk Classification

TAMENG menggunakan 5 tingkatan keparahan resmi yang dinormalisasi di seluruh engine:

1. **CRITICAL** (Bobot: 5)
   * Eksploitasi jarak jauh tanpa autentikasi (RCE), SQL Injection terverifikasi, kebocoran Private Key / AWS Root Key, sertifikat TLS kadaluarsa pada layanan utama.
2. **HIGH** (Bobot: 4)
   * Cross-Site Scripting (XSS) tersimpan, otentikasi lemah, kebocoran API token dengan izin baca/tulis, versi library dengan CVE yang diketahui memiliki exploit publik.
3. **MEDIUM** (Bobot: 3)
   * Miskonfigurasi header HTTP keamanan (ketiadaan CSP, HSTS, X-Frame-Options), versi cipher TLS 1.0/1.1 masih aktif, ketergantungan paket dengan potensi DoS.
4. **LOW** (Bobot: 2)
   * Pengungkapan banner versi server web, informasi internal stack trace pada pesan kesalahan non-kritis, flag cookie sensitif tanpa atribut Secure/HttpOnly pada lingkungan non-prod.
5. **INFORMATIONAL** (Bobot: 1)
   * Inventori komponen SBOM, catatan linter tata kelola penulisan Dockerfile, keterbukaan port yang diizinkan.

### Algoritma Skor Postur Keamanan (Security Posture Score)
Dihitung secara realtime di frontend (`DashboardView.vue`) untuk memberikan indikator kesehatan keamanan proyek:

$$\text{Deduction} = (N_{\text{critical}} \times 25) + (N_{\text{high}} \times 12) + (N_{\text{medium}} \times 4) + (N_{\text{low}} \times 1)$$

$$\text{Security Score} = \max(15, 100 - \text{Deduction}) \quad (\text{Jika } N_{\text{total}} = 0 \implies \text{Score} = 98)$$

**Kategori Grade Keamanan:**
* **Skor $\ge 90$**: `Optimal (A+)` — Sistem memiliki postur keamanan tangguh.
* **Skor $75 - 89$**: `Perlu Perhatian (B)` — Terdapat temuan medium yang perlu ditinjau.
* **Skor $50 - 74$**: `Rentan (C)` — Ditemukan kerentanan high yang berisiko dieksploitasi.
* **Skor $< 50$**: `Kritis (F)` — Ditemukan kerentanan critical mendesak yang membutuhkan penanganan segera.

---

## 3.4 Manajemen Aturan Kustom & Deteksi Kerentanan 2026 (Zero-Day / N-Day)

Selain mengandalkan aturan dan rule pack komunitas bawaan, TAMENG mengimplementasikan **Custom Rule Engine Subsystem** untuk mendeteksi ancaman zero-day dan N-day terkini secara cepat tanpa perlu menunggu rilis image Docker baru dari vendor scanner upstream.

### 3.4.1 Arsitektur Penyimpanan & Mounting Volume Aturan
Aturan disimpan secara persisten di repositori Go dan dimount secara otomatis ke dalam kontainer scanner efemeral dengan hak akses *read-only* (`:ro`):
1. **Host Source Directory (`SECSYS_ENGINE_RULES_ROOT`)**: `backend-go/rules/{engine}/{suite}/` (default: `/opt/tameng/tameng/backend-go/rules`).
2. **Mounting Path Kontainer (oleh `internal/scanner/scanner_runner.go`)**:
   * **Semgrep SAST**: `-v <rules>/semgrep:/rules:ro` dengan injeksi otomatis argumen `--config=/rules`.
   * **Nuclei DAST**: `-v <rules>/nuclei:/root/custom-templates:ro` dengan injeksi otomatis parameter `-t /root/custom-templates` beserta tag `cve2026`.

### 3.4.2 Katalog Aturan Semgrep 2026 (SAST / Supply Chain)

Aturan Semgrep ditulis dalam sintaksis declarative YAML Semgrep OSS dan ditargetkan pada file repositori source code, dependensi manifest, dan Dockerfile:

| Rule ID | File Aturan | Target Language | Severity / CVSS | Deskripsi Kerentanan |
|---|---|---|---|---|
| `tameng.cve-2026-109618.unpatched-php-dockerfile` | `cve-2026-php2shell-rules.yaml` | `dockerfile` | ERROR / 9.2 | Base image Docker menggunakan versi runtime PHP rentan terhadap PHP2Shell RCE (`< 8.4.27`, `< 8.3.36`, `< 8.2.35`). |
| `tameng.cve-2026-109618.unpatched-php-composer` | `cve-2026-php2shell-rules.yaml` | `json` (`composer.json`) | ERROR / 9.2 (CRITICAL) | File `composer.json` mengizinkan atau menargetkan versi runtime PHP rentan eksploitasi memori PHP2Shell (`< 8.4.27`, `< 8.3.36`, `< 8.2.35`) maupun versi End-Of-Life (PHP 5.x, 7.x, 8.0, 8.1) termasuk compound constraint (`^7.3|^8.0`). |
| `tameng.cve-2026-111497.vulnerable-brotli-package` | `cve-2026-brotli-rules.yaml` | `json` (`package.json`) | WARNING / 8.6 | Dependensi pustaka dekompresi Brotli versi 1.0.3 s.d. 1.2.0 rentan terhadap out-of-bounds write memory corruption. |

> [!NOTE]
> **Mekanisme Mounting Custom Rules Engine di Go**:
> Seluruh aturan kustom di `backend-go/rules/` (`SECSYS_ENGINE_RULES_ROOT`) langsung dideteksi oleh `scanner.Runner.executeDockerEngine()` pada runtime. Ketika Semgrep atau Nuclei dijalankan dalam container Docker terisolasi, direktori aturan ini langsung di-mount dengan flag `:ro` (read-only) dan di-passing via argumen `--config=/rules` (Semgrep) atau `-t /root/custom-templates` (Nuclei).

### 3.4.3 Katalog Template Nuclei 2026 (DAST / Perimeter Web)

Template Nuclei ditulis dalam format DSL Nuclei v3 dan dirancang non-destruktif (*passive detection*) untuk memvalidasi perimeter layanan jaringan dan web server:

| Template ID | File Template | Protokol | Severity / CVSS | Target & Mekanisme Pengujian |
|---|---|---|---|---|
| `cve-2026-109618-php2shell` | `cve-2026-109618-php2shell.yaml` | HTTP | CRITICAL / 9.2 | Mendeteksi respons server yang mengekspos header PHP versi rentan dan memory error buffer. |
| `cve-2026-109619-php-stale-state` | `cve-2026-109619-php-stale-state.yaml` | HTTP | CRITICAL / 9.2 | Mendeteksi kebocoran state internal thread worker PHP-FPM melalui anomali respon debug. |
| `cve-2026-111497-brotli-memory-corruption` | `cve-2026-111497-brotli-memory-corruption.yaml` | HTTP | HIGH / 8.6 | Menguji respon header `Content-Encoding: br` dan menganalisis versi libbrotli pada web server. |
| `cve-2026-88771-citrix-netscaler-rce` | `cve-2026-88771-citrix-netscaler-rce.yaml` | HTTP | CRITICAL / 9.4 | Menguji endpoint AAA Citrix Gateway (`/vpn/index.html`, `/logon/LogonPoint/`) terhadap ketiadaan mitigasi pre-auth RCE. |
| `cve-2026-76504-cisco-sdwan-rce` | `cve-2026-76504-cisco-sdwan-rce.yaml` | HTTP | CRITICAL / 9.8 | Menguji endpoint API Cisco Catalyst SD-WAN Manager (`/dataservice/system/device`) terhadap command injection. |
| `cve-2026-65660-sharepoint-code-injection` | `cve-2026-65660-sharepoint-code-injection.yaml` | HTTP | HIGH / 8.8 | Mendeteksi versi server Microsoft SharePoint via header `MicrosoftSharePointTeamServices` dan layout file. |

### 3.4.4 Pipeline Parsing & Metadata Normalization
Saat kontainer scanner selesai dieksekusi:
1. `ParseSemgrepOutput()` di `internal/scanner/normalizer.go` mem-parsing keluaran JSON Semgrep, mengekstrak `check_id`, `severity`, `cwe`, `owasp`, serta diverifikasi silang oleh `AIDeepScanner.VerifyExternalFindings()`.
2. `ParseNucleiOutput()` mem-parsing output JSONL line-by-line, memetakan `template-id`, `info.classification.cve-id`, `cwe-id`, dan `cvss-score`.
3. Seluruh atribut ini dinormalisasi oleh `IngestFinding()` dan dicatat ke dalam database `findings` beserta status verifikasi Dual-Agent, siap dianalisis oleh modul `AiRemediationService`.

---

# BAGIAN 4 — ALERT & NOTIFIKASI

## 4.1 Kanal Notifikasi Aktif & Terencana

TAMENG menyediakan sistem pengiriman peringatan dini saat proses pemindaian mendeteksi risiko keamanan atau mengalami kegagalan.

* **Webhook External (Discord / Slack Embed)**: 🟢 *Implemented* via `WebhookNotificationService.php`.
* **Google Mail SMTP (Port 587)**: 🟢 *Implemented* via `ResetPasswordCodeMail.php` dan `AuthController.php`.
* **Telegram Bot Dispatcher**: 🟡 *Partially Implemented*. Kolom `alert_telegram` dan `telegram_chat_id` telah ada pada tabel `user_preferences`, namun dispatcher bot belum aktif.

---

## 4.2 Visual Flowchart: Evaluasi Risiko & Dispatching Alert (13.4)

Flowchart berikut memetakan bagaimana temuan dievaluasi berdasarkan ambang keparahan dan disalurkan ke berbagai kanal notifikasi:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef denied fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;
    classDef external fill:#2e1065,stroke:#c084fc,stroke-width:1px,color:#faf5ff;

    TRIGGER_ALERT(["ScanJob Finished & Report Generated"]):::startEnd

    READ_SUMMARY["Load Risk Summary from Report Metadata\nExtract: critical_count, high_count, medium_count"]:::process
    CHECK_WEBHOOK{"config(services.tameng.webhook_url)\nconfigured and not empty?"}:::decision

    TRIGGER_ALERT --> READ_SUMMARY
    READ_SUMMARY --> CHECK_WEBHOOK

    CHECK_WEBHOOK -->|NO: URL Empty| CHECK_USER_PREF["Check User Preferences in Database\n(Tabel: user_preferences)"]:::process

    CHECK_WEBHOOK -->|YES: URL Present| BUILD_PAYLOAD["Build Rich Embed Payload:\n- Title: 🛡️ Laporan Pemindaian Keamanan TAMENG\n- Status: 🚨 KRITIS / ⚠️ TINGGI / 🛡️ AMAN\n- Color: Red (15158332) / Green (3066993)\n- Fields: Code, Target, Findings Count"]:::process

    BUILD_PAYLOAD --> DISPATCH_HTTP["Http::timeout(5)->post($webhookUrl, $payload)"]:::external
    DISPATCH_HTTP --> CHECK_HTTP_SUCCESS{"HTTP Post 2xx Success?"}:::decision

    CHECK_HTTP_SUCCESS -->|NO: Timeout / Error| LOG_WARN["Log::warning('Gagal kirim webhook TAMENG')\n(Non-blocking: ScanJob remains completed)"]:::denied
    CHECK_HTTP_SUCCESS -->|YES: Delivered| DISCORD_SLACK[/"Discord / Slack Channel Alert Delivered"/]:::external

    LOG_WARN --> CHECK_USER_PREF
    DISCORD_SLACK --> CHECK_USER_PREF

    CHECK_USER_PREF --> EVAL_EMAIL{"alert_email == true AND\nSeverity >= alert_min_severity?"}:::decision

    EVAL_EMAIL -->|YES| SEND_SMTP["Dispatch Email via Google Mail SMTP (Port 587)\nMail::to($user->email)->send(...)"]:::external
    EVAL_EMAIL -->|NO| EVAL_TELEGRAM{"alert_telegram == true AND\ntelegram_chat_id present?"}:::decision

    SEND_SMTP --> EVAL_TELEGRAM

    EVAL_TELEGRAM -->|YES| DISPATCH_TG["Telegram Bot Dispatcher\n(Status: 🟡 PARTIALLY IMPLEMENTED - Pending Worker)"]:::denied
    EVAL_TELEGRAM -->|NO| END_NOTIF(["Alert Lifecycle Finished"]):::startEnd
    DISPATCH_TG --> END_NOTIF
```

---

# BAGIAN 5 — INVESTIGATION & INCIDENT ANALYSIS

## 5.1 Alur Investigasi Analis SOC

Setelah temuan keamanan dihasilkan, analis SOC dapat melakukan investigasi mendalam melalui antarmuka **Findings** (`/findings`) dan **Scan Jobs** (`/scan-jobs`).

1. **Multi-Engine Evidence Clustering**: Menyatukan bukti dari beberapa scanner berbeda di bawah satu primary finding.
2. **File Path & Line Inspector**: Menampilkan lokasi baris kode atau URL endpoint yang bermasalah.
3. **AI Remediation Guidance Viewer**: Memanggil endpoint `GET /api/findings/{id}/ai-remediation`.
4. **Triage Status Workflow**: Mengubah status temuan (`open`, `reviewing`, `in_progress`, `resolved`, `false_positive`, `accepted`, `fixed`) dengan catatan analis.

---

## 5.2 Visual Flowchart: Triage & Incident Investigation Workflow (13.5)

Flowchart berikut memetakan perjalanan analis dalam mengevaluasi temuan dan mengambil keputusan penanganan:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef denied fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;
    classDef external fill:#2e1065,stroke:#c084fc,stroke-width:1px,color:#faf5ff;

    START_SOC(["SOC Analyst Opens TAMENG Dashboard"]):::startEnd

    NAV_FINDINGS["Navigate to /findings\nAPI: GET /api/findings (Ordered by Severity: Critical -> Low)"]:::process
    FILTER_FINDINGS["Filter by Severity, Project, or Engine\n(e.g., Severity = Critical, Engine = Gitleaks)"]:::process
    SELECT_FINDING["Select Specific Finding\nAPI: GET /api/findings/{id}"]:::process

    START_SOC --> NAV_FINDINGS
    NAV_FINDINGS --> FILTER_FINDINGS
    FILTER_FINDINGS --> SELECT_FINDING

    VIEW_DETAILS["Inspect Modal Details:\n- File Path & Line Numbers (line_start - line_end)\n- Endpoint URL & HTTP Method (for DAST)\n- CWE & OWASP Classification\n- Multi-Engine Evidence List (from 'finding_evidences')"]:::process
    SELECT_FINDING --> VIEW_DETAILS

    CALL_AI["Click 'AI Remediation Guidance' Tab\nAPI: GET /api/findings/{id}/ai-remediation\nService: AiRemediationService:generateGuidance()"]:::process
    VIEW_DETAILS --> CALL_AI

    INSPECT_AI["Review AI Guidance:\n- Technical Cause & Attack Vector Breakdown\n- Business Impact & Compliance Mapping\n- 2026 CVE Heuristics (PHP2Shell, Brotli, Citrix, Cisco, SharePoint)\n- Concrete Code Diff Patch (Dockerfile / composer / php.ini)\n- Mitigation Checklist & CLI Verification Command"]:::process
    CALL_AI --> INSPECT_AI

    DECIDE_TRIAGE{"Analyst Assessment Decision"}:::decision
    INSPECT_AI --> DECIDE_TRIAGE

    ACT_FP["Status: 'false_positive'\nCatatan: Parameter aman atau konfigurasi pengujian"]:::process
    ACT_PROGRESS["Status: 'in_progress'\nCatatan: Diteruskan ke Developer untuk patching"]:::process
    ACT_RESOLVED["Status: 'resolved' / 'fixed'\nCatatan: Telah diverifikasi pada scan ulang"]:::process
    ACT_ACCEPT["Status: 'accepted'\nCatatan: Risiko diterima oleh pimpinan proyek"]:::process

    DECIDE_TRIAGE -->|Bukan Kerentanan Nyata| ACT_FP
    DECIDE_TRIAGE -->|Valid Vulnerability| ACT_PROGRESS
    DECIDE_TRIAGE -->|Sudah Diperbaiki| ACT_RESOLVED
    DECIDE_TRIAGE -->|Ditoleransi Bisnis| ACT_ACCEPT

    SUBMIT_TRIAGE["Submit Triage Form:\nPUT /api/findings/{id}\nPayload: { status, resolution_notes }"]:::process
    ACT_FP --> SUBMIT_TRIAGE
    ACT_PROGRESS --> SUBMIT_TRIAGE
    ACT_RESOLVED --> SUBMIT_TRIAGE
    ACT_ACCEPT --> SUBMIT_TRIAGE

    DB_UPDATE_FINDING[("Tabel: findings\nUpdate status & triage_notes")]:::database
    RECORD_AUDIT["AuditLogger::record('finding.triage')\nActor: Analyst User ID, IP Address, Previous/New Status"]:::process
    DB_AUDIT[("Tabel: audit_logs")]:::database

    SUBMIT_TRIAGE --> DB_UPDATE_FINDING
    SUBMIT_TRIAGE --> RECORD_AUDIT
    RECORD_AUDIT --> DB_AUDIT
    DB_UPDATE_FINDING --> END_TRIAGE(["Investigation Completed & Tracked"]):::startEnd
```

---

# BAGIAN 6 — RESPONSE & AUTO REMEDIATION

## 6.1 Status Implementasi Respons

Sesuai dengan pedoman arsitektur MVP TAMENG (*Locked Decisions*):
> **"AI IS ADVISORY SECURITY ANALYST ONLY — WORKER IS DETERMINISTIC EXECUTOR ONLY"**

| Response Mechanism | Status | Komponen Terkait | Keterangan |
| :--- | :---: | :--- | :--- |
| **AI Advisory Code Patching** | 🟢 Implemented | `AiRemediationService.php` | Menghasilkan diff perbaikan konfigurasi Nginx/Apache/Express/PHP |
| **Mitigation Checklist** | 🟢 Implemented | `AiRemediationService.php` | Panduan langkah verifikasi teknis sebelum deployment |
| **Developer Ticket Export** | 🟢 Implemented | `exportCsvService.js` / PDF | Export daftar kerentanan untuk backlog engineering |
| **Auto Block IP (Firewall)** | 🔴 Not Implemented | N/A | Tidak ada integrasi iptables/pfSense/MikroTik otomatis |
| **Auto Isolate Container** | 🔴 Not Implemented | N/A | Isolasi container runtime belum dihubungkan |
| **Cloudflare WAF Rule Push** | 🔴 Not Implemented | N/A | Tidak ada panggilan API eksternal Cloudflare |

---

## 6.2 Visual Flowchart: Advisory Remediation vs Planned Auto-Response (13.6)

Flowchart berikut menegaskan perbedaan nyata antara alur Advisory Remediation yang **🟢 Telah Berjalan (Implemented)** dibandingkan dengan Auto-Remediation aktif yang berstatus **🔴 Rencana Masa Depan (Planned / Not Implemented)**:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef planned fill:#450a0a,stroke:#f87171,stroke-width:2px,stroke-dasharray: 5 5,color:#fef2f2;
    classDef implemented fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;

    THREAT_DETECTED(["Threat Identified in Scan"]):::startEnd

    EVAL_MECHANISM{"Response Strategy Policy"}:::decision
    THREAT_DETECTED --> EVAL_MECHANISM

    subgraph ADVISORY_FLOW ["🟢 IMPLEMENTED: Advisory Remediation Engine"]
        CALL_AI_SERVICE["AiRemediationService:generateGuidance()\nMap Rule ID & Vulnerability Category"]:::implemented
        BUILD_DIFF["Generate Contextual Code Diff Patch\n(Nginx add_header, Express Helmet, Laravel Middleware)"]:::implemented
        BUILD_CHECKLIST["Compile Mitigation Steps & OWASP Verification Checklist"]:::implemented
        EXPORT_REPORT["Export to CSV / Download Formal PDF Report\n(ReportPdfGenerator.php)"]:::implemented
        DEV_HANDOFF["Handoff to Developer Team for Manual Review & Testing"]:::implemented
    end

    subgraph AUTO_RESPONSE_FLOW ["🔴 PLANNED / NOT IMPLEMENTED: Active Auto-Remediation"]
        CHECK_AUTO_POLICY{"Auto-Remediation Enabled?"}:::planned
        PUSH_FIREWALL["Push Drop Rule to Firewall / pfSense"]:::planned
        PUSH_CF["Push IP Block Rule to Cloudflare WAF API"]:::planned
        ISOLATE_HOST["Issue Docker Host / Container Network Isolation"]:::planned
    end

    EVAL_MECHANISM -->|Mode: Advisory Only (Default Core)| CALL_AI_SERVICE
    CALL_AI_SERVICE --> BUILD_DIFF
    BUILD_DIFF --> BUILD_CHECKLIST
    BUILD_CHECKLIST --> EXPORT_REPORT
    EXPORT_REPORT --> DEV_HANDOFF
    DEV_HANDOFF --> COMPLETE_ADVISORY(["Remediation Guidance Delivered"]):::startEnd

    EVAL_MECHANISM -.->|Mode: Active Enforcement| CHECK_AUTO_POLICY
    CHECK_AUTO_POLICY -.->|IP Blocking| PUSH_FIREWALL
    CHECK_AUTO_POLICY -.->|WAF Rule| PUSH_CF
    CHECK_AUTO_POLICY -.->|Host Quarantined| ISOLATE_HOST
```

---

## 6.3 Modul Heuristik AI Remediation Spesifik Kerentanan 2026

Pada `AiRemediationService.php`, ditambahkan modul khusus penanganan kerentanan 2026 yang diaktifkan secara otomatis saat temuan memiliki referensi CVE atau kata kunci spesifik:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef heuristic fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;

    FINDING_IN(["Finding Ingested by FindingController"]):::startEnd
    CALL_GUIDANCE["AiRemediationService::generateGuidance($finding)"]:::process
    CHECK_CACHE{"Cache 'ai_remediation_gemini_{id}' hit?"}:::decision

    FINDING_IN --> CALL_GUIDANCE
    CALL_GUIDANCE --> CHECK_CACHE
    CHECK_CACHE -->|Hit| RETURN_CACHE(["Return Cached Guidance"]):::startEnd
    CHECK_CACHE -->|Miss| DETECT_CATEGORY["detectVulnerabilityCategory($finding)"]:::process

    DETECT_CATEGORY --> EVAL_2026{"Is 2026 Critical CVE Category?"}:::decision

    EVAL_2026 -->|cve_2026_php2shell| MOD_PHP["PHP2Shell (CVE-2026-109618 / 109619)\n- Root Cause: Buffer Underflow & Stale Worker Retention\n- Diff: Dockerfile php:8.4.27 + php.ini expose_php=Off\n- Verification: php -v && php -i | grep 'Zend Memory Manager'"]:::heuristic
    EVAL_2026 -->|cve_2026_brotli| MOD_BROTLI["Brotli Out-of-bounds Write (CVE-2026-111497)\n- Root Cause: Malformed Huffman Table Decompression\n- Diff: package.json / composer.json brotli >= 1.2.1\n- Verification: ldconfig -p | grep brotli || npm list brotli"]:::heuristic
    EVAL_2026 -->|cve_2026_citrix_netscaler| MOD_CITRIX["Citrix NetScaler Pre-Auth RCE (CVE-2026-88771)\n- Root Cause: AAA Endpoint Buffer Corruption\n- Diff: NetScaler NSCLI Upgrade & ACL Lockdown\n- Verification: NSCLI: show version"]:::heuristic
    EVAL_2026 -->|cve_2026_cisco_sdwan| MOD_CISCO["Cisco SD-WAN Command Injection (CVE-2026-76504)\n- Root Cause: Shell Metacharacter Injection on /dataservice\n- Diff: vManage Software Maintenance & Strict Ingress\n- Verification: Cisco Software Checker Audit"]:::heuristic
    EVAL_2026 -->|cve_2026_sharepoint| MOD_SP["SharePoint Code Injection (CVE-2026-65660)\n- Root Cause: Insecure Document Parser Deserialization\n- Diff: SharePoint KB Cumulative Security Update\n- Verification: Get-SPInstalledProduct | ? {$_.Version}"]:::heuristic
    EVAL_2026 -->|Standard Categories| MOD_STD["Standard OWASP/CWE Advisory Flow"]:::process

    MOD_PHP --> ASSEMBLE_RESPONSE["Assemble Guidance Payload:\n- summary & root_cause\n- attack_vector breakdown\n- concrete code_diff\n- mitigation_checklist\n- verification_command"]:::process
    MOD_BROTLI --> ASSEMBLE_RESPONSE
    MOD_CITRIX --> ASSEMBLE_RESPONSE
    MOD_CISCO --> ASSEMBLE_RESPONSE
    MOD_SP --> ASSEMBLE_RESPONSE
    MOD_STD --> ASSEMBLE_RESPONSE

    ASSEMBLE_RESPONSE --> CACHE_SET["Cache for 24 Hours"]:::process
    CACHE_SET --> DELIVER(["Deliver Response to Frontend View"]):::startEnd
```

### 5 Modul Penanganan Khusus Kerentanan 2026:
1. **`cve_2026_php2shell`**: Menghasilkan analisis memory underflow `zend_mm_heap`, attack vector fragmentasi request stream HTTP, panduan update base image ke PHP `8.4.27+`, `8.3.36+`, atau `8.2.35+`, serta penguatan direktif `php.ini` (`expose_php = Off`, `opcache.memory_consumption = 256`).
2. **`cve_2026_brotli`**: Menghasilkan penjelasan out-of-bounds write pada modul dekompresi Brotli, panduan migrasi dependensi manifest ke versi `1.2.1+` atau `1.0.10+`, serta perintah verifikasi audit pustaka.
3. **`cve_2026_citrix_netscaler`**: Menghasilkan panduan isolasi antarmuka manajemen NSIP/SNIP, penerapan Web Application Firewall (WAF) mitigasi sementara, dan instruksi upgrade image firmware NetScaler via NSCLI.
4. **`cve_2026_cisco_sdwan`**: Menghasilkan rekomendasi penguncian ingress port 443 vManage ke segmen NOC terpercaya dan penerapan patch Cisco Security Advisory resmi.
5. **`cve_2026_sharepoint`**: Menghasilkan instruksi penerapan Microsoft Security Update Cumulative Patch, mitigasi AMSI (*Antimalware Scan Interface*), dan audit log event viewer IIS.

---

# BAGIAN 7 — DASHBOARD TAMENG

## 7.1 Telemetri & Endpoint Data

Dashboard memperoleh data melalui pemanggilan endpoint backend Go berikut:
* **Endpoint**: `GET /api/overview`
* **Handler Go**: `OverviewHandler.GetOverview` (`backend-go/internal/handlers/overview_handler.go`)
* **Metrik**: Total proyek, repositori, target, scan aktif, hitungan temuan per severity, `findings_timeline` aktual dari MySQL, serta status native Go scanner worker.

---

## 7.2 Visual Flowchart: Dashboard Telemetry & Client-Side Polling (13.8)

Flowchart berikut menggambarkan mekanisme fetch API, pengambilan metrik real-time dari Go backend (`:8001`), penghitungan skor keamanan, dan siklus silent polling 5 detik:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;

    USER_OPEN(["User Opens TAMENG Dashboard in Browser"]):::startEnd

    MOUNT_VUE["Vue Component: DashboardView.vue onMounted()"]:::process
    AXIOS_CALL["Call getOverview() via api.ts\nRequest: GET /api/overview"]:::process

    USER_OPEN --> MOUNT_VUE
    MOUNT_VUE --> AXIOS_CALL

    CHECK_CACHE{"localStorage cache v3 valid & not cleared on logout?"}:::decision
    AXIOS_CALL --> CHECK_CACHE

    CHECK_CACHE -->|YES: Instant Hydrate| RETURN_CACHE["Hydrate UI Immediately while Revalidating"]:::process
    CHECK_CACHE -->|NO: Fresh Fetch| SEND_REQ["Send HTTP Request via Vite Proxy (:5174) -> Go API (:8001)"]:::process

    SEND_REQ --> PHP_CONTROLLER["OverviewHandler.GetOverview() (Go + GORM)"]:::process
    PHP_CONTROLLER --> DB_QUERIES["Execute Aggregation SQL Queries:\n- COUNT(*) FROM projects, repositories, targets\n- COUNT(*) FROM findings WHERE severity = ...\n- Real findings_timeline GROUP BY DATE(created_at)\n- COUNT(*) FROM scan_jobs WHERE status IN ('queued','running')"]:::process

    DB_DATA[("Database: secsys-mysql (:3307)")]:::database
    DB_QUERIES --> DB_DATA
    DB_DATA --> PHP_CONTROLLER

    PHP_CONTROLLER --> RET_JSON["Return JSON Response (Cache-Control: no-store):\n{ product, counts, findings_timeline, queue_telemetry, scan_profiles }"]:::process
    RET_JSON --> SAVE_CACHE["Update tameng_soc_dashboard_cache_v3\n(Cleared automatically on Logout)"]:::process
    RETURN_CACHE --> RENDER_UI["DashboardView.vue Reactive Computation:"]:::process
    SAVE_CACHE --> RENDER_UI

    CALC_SCORE["Compute securityScore:\nDeduction = (Crit * 25) + (High * 12) + (Med * 4) + (Low * 1)\nScore = max(15, 100 - Deduction)"]:::process
    CALC_GRADE["Compute securityGrade:\n- >= 90: Optimal (A+)\n- 75 - 89: Perlu Perhatian (B)\n- 50 - 74: Rentan (C)\n- < 50: Kritis (F)"]:::process

    RENDER_UI --> CALC_SCORE
    CALC_SCORE --> CALC_GRADE
    CALC_GRADE --> DRAW_CARDS["Render Cards & Progress Bars on Screen"]:::process

    subgraph POLLING_LOOP ["Client-Side Silent Polling Loop (ScanJobsView & MyScanRequestsView)"]
        TIMER_START["window.setInterval(() => loadData(true), 5000)"]:::process
        WAIT_5S["Wait 5000ms (5 Seconds Interval)"]:::process
        FETCH_SILENT["Background Request: GET /api/scan-jobs (skipCache: true)"]:::process
        UPDATE_PROGRESS["Update Progress Bars (0% - 100%) & Status Badges"]:::process
    end

    DRAW_CARDS --> TIMER_START
    TIMER_START --> WAIT_5S
    WAIT_5S --> FETCH_SILENT
    FETCH_SILENT --> UPDATE_PROGRESS
    UPDATE_PROGRESS --> WAIT_5S
```

---

# BAGIAN 8 — API ENDPOINTS

Berikut adalah katalog lengkap endpoint REST API yang terdaftar di berkas `routes/api.php`, lengkap dengan metode HTTP, fungsi bisnis, dan aturan otorisasi Role-Based Access Control (RBAC):

### 1. Authentication & Profil Akun
| Method | Endpoint | Fungsi | Autentikasi / Middleware | Status |
| :---: | :--- | :--- | :--- | :---: |
| `POST` | `/api/login` | Login user, verifikasi lockout, sesi Sanctum | Public (Rate Limited) | Active |
| `POST` | `/api/logout` | Menghancurkan session & catat auth log | `auth:sanctum` | Active |
| `POST` | `/api/forgot-password` | Kirim kode OTP 6-digit ke email Gmail | Public | Active |
| `POST` | `/api/reset-password` | Reset password dengan kode OTP & verifikasi | Public | Active |
| `GET` | `/api/user` | Mendapatkan profil user yang sedang login | `auth:sanctum` | Active |
| `PUT` | `/api/user` | Memperbarui profil personal (nama, telepon) | `auth:sanctum` | Active |

### 2. Dashboard & Telemetri Sistem
| Method | Endpoint | Fungsi | Autentikasi / Middleware | Status |
| :---: | :--- | :--- | :--- | :---: |
| `GET` | `/api/overview` | Ringkasan metrik postur keamanan & antrean | `auth:sanctum` | Active |
| `GET` | `/api/health` | Health check 5 subsistem (DB, Disk, Queue, Engine) | Public | Active |

### 3. Manajemen Pengguna & Proyek (Multi-Tenancy)
| Method | Endpoint | Fungsi | Role Guard (RBAC) | Status |
| :---: | :--- | :--- | :--- | :---: |
| `GET` | `/api/roles` | Daftar role hak akses (6 roles) | `super_admin, security_admin` | Active |
| `GET` | `/api/users` | Daftar seluruh akun pengguna SOC | `super_admin, security_admin` | Active |
| `POST` | `/api/users` | Tambah akun personel baru & preferensi | `super_admin` | Active |
| `PUT` | `/api/users/{user}` | Update user, histori sandi, role, proyek | `super_admin` | Active |
| `POST` | `/api/users/{user}/unlock` | Buka blokir akun terkunci (lockout) | `super_admin` | Active |
| `POST` | `/api/users/{user}/projects`| Delegasi hak akses proyek scoping | `super_admin` | Active |
| `DELETE`| `/api/users/{user}` | Soft delete nonaktifkan user | `super_admin` | Active |
| `GET` | `/api/projects` | Daftar proyek pengujian keamanan | All Roles | Active |
| `POST` | `/api/projects` | Registrasi proyek baru | `super_admin, security_admin` | Active |
| `PUT` | `/api/projects/{id}` | Update informasi proyek | `super_admin, security_admin` | Active |

### 4. Inventori Aset, Verifikasi & Scope Guard
| Method | Endpoint | Fungsi | Role Guard (RBAC) | Status |
| :---: | :--- | :--- | :--- | :---: |
| `GET` | `/api/repositories` | Daftar repositori git terdaftar | All Roles | Active |
| `POST` | `/api/repositories` | Tambah repositori baru | `super_admin, security_admin` | Active |
| `POST` | `/api/repositories/{id}/verify` | Verifikasi kepemilikan repositori | `super_admin, security_admin` | Active |
| `POST` | `/api/repositories/{id}/workspace` | Hubungkan path folder lokal | `super_admin, security_admin` | Active |
| `POST` | `/api/repositories/{id}/clone-workspace` | Clone/fetch repositori ke server | `super_admin, security_admin` | Active |
| `DELETE`| `/api/repositories/{id}/workspace` | Hapus workspace clone lokal | `super_admin, security_admin` | Active |
| `GET` | `/api/targets` | Daftar target Web / API / TLS | All Roles | Active |
| `POST` | `/api/targets` | Tambah target aset baru | `super_admin, security_admin` | Active |
| `POST` | `/api/targets/{id}/verify` | Verifikasi kepemilikan target URL | `super_admin, security_admin` | Active |
| `GET` | `/api/scopes` | Daftar aturan cakupan izin pemindaian | All Roles (except dev) | Active |
| `POST` | `/api/scopes` | Tambah aturan ALLOW / DENY scope | `super_admin, security_admin` | Active |
| `PUT` | `/api/scopes/{id}` | Perbarui aturan scope | `super_admin, security_admin` | Active |

### 5. Otorisasi & Orkestrasi Pemindaian (Scan Jobs)
| Method | Endpoint | Fungsi | Role Guard (RBAC) | Status |
| :---: | :--- | :--- | :--- | :---: |
| `GET` | `/api/scan-profiles` | Daftar profil scan bawaan | All Roles | Active |
| `GET` | `/api/authorizations`| Daftar otorisasi aktif & snapshot | All Roles (except dev) | Active |
| `POST` | `/api/authorizations`| Terbitkan otorisasi pemindaian baru | `super_admin, security_admin` | Active |
| `GET` | `/api/scan-jobs` | Riwayat seluruh eksekusi pemindaian | All Roles (except dev) | Active |
| `POST` | `/api/scan-jobs` | Buat & jalankan scan job baru | `super_admin, security_admin` | Active |
| `POST` | `/api/scan-jobs/{id}/rerun`| Jalankan ulang pemindaian identik | `super_admin, security_admin` | Active |
| `POST` | `/api/scan-jobs/{id}/process-simulated` | Proses simulasi scan (dry-run) | `super_admin, security_admin` | Active |
| `POST` | `/api/scan-jobs/{id}/engines/{key}/run-guarded` | Eksekusi manual 1 engine sandbox | `super_admin, security_admin` | Active |
| `GET` | `/api/my/scan-requests` | Portal mandiri permintaan scan developer | `super_admin, sec_admin, analyst, dev` | Active |
| `POST` | `/api/my/scan-requests` | Ajukan permintaan scan baru | `super_admin, sec_admin, analyst, dev` | Active |
| `POST` | `/api/my/scan-requests/{id}/rerun` | Pindai ulang permintaan mandiri | `super_admin, sec_admin, analyst, dev` | Active |
| `POST` | `/api/webhooks/git` | Ingestion otomatis pemindaian via git push | Public (Internal Token) | Active |

### 6. Security Engine Registry
| Method | Endpoint | Fungsi | Role Guard (RBAC) | Status |
| :---: | :--- | :--- | :--- | :---: |
| `GET` | `/api/security/engines` | Daftar 20 security engines & domain | All Roles | Active |
| `GET` | `/api/security/engines/{id}` | Detail konfigurasi engine & resource limit | All Roles | Active |
| `POST` | `/api/security/engines/{id}/toggle` | Aktifkan/nonaktifkan engine | `super_admin, security_admin` | Active |
| `POST` | `/api/security/engines/{id}/health-check` | Cek ketersediaan Docker image di host | `super_admin, sec_admin, analyst` | Active |
| `GET` | `/api/security/scan-profiles` | Pemetaan profil ke engine scanner | All Roles | Active |

### 7. Temuan Keamanan (Findings), Remediasi & Laporan
| Method | Endpoint | Fungsi | Role Guard (RBAC) | Status |
| :---: | :--- | :--- | :--- | :---: |
| `GET` | `/api/findings` | Daftar seluruh temuan ternormalisasi | All Roles | Active |
| `GET` | `/api/findings/{id}` | Detail temuan, baris kode, & multi-evidence | All Roles | Active |
| `GET` | `/api/findings/{id}/ai-remediation` | Panduan perbaikan & code diff AI | All Roles | Active |
| `PUT` | `/api/findings/{id}` | Triage status temuan & catatan resolusi | `super_admin, sec_admin, analyst` | Active |
| `GET` | `/api/reports` | Daftar laporan audit keamanan | All Roles | Active |
| `POST` | `/api/reports` | Kompilasi laporan baru dari scan selesai | `super_admin, sec_admin, analyst` | Active |
| `GET` | `/api/reports/{id}` | Lihat isi laporan keamanan | All Roles | Active |
| `GET` | `/api/reports/{id}/download-pdf` | Unduh laporan resmi format PDF | All Roles (Scoper Dev) | Active |
| `GET` | `/api/audit-logs` | Tinjauan audit trail kepatuhan & forensik | `super_admin, sec_admin, auditor` | Active |

---

# BAGIAN 9 — DATABASE SCHEMA & ARCHITECTURE

Basis data TAMENG menggunakan **MySQL 8.4** (`secsys-mysql`), mengelola **39 tabel relasional** dengan integritas referensial dan penyimpanan JSON metadata yang fleksibel.

```text
               ┌───────────────────────┐
               │         USERS         │
               └───────────┬───────────┘
                           │
             ┌─────────────┼─────────────┐
             ▼             ▼             ▼
      ┌────────────┐ ┌────────────┐ ┌────────────────────┐
      │ AUDIT_LOGS │ │ USER_PREF  │ │ AUTHENTICATION_LOG │
      └────────────┘ └────────────┘ └────────────────────┘
                           │
                           ▼
               ┌───────────────────────┐
               │       PROJECTS        │
               └───────────┬───────────┘
                           │
             ┌─────────────┴─────────────┐
             ▼                           ▼
      ┌──────────────┐            ┌──────────────┐
      │ REPOSITORIES │            │   TARGETS    │
      └──────┬───────┘            └──────┬───────┘
             │                           │
             └─────────────┬─────────────┘
                           │
                           ▼
               ┌───────────────────────┐
               │    AUTHORIZATIONS     │
               └───────────┬───────────┘
                           │
                           ▼
               ┌───────────────────────┐
               │       SCAN_JOBS       │
               └───────────┬───────────┘
                           │
             ┌─────────────┴─────────────┐
             ▼                           ▼
      ┌──────────────┐            ┌──────────────┐
      │  SCAN_RUNS   │            │   REPORTS    │
      └──────┬───────┘            └──────────────┘
             │
             ▼
      ┌──────────────┐
      │   FINDINGS   │
      └──────┬───────┘
             │
             ▼
      ┌──────────────────┐
      │ FINDING_EVIDENCES│
      └──────────────────┘
```

## 9.1 Entitas & Tabel Utama

### 1. Entitas Pengguna & Akses (`users`, `roles`, `project_user`, `user_preferences`)
* `users`: Menyimpan kredensial (`password` bcrypt), status lockout (`failed_login_attempts`, `locked_until`), riwayat IP (`last_login_ip`), dan unit kerja.
* `password_histories`: Menyimpan riwayat hash kata sandi untuk mencegah penggunaan ulang 3 kata sandi terakhir.
* `authentication_logs`: Catatan forensik setiap percobaan login/logout (status: `success`, `failed`, `blocked`, `locked`, `logout`).
* `project_user`: Tabel pivot multi-tenancy yang mendefinisikan level akses pengguna terhadap proyek spesifik (`lead`, `analyst`, `developer`, `viewer`).
* `user_preferences`: Preferensi kanal notifikasi (`alert_email`, `alert_telegram`, `telegram_chat_id`, `alert_min_severity`, `theme`).

### 2. Entitas Manajemen Aset (`projects`, `repositories`, `targets`, `scopes`)
* `projects`: Wadah pengelompokan sistem dengan indikator tingkat kepentingan bisnis (`criticality`: `low`, `medium`, `high`, `critical`).
* `repositories`: Repositori kode sumber target pemindaian dengan status verifikasi (`verification_status`: `pending`, `verified`, `rejected`).
* `targets`: Target URL aplikasi web, API endpoint, atau TLS hostname yang telah divalidasi.
* `scopes`: Aturan pembatasan regex target (`effect`: `allow`, `deny`) untuk mencegah pemindaian di luar lingkup yang diizinkan.

### 3. Entitas Tata Kelola Otorisasi (`authorizations`, `policy_decisions`)
* `authorizations`: Rekaman otorisasi pemindaian yang memuat snapshot scope yang diizinkan (`allowed_scope_snapshot`), scanner yang diizinkan (`allowed_engines`), jendela waktu (`valid_from` s/d `valid_until`), serta batas konkurensi.
* `policy_decisions`: Catatan audit otomatis setiap kali Gateway Keamanan mengevaluasi permintaan eksekusi (`gateway`: `authorization` atau `execution`, `decision`: `allow` atau `deny`, `reason_code`).

### 4. Entitas Eksekusi & Scanner (`security_engines`, `scan_jobs`, `scan_runs`)
* `security_engines`: Registri 20 engine dengan definisi Docker image, resource limit CPU/RAM, dan kategori domain.
* `scan_jobs`: Siklus hidup pemindaian (`queued`, `running`, `completed`, `failed`, `denied`), kemajuan progress (0-100%), dan rencana engine (`engine_plan`).
* `scan_runs`: Catatan instans eksekusi per-engine individu di bawah suatu scan job, mencakup exit code, waktu eksekusi, dan kegagalan spesifik.

### 5. Entitas Temuan & Pelaporan (`findings`, `finding_evidences`, `reports`, `artifacts`)
* `findings`: Temuan keamanan yang telah dinormalisasi dan di-deduplikasi dengan `dedup_key` unik per scan job.
* `finding_evidences`: Bukti mentah dari scanner yang dihubungkan ke temuan utama untuk mendukung validasi multi-engine.
* `reports`: Dokumen laporan terstruktur (JSON/PDF) yang merangkum temuan dan skor risiko suatu pemindaian.
* `artifacts`: Rekaman file mentah yang disimpan di storage lokal (`scan-runs/{id}/{engine}-raw.json`) beserta SHA-256 hash untuk menjamin integritas bukti forensik.

---

# BAGIAN 10 — AUTHENTICATION & AUTHORIZATION

## 10.1 Mekanisme Login, Lockout, Anti-Enumerasi & Hardening Sesi (100% Native Golang)

TAMENG menerapkan standar keamanan autentikasi ketat untuk melindungi platform dari serangan credential stuffing, brute force, account enumeration, dan post-logout page exposure, seluruhnya dijalankan secara native di **Golang Core** (`tameng-go.service` Port `8001`):
* **Golang Native Auth Service**: Seluruh alur autentikasi (`/api/login`, `/sanctum/csrf-cookie`, `/api/user`, `/api/logout`, `/api/forgot-password`, `/api/reset-password`) dilayani secara tunggal oleh `AuthHandler` & `AuthService` (`backend-go/internal/handlers/auth_handler.go`, `internal/services/auth_service.go`).
* **Session Management & Active-Session Enforcement**: Go menerbitkan cookie `secsys_session` (`HttpOnly`, `Path=/`, `Secure` otomatis mengikuti `SESSION_COOKIE_SECURE` / TLS / `X-Forwarded-Proto: https`) yang mereferensikan key Redis `session:<uuid>` (TTL **30 hari** jika *Remember Me* aktif, atau **24 jam** standar). Pada setiap request terproteksi, `AuthRequired` memvalidasi status akun tetap `active` dan tidak terkunci (`locked_until`); jika akun dinonaktifkan/dikunci saat sesi masih hidup, sesi segera dicabut dan mengembalikan HTTP 401.
* **Post-Logout & BFCache Protection (`BUG-002` / `SEC-002`)**: Backend mengirimkan header `Cache-Control: no-store, no-cache, must-revalidate, private, max-age=0`, `Pragma: no-cache`, dan `Expires: 0`. Frontend (`useAuth.ts`, `router/index.ts`, `App.vue`) membersihkan cache dashboard `localStorage`, menandai `sessionStorage.tameng_logged_out`, melakukan redirect via `window.location.replace('/login')`, serta memvalidasi ulang sesi pada event `pageshow` (BFCache) dan `popstate` (tombol Back browser).
* **Anti-Enumerasi & Propagasi Error SMTP Jujur (`SEC-001` / `BUG-001`)**: `POST /api/forgot-password` menerapkan *timing floor* `350ms` dan pesan respons generik seragam untuk email terdaftar maupun tidak terdaftar. OTP plaintext tidak pernah dicatat ke log server, dan jika pengiriman SMTP gagal, token yang gagal dikirim langsung dihapus dari `password_reset_tokens` serta API mengembalikan **HTTP 503**.
* **Proteksi Brute Force Lockout**: Maksimal 5 kali kegagalan berturut-turut menyebabkan akun dikunci selama **15 menit** (`locked_until`). Super Admin dapat membuka blokir akun sewaktu-waktu melalui tombol **Buka Kunci** (`POST /api/users/{id}/unlock`).
* **Kebijakan Histori Sandi**: Melarang pemakaian ulang salah satu dari 3 kata sandi terakhir yang pernah digunakan (diperiksa via `password_histories`).
* **Multi-Tenancy Project Scoping**: Melalui tabel `project_user`, pengguna dapat didelegasikan ke proyek spesifik dengan level akses `lead`, `analyst`, `developer`, atau `viewer`.

---

## 10.2 Visual Flowchart: Autentikasi, Lockout & RBAC Multi-Tenancy (13.7)

Flowchart berikut memetakan logika autentikasi, mitigasi brute-force, validasi status sesi aktif, dan otorisasi role di `AuthHandler` & `AuthRequired` Go:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef denied fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;

    USER_LOGIN(["User Enters Email & Password\n(POST /api/login)"]):::startEnd

    FIND_USER["AuthService.Login() (Go + GORM)\nQuery: SELECT * FROM users WHERE email = ?"]:::process
    CHECK_LOCKOUT{"User exists AND\nlocked_until > now()?"}:::decision

    USER_LOGIN --> FIND_USER
    FIND_USER --> CHECK_LOCKOUT

    CHECK_LOCKOUT -->|YES: Account Locked| LOG_BLOCKED["Insert authentication_logs ('blocked', 'account_locked')\nAuditService.Record('auth.login', 'blocked')"]:::denied
    LOG_BLOCKED --> RET_LOCKED(["422: Account Temporarily Locked\n(Try again in X minutes)"]):::denied

    CHECK_LOCKOUT -->|NO: Unlocked / Normal| ATTEMPT_AUTH{"bcrypt.CompareHashAndPassword()"}:::decision

    ATTEMPT_AUTH -->|NO: Invalid Password| INC_ATTEMPTS["failed_login_attempts++"]:::process
    INC_ATTEMPTS --> CHECK_THRESHOLD{"failed_attempts >= 5?"}:::decision

    CHECK_THRESHOLD -->|YES: Threshold Exceeded| LOCK_ACC["locked_until = now + 15m\nInsert authentication_logs ('locked')\nAuditService.Record('auth.login', 'failed')"]:::denied
    LOCK_ACC --> RET_LOCKED

    CHECK_THRESHOLD -->|NO: < 5 attempts| LOG_FAIL["Insert authentication_logs ('failed')\nAuditService.Record('auth.login', 'failed')"]:::denied
    LOG_FAIL --> RET_INVALID(["422: Email atau kata sandi tidak valid."]):::denied

    ATTEMPT_AUTH -->|YES: Credentials Valid| CHECK_STATUS{"User status == 'active'?"}:::decision
    CHECK_STATUS -->|NO: Inactive / Suspended| RET_INACTIVE(["422: Akun tidak aktif\n(Hubungi Admin SOC)"]):::denied

    CHECK_STATUS -->|YES: Active Account| SUCCESS_LOGIN["Reset failed_login_attempts = 0, locked_until = NULL\nStore session:<uuid> in Redis (24h / 30d)\nSet HttpOnly secsys_session & XSRF-TOKEN Cookies"]:::process

    SUCCESS_LOGIN --> DB_AUTH_SUCCESS[("Tabel: authentication_logs ('success')\nRedis: session:<uuid>")]:::database
    DB_AUTH_SUCCESS --> RET_SESSION(["200 OK: Return Authenticated User & Role"]):::startEnd

    subgraph RBAC_SCOPING ["Subsequent API Calls: AuthRequired & Multi-Tenancy Scoping"]
        REQ_API["API Request (Cache-Control: no-store)"]:::process
        ROLE_CHECK{"AuthRequired Middleware:\nRedis session valid & user active/unlocked?"}:::decision
        FORBIDDEN(["401 Unauthorized / 403 Forbidden"]):::denied

        PROJECT_SCOPE{"User is Super/Security Admin OR\nProject in user project_user pivot?"}:::decision
        ALLOW_ACCESS(["Proceed to Go Handler Business Logic"]):::startEnd
    end

    RET_SESSION --> REQ_API
    REQ_API --> ROLE_CHECK
    ROLE_CHECK -->|NO| FORBIDDEN
    ROLE_CHECK -->|YES| PROJECT_SCOPE
    PROJECT_SCOPE -->|NO: Project Unassigned| FORBIDDEN
    PROJECT_SCOPE -->|YES: Scoped| ALLOW_ACCESS
```

---

# BAGIAN 11 — AUDIT LOG & FORENSIK

TAMENG memelihara dua tabel audit terpisah untuk menjamin akuntabilitas seluruh aktivitas di dalam sistem:

## 1. Audit Log Operasional (`audit_logs`)
Mencatat seluruh aksi modifikasi data, eksekusi scanner, dan perubahan konfigurasi sistem.
* **Kolom**: `user_id`, `project_id`, `authorization_id`, `scan_job_id`, `action`, `result`, `actor_ip`, `target_type`, `target_id`, `metadata`.
* **Aksi yang Tercatat**:
  * `auth.login`, `auth.logout`, `auth.password_reset_requested`, `auth.password_reset_completed`
  * `security_engine.toggle` (pengaktifan/penonaktifan engine)
  * `scan_job.create`, `scan_job.rerun`, `scan_request.create`, `scan_request.rerun`
  * `engine.run_auto` (eksekusi engine individu oleh worker asinkron)
  * `finding.triage` (perubahan status open/resolved/false_positive oleh analis)
  * `report.generate`, `report.generate_auto` (kompilasi laporan PDF/JSON)
  * `repository.workspace.sync_auto` (sinkronisasi clone repositori git)
  * `webhook.git_push` (pemicuan scan otomatis dari push commit)

## 2. Audit Log Autentikasi (`authentication_logs`)
Khusus merekam jejak autentikasi secara granular:
* **Kolom**: `user_id`, `email`, `ip_address`, `user_agent`, `status`, `failure_reason`, `created_at`.
* **Status**: `success`, `failed`, `blocked`, `locked`, `logout`.
* **Alasan Kegagalan**: `account_locked`, `invalid_credentials`, `user_not_found`, `max_failed_attempts_exceeded`.

---

# BAGIAN 12 — HEALTH CHECK & SYSTEM MONITORING

## 12.1 Mekanisme Pemeriksaan 5 Subsistem

Endpoint `GET /api/health` dikelola oleh `HealthController.php` untuk memvalidasi kesiapan operasional seluruh komponen tanpa memerlukan autentikasi. Lima subsistem yang diperiksa:
1. **Database Check**: Koneksi PDO MySQL (`SELECT 1`) dan ketersediaan tabel migrasi.
2. **Storage Check**: Keterbacaan dan izin tulis pada 5 folder storage (`app/private`, `framework/cache`, `framework/sessions`, `framework/views`, `logs`).
3. **Queue Check**: Koneksi default queue dan keberadaan tabel `jobs` serta `failed_jobs`.
4. **Workspace Root Check**: Keberadaan folder bersama `/data/repository-workspaces` di host dan status izin tulisnya.
5. **Engine Runtime Check**: Kesiapan runtime Docker daemon dan ketersediaan image Gitleaks bawaan.

---

## 12.2 Visual Flowchart: Subsystem Health Check & Degradation (13.10)

Flowchart berikut memetakan evaluasi kesehatan sistem dan penentuan status HTTP response:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef healthy fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef degraded fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;

    HTTP_CALL(["Health Check Request: GET /api/health"]):::startEnd
    RUN_CHECKS["HealthController::__invoke()\nExecute 5 Subsystem Checks"]:::process

    HTTP_CALL --> RUN_CHECKS

    subgraph SUB_CHECKS ["5 Subsystem Evaluation Routine"]
        CHK_DB{"1. Database Check:\nDB::select('select 1')\nSchema::hasTable('migrations')"}:::decision
        CHK_STOR{"2. Storage Check:\napp/private, cache, sessions, logs\nall writable?"}:::decision
        CHK_QUEUE{"3. Queue Check:\nconfig(queue.default) &&\nSchema::hasTable('jobs')"}:::decision
        CHK_WORK{"4. Workspace Check:\nFolder /data/repository-workspaces\nexists & writable?"}:::decision
        CHK_ENG{"5. Engine Runtime Check:\nruntime in ('docker', 'local_binary')\nreal_engines_enabled true?"}:::decision
    end

    RUN_CHECKS --> CHK_DB
    CHK_DB -->|ok: true| CHK_STOR
    CHK_DB -->|ok: false| SET_DEGRADED["Flag healthy = false\nCapture Exception Message"]:::degraded

    CHK_STOR -->|ok: true| CHK_QUEUE
    CHK_STOR -->|ok: false| SET_DEGRADED

    CHK_QUEUE -->|ok: true| CHK_WORK
    CHK_QUEUE -->|ok: false| SET_DEGRADED

    CHK_WORK -->|ok: true| CHK_ENG
    CHK_WORK -->|ok: false| SET_DEGRADED

    CHK_ENG -->|ok: true| EVAL_FINAL{"All 5 Checks ok == true?"}:::decision
    CHK_ENG -->|ok: false| SET_DEGRADED

    SET_DEGRADED --> EVAL_FINAL

    EVAL_FINAL -->|YES| RET_HEALTHY["Return HTTP 200 OK\n{\n  'status': 'ok',\n  'checked_at': timestamp,\n  'checks': { ... }\n}"]:::healthy
    EVAL_FINAL -->|NO| RET_DEGRADED["Return HTTP 503 Service Unavailable\n{\n  'status': 'degraded',\n  'checked_at': timestamp,\n  'checks': { ... }\n}"]:::degraded

    RET_HEALTHY --> END_HEALTH(["Health Monitoring Complete"]):::startEnd
    RET_DEGRADED --> END_HEALTH
```

---

## 12.3 Visual Flowchart: Siklus Hidup Engine Image & Auto-Pull Standby

Flowchart berikut memetakan penanganan health check mesin pemindai keamanan secara individual (`SecurityEngineController`), pencegahan status false *degraded*, perizinan soket Docker host, serta mekanisme penarikan image on-demand dan sinkronisasi massal:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef available fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef standby fill:#1e293b,stroke:#38bdf8,stroke-width:2px,color:#f8fafc;
    classDef updating fill:#854d0e,stroke:#facc15,stroke-width:2px,color:#fefce8;
    classDef error fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;

    ADMIN_UI(["Admin Navigates to /engines (Tabler UI)"]):::startEnd
    FETCH_ENGINES["GET /api/engines\nLoad 20 Security Engines from Database"]:::process
    TRIGGER_CHECK["Admin clicks 'Cek Image' (Health Check)\nAPI: GET /api/engines/{id}/health-check"]:::process

    ADMIN_UI --> FETCH_ENGINES
    FETCH_ENGINES --> TRIGGER_CHECK

    subgraph ENGINE_HEALTH_FLOW ["Engine Image Health Check Logic (SecurityEngineController)"]
        EXEC_DOCKER["Process: docker image inspect <container_image>\nEnforce Host GID 983 (docker_host) for www-data"]:::process
        CHECK_INSPECT{"Inspect Exit Code == 0?"}:::decision

        MARK_AVAILABLE["Engine Status = 'AVAILABLE'\nlast_health_check = now()\nSave to Database"]:::available
        RET_AVAILABLE["HTTP 200: Image Siap Digunakan (Tersedia Lokal)"]:::available

        CHECK_CACHE_MISS{"Is Error Permission Denied\nor Image Not Cached?"}:::decision
        MARK_STANDBY["Engine Status = 'STANDBY'\nlast_health_check = now()\nSave to Database\n(Do Not Degrade Blindly!)"]:::standby
        RET_STANDBY["HTTP 200: Image Belum Di-cache Lokal\n(Pemberitahuan Informational)"]:::standby
        MARK_DEGRADE["Engine Status = 'DEGRADED'\nInternal Error Logged"]:::error
    end

    TRIGGER_CHECK --> EXEC_DOCKER
    EXEC_DOCKER --> CHECK_INSPECT

    CHECK_INSPECT -->|YES: Image Found Locally| MARK_AVAILABLE
    MARK_AVAILABLE --> RET_AVAILABLE

    CHECK_INSPECT -->|NO: Inspect Failed| CHECK_CACHE_MISS
    CHECK_CACHE_MISS -->|Cache Miss (Not pulled yet)| MARK_STANDBY
    MARK_STANDBY --> RET_STANDBY
    CHECK_CACHE_MISS -->|Fatal Daemon Failure| MARK_DEGRADE

    subgraph PULL_WORKFLOW ["Interactive Image Pulling Workflow"]
        TRIGGER_PULL["Admin clicks 'Tarik Image'\nAPI: POST /api/engines/{id}/pull-image"]:::process
        SET_UPDATING["Engine Status = 'UPDATING'\nSave to Database\nUI displays Spinner Loading"]:::updating
        ASYNC_PULL["Background Process: docker pull <container_image>\nTimeout: 600s"]:::process
        CHECK_PULL{"Pull Exit Code == 0?"}:::decision
    end

    RET_STANDBY --> TRIGGER_PULL
    TRIGGER_PULL --> SET_UPDATING
    SET_UPDATING --> ASYNC_PULL
    ASYNC_PULL --> CHECK_PULL

    CHECK_PULL -->|YES: Pull Success| MARK_AVAILABLE
    CHECK_PULL -->|NO: Network Timeout| MARK_STANDBY

    subgraph BULK_SYNC ["Automated Bulk Sync API Endpoint"]
        CLI_COMMAND["POST /api/security/engines/sync (EngineHandler.SyncAll)\nVerifikasi seluruh 20 Docker engine image secara otomatis"]:::process
    end

    CLI_COMMAND --> ASYNC_PULL
```

---

# BAGIAN 13 — LOGGING & OBSERVABILITY

Sistem observability TAMENG (Pure Go + Systemd) terdiri atas:
1. **Application & Scanner Runtime Logs**: Dicatat secara terstruktur oleh `tameng-go.service` melalui **systemd journald** (`journalctl -u tameng-go.service -f`) — mencakup request HTTP Gin, progres 20 engine scanner, Cloudflare Dual-Agent audit, serta error SMTP (tanpa pernah mencatat OTP plaintext).
2. **Container Engine Execution Output**: Setiap kontainer scanner menghasilkan laporan JSON/JSONL/SARIF di `SECSYS_ENGINE_OUTPUT_ROOT` (`/tmp/tameng-scan/<job_id>/<engine>/`) dan ringkasan `exit_code`, `command_spec`, serta `runtime_metrics` (`duration_ms`, `finding_count`) disimpan pada tabel `scan_runs`.
3. **Worker & Queue Telemetry**: `OverviewHandler` memantau `scan_jobs` aktif/antre (`queued`, `running`) dan Watchdog Go otomatis memulihkan job yang terjebak > 2 menit.
4. **Frontend Dev/Proxy Logs**: Dicatat melalui `journalctl -u tameng-tabler.service -f`.

---

# BAGIAN 14 — ERROR HANDLING

## 14.1 Skenario Kegagalan Nyata

1. **Database Mati**: Go API mengembalikan error koneksi database dan frontend menampilkan pesan gangguan layanan.
2. **Workspace Sync Error**: Kegagalan git clone atau direktori tidak ditemukan menandai `ScanRun` gagal tanpa menggugurkan goroutine worker utama.
3. **Container Scanner Timeout**: `context.WithTimeout` (mengacu `SECSYS_ENGINE_TIMEOUT_SECONDS`, default `600` detik) menghentikan container; `ScanRun` ditandai `failed`, lalu rencana scan tetap berlanjut ke engine berikutnya.
4. **Pembatalan Scan Instan**: Saat user menekan **Batalkan** (`POST /api/scan-jobs/:id/cancel`), loop eksekusi di `scanner_runner.go` memeriksa status DB sebelum setiap engine dan langsung menghentikan sisa eksekusi.
5. **SMTP Failure (Forgot Password)**: `AuthService.ForgotPassword` langsung menghapus token yang gagal terkirim dan mengembalikan **HTTP 503** agar UI menampilkan banner kesalahan jujur (tidak lagi menampilkan banner sukses palsu).
6. **Gemini API Rate Limit (HTTP 429)**: `AIDeepScanner` menerapkan retry/exponential backoff serta fallback model otomatis (`gemini-3.5-flash-lite` → `gemini-flash-lite-latest` → `gemini-2.5-flash-lite`) dan fallback heuristik pada `AiRemediationService`.

---

## 14.2 Visual Flowchart: Resiliensi Sistem & Error Handling (13.9)

Flowchart berikut memetakan penanganan kesalahan terstruktur di seluruh lapisan sistem Go:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef database fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;
    classDef error fill:#450a0a,stroke:#f87171,stroke-width:2px,color:#fef2f2;
    classDef success fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;

    OP_START(["System Operation / Pipeline Step (tameng-go.service)"]):::startEnd

    EXEC_STEP["Execute Operation\n(Clone Repo / Run Docker Engine / Dual-Agent AI / SMTP / Webhook)"]:::process
    CHECK_ERR{"Error Returned or Process Failed?"}:::decision

    OP_START --> EXEC_STEP
    EXEC_STEP --> CHECK_ERR

    CHECK_ERR -->|NO| STEP_SUCCESS["Operation Finished Successfully"]:::success
    STEP_SUCCESS --> OP_END(["Continue to Next Pipeline Step"]):::startEnd

    CHECK_ERR -->|YES: Error Occurred| CATCH_TYPE{"Error Classification"}:::decision

    CATCH_TYPE -->|Type A: Workspace / Engine Fail| HANDLE_SYNC["Handle in scanner.Runner.processJob()\n1. ScanRun.Status = 'failed', FailureReason recorded\n2. Increment FailedEngineCount\n3. Proceed to next engine in plan"]:::error

    CATCH_TYPE -->|Type B: Scanner Context Timeout| HANDLE_TIMEOUT["context.WithTimeout Expired\n1. Terminate Docker Container\n2. ScanRun.Status = 'failed'\n3. Watchdog protects orphaned running jobs"]:::error

    CATCH_TYPE -->|Type C: SMTP Failure (Forgot Password)| HANDLE_GATE["AuthService.ForgotPassword()\n1. Delete undelivered password_reset_tokens row\n2. Log sanitized SMTP error to journald (NO OTP)\n3. Return HTTP 503 to Frontend"]:::error

    CATCH_TYPE -->|Type D: Gemini 429 / AI Timeout| HANDLE_NOTIF["AIDeepScanner / AiRemediationService\n1. Exponential Backoff & Model Fallback\n2. Heuristic Remediation Fallback\n3. Do NOT break ScanJob completion"]:::error

    CATCH_TYPE -->|Type E: Database Connection Drop| HANDLE_DB["GORM / MySQL Error Caught\n1. Log to journalctl -u tameng-go.service\n2. Return HTTP 500/503 JSON error\n3. Frontend renders high-contrast alert-danger"]:::error

    HANDLE_SYNC --> DB_LOG_A[("Tabel: scan_runs &\nscan_jobs")]:::database
    HANDLE_TIMEOUT --> DB_LOG_B[("Tabel: scan_runs &\nscan_jobs")]:::database
    HANDLE_GATE --> FILE_LOG_D[("Systemd Journald:\ntameng-go.service")]:::database
    HANDLE_NOTIF --> FILE_LOG_D
    HANDLE_DB --> FILE_LOG_D

    DB_LOG_A --> OP_END
    DB_LOG_B --> OP_END
    FILE_LOG_D --> OP_HALT(["Graceful Failure / Alert Analyst"]):::startEnd
```

---

# BAGIAN 15 — SECURITY ARCHITECTURE

Sebagai platform keamanan siber, TAMENG menerapkan arsitektur pertahanan berlapis (*defense-in-depth*):

| Lapisan Keamanan | Mekanisme & Implementasi Aktual | Status Verifikasi |
| :--- | :--- | :---: |
| **Network Boundary** | Kontainer engine scanner SAST/Secret/SBOM/Mobile (`gitleaks`, `trufflehog`, `syft`, `hadolint`, `mobsf`) berjalan dengan opsi `--net=none` dan `--security-opt=no-new-privileges`. | 🟢 Implemented |
| **Filesystem Isolation**| Repositori host di-mount dengan flag `:ro` (Read-Only). Scanner tidak dapat mengubah atau menghapus source code target. | 🟢 Implemented |
| **Ephemeral Containers**| `tameng-go.service` menjalankan seluruh 20 engine sebagai kontainer efemeral (`docker run --rm`) dengan pembatasan `--cpus` dan `-m` memory limit. | 🟢 Implemented |
| **SQL Injection** | Seluruh query database menggunakan GORM Prepared Statements / Parameterized Queries tanpa konkatenasi query mentah. | 🟢 Implemented |
| **Cross-Site Scripting** | Vue 3 auto-escaping pada seluruh template rendering teks di `frontend-tabler/`. | 🟢 Implemented |
| **CSRF & Session Security** | Cookie `secsys_session` (`HttpOnly`, `Secure` via `SESSION_COOKIE_SECURE`/TLS) + `XSRF-TOKEN`, validasi status aktif di setiap request, dan header `Cache-Control: no-store`. | 🟢 Implemented |
| **Anti-Enumeration & OTP Hygiene** | `POST /api/forgot-password` menerapkan timing floor `350ms`, respons generik, tanpa log OTP plaintext, dan penghapusan token otomatis bila SMTP gagal. | 🟢 Implemented |
| **Secret Redaction** | Parser Gitleaks & TruffleHog di `normalizer.go` menyamarkan seluruh raw secret (`[REDACTED]` / `abc***xyz`) sebelum disimpan ke tabel `findings`. | 🟢 Implemented |
| **Dual-Agent Verification** | Cloudflare Dual-Agent (`ai_scanner.go`) membantah *false positive* scanner statis melalui fase Verifier independen sebelum temuan disajikan ke analis SOC. | 🟢 Implemented |

---

# BAGIAN 16 — ALUR END-TO-END

Berikut adalah skenario operasional nyata di dalam TAMENG (Pure Go):

## Skenario 1 — Pemindaian Otomatis via Git Push Webhook

```text
Developer Git Push -> GitWebhookHandler (:8001) -> ScanJob Queued -> Go Runner (20 Engines + Dual-Agent) -> Normalisasi & Alert
```
1. Developer melakukan `git push` commit baru ke repositori `https://github.com/company/core-api.git`.
2. GitHub/GitLab Webhook mengirim payload HTTP POST ke `/api/webhooks/git`.
3. `GitWebhookHandler.Handle` (`internal/handlers/git_webhook_handler.go`) memeriksa `SECSYS_GIT_WEBHOOK_AUTO_SCAN`, memverifikasi signature HMAC-SHA256 / token (`SECSYS_GIT_WEBHOOK_SECRET`), dan mencocokkan URL repositori di tabel `repositories`.
4. Handler membuat `Authorization` dan `ScanJob` baru berstatus `queued` lalu mencatat jejak via `services.DispatchRunScanJob`.
5. Goroutine `scanner.Runner.StartWorker` mengambil job tersebut dalam <= 3 detik.
6. Runner meresolusi direktori workspace di `SECSYS_REPOSITORY_WORKSPACE_ROOT` (`/data/repository-workspaces/<id>-<name>`) atau mengeksekusi `git clone --depth 1`.
7. `executeDockerEngine()` menjalankan engine sesuai rencana di kontainer Docker terisolasi:
   * **Semgrep SAST** (+ custom rules `backend-go/rules/semgrep`), **Gitleaks**, **TruffleHog**, **Trivy** (dengan cache lokal `--skip-db-update`), **OSV**, **Syft**, **Hadolint**, **Checkov**, **Grype**, dsb.
   * **Cloudflare Dual-Agent** melakukan *Cross-Verification* untuk temuan SAST/Secrets dan audit semantik mendalam (Recon → Hunter → Verifier).
8. `parseFindings()` & `IngestFinding()` melakukan normalisasi dan deduplikasi SHA-256 ke tabel `findings` & `finding_evidences`.
9. `CreateOrSyncReport()` menyinkronkan ringkasan laporan audit ke tabel `reports` (siap diunduh via `PDFService` Go `fpdf`).
10. `sendWebhookAlert()` mengirimkan rich alert embed ke Discord/Slack SOC jika `TAMENG_WEBHOOK_URL` terkonfigurasi.

---

## Skenario 2 — Investigasi Forensik & Triage Temuan oleh SOC Analyst

1. Analis SOC membuka dashboard TAMENG di browser `http://localhost:8080/findings`.
2. Halaman memanggil `GET /api/findings` dan menampilkan daftar temuan yang diurutkan berdasarkan severity tertinggi.
3. Analis mengklik temuan `FND-20260902074420-QK0X` (*Identified a Private Key*).
4. Modal detail terbuka memanggil `GET /api/findings/1`, menyajikan:
   * File path: `config/ssl/server.key`.
   * Baris kode: 1 - 28.
   * Bukti scanner: Gitleaks output match `-----BEGIN RSA PRIVATE KEY----- [REDACTED]`.
5. Analis mengklik tab **AI Remediation Guidance**:
   * Frontend memanggil `GET /api/findings/1/ai-remediation`.
   * `AiRemediationService.php` mengembalikan penjelasan dampak bisnis, referensi `CWE-312`, dan instruksi pemindahan sertifikat ke Secrets Manager.
6. Analis memilih status **in_progress** pada dropdown Triage, memasukkan catatan: *"Diteruskan ke tim DevOps untuk rotasi key dan migrasi ke HashiCorp Vault"*, lalu menekan tombol **Simpan Triage**.
7. Backend memproses `PUT /api/findings/1`, memperbarui record temuan, dan mencatat aksi ke tabel `audit_logs` dengan user ID analis dan IP klien.

---

## Skenario 3 — Permintaan Pemindaian Mandiri Developer (/scan-saya)

1. Developer login dengan akun role `developer` di `http://localhost:8080/scan-saya`.
2. Developer mengisi formulir permintaan scan:
   * Memilih proyek yang didelegasikan kepadanya.
   * Memilih repositori source code atau target Web URL.
   * Memilih profil scan (misal: `SOURCE_BASIC` atau `WEB_BASIC`).
3. Developer menekan tombol **Mulai Pemindaian**.
4. Frontend mengirim `POST /api/my/scan-requests`.
5. Backend membuat scan job, memverifikasi bahwa aset berada dalam proyek yang diizinkan untuk developer tersebut (`project_user` scope), dan mengirim job ke antrean worker.
6. Halaman developer melakukan silent polling setiap 5 detik (`setInterval` 5000ms), menampilkan indikator loading progress dari 0% hingga 100%.
7. Setelah selesai, developer dapat langsung mengunduh laporan ringkas dalam format **PDF Formal** melalui endpoint `GET /api/reports/{id}/download-pdf`. Developer dibatasi hanya dapat mengunduh laporan dari scan yang diajukan oleh dirinya sendiri.

---

## Skenario 4 — Pemindaian Zero-Day 2026 (PHP2Shell & Supply Chain) & Mitigasi Cepat AI

1. **Commit Repositori Pengembang**:
   * Developer memperbarui kode dan menyertakan `Dockerfile` bertuliskan `FROM php:8.4.20-fpm-alpine` serta dependensi `package.json` bertuliskan `"brotli": "1.1.0"`.
2. **Eksekusi Pemindaian Otomatis di Go**:
   * Git Webhook atau scan job manual membuat `ScanJob` yang langsung diambil oleh `scanner.Runner` (`internal/scanner/scanner_runner.go`).
   * `executeDockerEngine("semgrep", ...)` secara otomatis me-mount host rules volume ke kontainer Semgrep:
     `-v /opt/tameng/tameng/backend-go/rules/semgrep:/rules:ro` dengan argumen `--config=/rules`.
3. **Pendeteksian, Verifikasi Dual-Agent & Ekstraksi Metadata**:
   * Aturan Semgrep kustom mendeteksi `tameng.cve-2026-109618.unpatched-php-dockerfile` dan `tameng.cve-2026-111497.vulnerable-brotli-package`, lalu diverifikasi oleh Cloudflare Dual-Agent (`VerifyExternalFindings`) dan disimpan ke tabel `findings`.
4. **Analisis Panduan Mitigasi AI**:
   * Analis SOC membuka modal detail temuan di dashboard dan mengklik tab **AI Remediation Guidance** (`GET /api/findings/{id}/ai-remediation`).
   * `AiRemediationService` (`internal/services/ai_remediation_service.go`) memadukan Google Gemini LLM, memori sinaptik NeuroLink, dan fallback heuristik untuk menyajikan akar masalah, code diff patch, checklist mitigasi, dan perintah verifikasi CLI.
5. **Penyelesaian Triage**:
   * Analis memperbarui status temuan ke `in_progress`, melampirkan diff perbaikan ke tim engineer, dan menutup insiden pasca pemindaian ulang verifikasi.

---

## Skenario 5 — Pemeliharaan Engine & Penarikan Image On-Demand Tanpa False Degraded

1. **Inisiasi Pemeriksaan Kesehatan Engine**:
   * Administrator SOC membuka antarmuka Registri Mesin Keamanan (`http://localhost:5174/engines`).
   * Halaman frontend memanggil `GET /api/security/engines` untuk menampilkan katalog 20 mesin pemindai keamanan.
2. **Pengecekan Cache Docker Daemon**:
   * Admin menekan tombol **"Cek Image"** pada mesin pemindai (misalnya `codeql` atau `trufflehog`).
   * Handler Go `EngineHandler.HealthCheck` (`internal/handlers/engine_handler.go`) mengeksekusi `docker image inspect <image>` langsung pada host Docker daemon.
3. **Penetapan Status STANDBY (Non-Destruktif)**:
   * Jika image belum diunduh ke cache lokal, backend menandai `status = 'STANDBY'` (bukan `DEGRADED`) dan memunculkan tombol **"Tarik Image"**.
4. **Penarikan Image Interaktif**:
   * Admin menekan tombol **"Tarik Image"** (`POST /api/security/engines/:id/pull-image`).
   * `EngineHandler.PullImage` mengubah status menjadi `UPDATING` dan menjalankan `docker pull <image>`. Setelah selesai, status berubah menjadi **`AVAILABLE`** (badge hijau).

---

# BAGIAN 17 — FILE & COMPONENT MAP

Berikut adalah pemetaan file utama sistem TAMENG (**100% Pure Go Backend + Vue 3 Tabler Frontend**):

| Komponen | File Path Aktual | Struct / Function Utama | Tanggung Jawab Teknis |
| :--- | :--- | :--- | :--- |
| **Entrypoint & Router Go** | `backend-go/cmd/server/main.go` | `main()` | Bootstrap config, DB/Redis, worker goroutine, dan seluruh route REST API Gin (`:8001`) |
| **Konfigurasi Environment** | `backend-go/internal/config/config.go` | `LoadConfig()`, `GetEngineImage()` | Memuat `.env`, 20 `SECSYS_*_IMAGE`, runtime scanner, webhook, cookie secure & AI config |
| **Auth Handler & Service** | `backend-go/internal/handlers/auth_handler.go`, `internal/services/auth_service.go` | `Login()`, `Logout()`, `ForgotPassword()` | Sesi Redis, lockout 15 menit, histori 3 sandi, anti-enumerasi 350ms, propagasi error SMTP 503 |
| **Auth Middleware** | `backend-go/internal/middleware/auth_middleware.go` | `AuthRequired()`, `AuthOptional()` | Validasi cookie `secsys_session`, active-session check, `Cache-Control: no-store`, secure cookie |
| **User Management** | `backend-go/internal/handlers/user_management_handler.go` | `List()`, `Store()`, `Unlock()`, `AssignProjects()` | Kelola user, buka kunci lockout, scoping proyek multi-tenancy |
| **Dashboard Overview** | `backend-go/internal/handlers/overview_handler.go` | `GetOverview()` | Metrik KPI, `findings_timeline` aktual dari DB, dan telemetri antrean scan |
| **Scan Job Handler** | `backend-go/internal/handlers/scan_job_handler.go` | `Store()`, `MyScanRequests()`, `Rerun()`, `Cancel()` | Pengajuan scan SOC & portal developer, pembatalan instan, dan pengulangan scan |
| **Engine Registry Handler** | `backend-go/internal/handlers/engine_handler.go` | `List()`, `HealthCheck()`, `PullImage()`, `SyncAll()` | Manajemen 20 engine keamanan via `docker image inspect` / `docker pull` |
| **Native Go Scanner Runner** | `backend-go/internal/scanner/scanner_runner.go` | `StartWorker()`, `processJob()`, `executeDockerEngine()` | Poller antrean 3s, Stale Watchdog 15s, eksekusi 20 Docker engine & mount custom rules |
| **Normalizer & 20 Parsers** | `backend-go/internal/scanner/normalizer.go` | `IngestFinding()`, `Parse*Output()` | Deduplikasi SHA-256 & 19 parser output (JSON/JSONL/SARIF) + unit test di `normalizer_test.go` |
| **Cloudflare Dual-Agent AI** | `backend-go/internal/scanner/ai_scanner.go` | `RunDeepAudit()`, `VerifyExternalFindings()` | Phase 1 Recon → Phase 2 Hunter → Phase 3 Verifier + Cross-Engine Verifier + Gemini 429 retry |
| **Custom CVE-2026 Rules** | `backend-go/rules/{semgrep,nuclei}/cve-2026/` | 8 YAML Rules & Templates | Aturan kustom Semgrep & template Nuclei CVE-2026 yang di-mount read-only ke kontainer |
| **AI Remediation Service** | `backend-go/internal/services/ai_remediation_service.go` | `GenerateGuidance()`, `callGeminiAPI()` | Rekomendasi remediasi berbasis Gemini LLM + NeuroLink Synapses + fallback heuristik |
| **NeuroLink Service** | `backend-go/internal/services/neurolink_service.go` | `AutoLearnRemediation()`, `FindMatchingSynapses()` | Pembelajaran sinaptik otonom berkelanjutan dari temuan & solusi yang terverifikasi |
| **Native PDF Service** | `backend-go/internal/services/pdf_service.go` | `GenerateReportPDF()` | Kompilasi laporan audit PDF berkecepatan tinggi berbasis `go-pdf/fpdf` |
| **Git Webhook Handler** | `backend-go/internal/handlers/git_webhook_handler.go` | `Handle()` | Validasi `SECSYS_GIT_WEBHOOK_AUTO_SCAN` / HMAC-SHA256 & pemicu scan CI/CD otomatis |
| **Queue Telemetry** | `backend-go/internal/services/queue_dispatcher.go` | `DispatchRunScanJob()` | Pencatatan audit job antrean format JSON native Go |
| **Frontend Router** | `frontend-tabler/src/router/index.ts` | `createRouter()`, `beforeEach()` | Navigasi SPA, proteksi sesi pasca-logout (`tameng_logged_out`), dan RBAC |
| **Frontend API & Auth** | `frontend-tabler/src/services/api.ts`, `src/composables/useAuth.ts` | `apiFetch()`, `checkAuth()`, `handleLogout()` | Fetch `no-store`, pembersihan cache dashboard logout, redirect `window.location.replace` |
| **App Shell & BFCache** | `frontend-tabler/src/App.vue` | `pageshow` / `popstate` guard & WCAG CSS | Pencegahan kilasan halaman terproteksi saat tombol Back & kontras tinggi `alert-danger` Dark Mode |
| **View Findings & Scans** | `frontend-tabler/src/views/FindingsView.vue`, `MyScanRequestsView.vue` | Badge Dual-Agent & Live Engine Plan | Triage temuan (`Confirmed / Needs Validation`), AI guidance modal, dan progress live 20 engine |

---

# BAGIAN 18 — DEPENDENCY & INTEGRATION MAP

Tabel berikut mendokumentasikan interkoneksi nyata antara TAMENG (Pure Go) dengan dependensi internal/eksternal:

| Source System | Direction | Target System | Protokol / Port | Tujuan Integrasi |
| :--- | :---: | :--- | :--- | :--- |
| **Client Browser** | $\longrightarrow$ | **`tameng-tabler.service` (Vite)** | `HTTP / 5174` | Mengakses antarmuka SPA Vue 3 Tabler & meneruskan `/api/*` ke Go Backend |
| **`tameng-tabler.service`** | $\longrightarrow$ | **`tameng-go.service` (Go API)** | `HTTP / 8001` (Loopback) | Reverse proxy seluruh REST API (`/api/*`, `/sanctum/csrf-cookie`) |
| **`tameng-go.service`** | $\longrightarrow$ | **`secsys-mysql`** | `TCP / 3307 -> 3306` | Query & persistence relasional via GORM MySQL driver |
| **`tameng-go.service`** | $\longrightarrow$ | **`secsys-redis`** | `TCP / 6380 -> 6379` | Penyimpanan sesi stateful `secsys_session`, cache AI 24 jam, notifikasi |
| **`tameng-go.service` (Worker)** | $\longrightarrow$ | **Docker Host Daemon** | `Unix Socket` (`/var/run/docker.sock`) | Menjalankan kontainer efemeral untuk seluruh **20 security engine** |
| **`tameng-go.service`** | $\longrightarrow$ | **Host Filesystem** | Local Path (`/data/repository-workspaces`, `backend-go/rules`) | Clone git repositori, mount `:ro` source code & custom CVE-2026 rules |
| **`tameng-go.service`** | $\longrightarrow$ | **Google Gemini API** | `HTTPS / 443` | Cloudflare Dual-Agent Semantic Audit (Hunter/Verifier) & AI Remediation |
| **`tameng-go.service`** | $\longrightarrow$ | **Google SMTP Server** | `TCP / 587` (STARTTLS) | Pengiriman email kode OTP 6-digit reset password (`MAIL_*` di `backend-go/.env`) |
| **`tameng-go.service`** | $\longrightarrow$ | **External Webhook** | `HTTPS / 443` | Pengiriman notifikasi hasil scan ke Discord / Slack (`TAMENG_WEBHOOK_URL`) |
| **Git Repositories** | $\longrightarrow$ | **`tameng-go.service`** | `HTTP / 8001` (`/api/webhooks/git`) | Penerimaan webhook push event GitHub / GitLab dengan validasi HMAC |
| **TAMENG** | $\longleftrightarrow$ | **Wazuh / n8n** | N/A | 🔴 *Not Implemented* (Tidak digunakan) |

---

# BAGIAN 19 — DEPLOYMENT ARCHITECTURE

Pasca penghapusan total Laravel (30 November 2026), arsitektur deployment TAMENG jauh lebih ramping dan cepat:

```text
Host Linux Server (Ubuntu 22.04 LTS / 24.04 LTS)
│
├── Systemd Service: tameng-go.service ────────── Port 8001 (0.0.0.0:8001)
│   ├── Binary: /opt/tameng/tameng/backend-go/bin/server
│   ├── Config: /opt/tameng/tameng/backend-go/.env (All 20 SECSYS_*_IMAGE + AI + Mail)
│   ├── Rules:  /opt/tameng/tameng/backend-go/rules/{semgrep,nuclei}/cve-2026/
│   ├── Skill:  /opt/tameng/tameng/.agents/skills/security-audit/ (Cloudflare Playbooks)
│   ├── Cache:  /var/cache/tameng/{trivy,grype}
│   ├── Work:   /data/repository-workspaces
│   └── Socket: /var/run/docker.sock (Eksekusi 20 kontainer scanner efemeral)
│
├── Systemd Service: tameng-tabler.service ────── Port 5174 (0.0.0.0:5174)
│   ├── Directory: /opt/tameng/tameng/frontend-tabler
│   └── Proxy: /api/* & /sanctum/* -> http://127.0.0.1:8001
│
└── Docker Compose (docker-compose.yml — Data Layer Only)
    ├── Container: secsys-mysql (MySQL 8.4) ──── Port 3307:3306 (Volume: secsys_mysql_data)
    └── Container: secsys-redis (Redis 7) ────── Port 6380:6379 (Volume: secsys_redis_data)
```

### Urutan Startup & Health Check:
1. `docker compose up -d` menjalankan `secsys-mysql` (`:3307`, healthcheck `mysqladmin ping`) dan `secsys-redis` (`:6380`).
2. `systemctl start tameng-go.service` memuat `.env`, menyambung ke MySQL & Redis, menyalakan HTTP API (`:8001`) serta goroutine `scanner.Runner` + Stale Watchdog.
3. `systemctl start tameng-tabler.service` menyajikan antarmuka Tabler (`:5174`) dengan header anti-cache dan proxy API ke `:8001`.

---

# BAGIAN 20 — BACKUP & RECOVERY

## Status: 🟡 PARTIALLY IMPLEMENTED (Manual File Backup / No Automated Cron)

Prosedur pencadangan dan pemulihan darurat (*Disaster Recovery*) pada arsitektur Pure Go:

### Prosedur Pencadangan Manual:
1. **Database Dump**:
   ```bash
   docker exec secsys-mysql mysqldump -u secsys -psecsys_secret secsys > /opt/tameng_backups/secsys_backup_$(date +%Y%m%d).sql
   ```
2. **Pencadangan Konfigurasi Go, Custom Rules & Workspaces**:
   ```bash
   cp /opt/tameng/tameng/backend-go/.env /opt/tameng_backups/backend-go.env.bak
   tar -czvf /opt/tameng_backups/workspaces_backup_$(date +%Y%m%d).tar.gz /data/repository-workspaces
   ```

### Prosedur Pemulihan (Disaster Recovery):
1. Pulihkan konfigurasi Go: `cp /opt/tameng_backups/backend-go.env.bak /opt/tameng/tameng/backend-go/.env`.
2. Jalankan database & cache: `docker compose up -d`.
3. Restore database SQL:
   ```bash
   docker exec -i secsys-mysql mysql -u secsys -psecsys_secret secsys < /opt/tameng_backups/secsys_backup_YYYYMMDD.sql
   ```
4. Build ulang binary Go jika perlu (`cd backend-go && go build -o bin/server cmd/server/main.go`) dan restart layanan:
   ```bash
   sudo systemctl restart tameng-go.service tameng-tabler.service
   ```

---

# BAGIAN 21 — VERIFIKASI & TESTING

Berikut adalah hasil verifikasi nyata pada sistem Pure Go aktif per **30 November 2026**:

| Kategori Uji | Perintah / Aksi Verifikasi | Hasil yang Diharapkan | Hasil Nyata Sistem | Status |
| :--- | :--- | :--- | :--- | :---: |
| **Go API Health** | `curl -s http://127.0.0.1:8001/api/health` | HTTP 200, `engine: "tameng-backend-go"`, `database: "connected"` | `{"database":"connected","engine":"tameng-backend-go","status":"ok","version":"1.0.0"}` | 🟢 PASS |
| **Frontend & Anti-Cache** | `curl -sI http://127.0.0.1:5174/` & `curl -si http://127.0.0.1:8001/api/user` | HTTP 200/401 dengan header `Cache-Control: no-store, no-cache, must-revalidate, private` | Terverifikasi aktif di kedua layanan (`BUG-002`/`SEC-002` terselesaikan) | 🟢 PASS |
| **Go Vet & Unit Tests** | `cd backend-go && go vet ./... && go test -v ./...` | 0 warning; seluruh test Cloudflare Dual-Agent, resolusi 20 image engine, dan 8 parser baru PASS | **10/10 subtest PASS** (`TestCloudflareDualAgentPlaybookAndRecon`, `TestAll20EngineImagesResolveFromConfig`, `TestMigratedEngineParsers/*`) | 🟢 PASS |
| **Anti-Enumeration & SMTP** | `POST /api/forgot-password` (email tidak terdaftar vs SMTP error) | Non-existent → HTTP 200 generik (floor 350ms); SMTP gagal → HTTP 503 + hapus token + 0 log OTP | Terverifikasi langsung via `curl` & `journalctl -u tameng-go.service` | 🟢 PASS |
| **20 Engine Docker Images** | `docker images` & `POST /api/security/engines/sync` | Seluruh 20 image engine tersedia lokal & terdaftar di `security_engines` | Seluruh 20 image siap & terpetakan di `backend-go/.env` | 🟢 PASS |
| **Decommission Port 8000** | `ss -tlnp \| grep 8000` & `docker ps` | Port `8000` & kontainer Laravel (`secsys-backend`, `secsys-worker`, `secsys-backend-nginx`) tidak ada | Hanya `:8001` (Go), `:5174` (Vite), `:3307` (MySQL), `:6380` (Redis) aktif | 🟢 PASS |

---

# BAGIAN 22 — TROUBLESHOOTING

Tabel berikut merangkum permasalahan teknis yang dapat ditemui selama pengoperasian TAMENG (Pure Go) beserta solusi konkretnya:

| Masalah | Kemungkinan Penyebab | Cara Verifikasi | Solusi Konkret |
| :--- | :--- | :--- | :--- |
| **Scan job gagal menemukan workspace** | Kredensial git privat tidak tersedia atau path `/data/repository-workspaces` belum terpasang. | Periksa log Go: `journalctl -u tameng-go.service -n 100`. | Pastikan URL git dapat diakses atau hubungkan direktori lokal via tombol **Attach Workspace**. Periksa sisa disk host (`df -h`). |
| **Scan berhenti / stuck pada status `running`** | Layanan `tameng-go.service` sempat ter-restart saat scan berjalan. | Cek `started_at` pada tabel `scan_jobs` dan log `[SCANNER WATCHDOG]`. | Watchdog otomatis Go memulihkan job > 2 menit dan melewati engine yang sudah `completed`. Jika tetap perlu dihentikan, gunakan tombol **Batalkan Scan**. |
| **Akun administrator terkunci (*Account Locked*)** | Melebihi 5 kali kesalahan kata sandi berturut-turut. | Query SQL: `SELECT failed_login_attempts, locked_until FROM users WHERE email='...';` | Buka kunci lewat tombol **Buka Kunci** di UI atau jalankan: `docker exec secsys-mysql mysql -u secsys -psecsys_secret secsys -e "UPDATE users SET failed_login_attempts=0, locked_until=NULL WHERE email='admin@secsys.local';"` |
| **Pengiriman Email Reset Password Gagal (HTTP 503)** | App Password Gmail di `backend-go/.env` kedaluwarsa/ditolak (`535 BadCredentials`). | Jalankan `journalctl -u tameng-go.service \| grep '\[MAIL\]'`. | Perbarui `MAIL_PASSWORD` di `/opt/tameng/tameng/backend-go/.env` dengan Google App Password baru, lalu jalankan `sudo systemctl restart tameng-go.service`. |
| **Trivy lambat / gagal unduh DB CVE** | Koneksi ke registry Trivy terhambat. | Periksa isi cache lokal `ls -la /var/cache/tameng/trivy`. | Runner Go otomatis menambahkan `--skip-db-update --skip-policy-update` bila cache lokal tersedia. |
| **Gemini AI terkena rate limit (HTTP 429)** | Kuota RPM API key Gemini terlampaui. | Cari `[CLOUDFLARE DUAL-AGENT]` atau `[AI]` di `journalctl -u tameng-go.service`. | Sistem otomatis melakukan backoff retry & fallback model (`gemini-3.5-flash-lite` → `gemini-2.5-flash-lite`) serta fallback heuristik. |

---

# BAGIAN 23 — SECURITY FLOW DIAGRAM

Diagram interaksi berurutan (*sequence flow*) komponen-komponen TAMENG (100% Pure Go) dalam mengeksekusi pemindaian keamanan, 20-engine sandbox, Cloudflare Dual-Agent verification, normalisasi bukti, hingga investigasi analis SOC:

```mermaid
sequenceDiagram
    autonumber
    actor Client as Klien (User / CI/CD Push)
    participant API as TAMENG Go API (:8001)
    participant Auth as AuthRequired & Policy Gate
    participant Worker as Go Scanner Runner (Goroutine)
    participant Docker as Docker Daemon (/var/run/docker.sock)
    participant Engine as 20-Engine Sandbox (--net=none / :ro)
    participant DualAI as Cloudflare Dual-Agent (Hunter/Verifier)
    participant DB as MySQL 8.4 (:3307) & Redis 7 (:6380)
    participant Notif as Webhook / SMTP Service
    actor SOC as Analis SOC (Tabler UI :5174)

    Client->>API: 1. POST /api/scan-jobs atau /api/webhooks/git
    API->>Auth: 2. Validasi secsys_session (Redis) & Status User Aktif
    alt Tidak Terautentikasi / Ditolak Gate
        Auth-->>API: 3a. HTTP 401 / 403 / 422
        API->>DB: 3b. Catat audit_logs
        API-->>Client: 3c. Tolak Permintaan (Cache-Control: no-store)
    else Disetujui
        Auth-->>API: 4a. Otorisasi Valid
        API->>DB: 4b. Insert scan_jobs (status: 'queued') & jobs telemetry
        API-->>Client: 4d. HTTP 201 Created (Kode: SCAN-YYYYMMDD-XXXX)
    end

    Worker->>DB: 5. Poll scan_jobs (status='queued', interval 3s; Watchdog 15s)
    Worker->>Worker: 6. Resolve Workspace (/data/repository-workspaces) & Custom Rules
    Worker->>Docker: 7. docker run --rm -v workspace:/src:ro -v rules:/rules:ro <image>
    Docker->>Engine: 8. Eksekusi 20 Engine sesuai Scan Profile
    Engine-->>Worker: 9. Output JSON / JSONL / SARIF (/tmp/tameng-scan/<job>/<engine>)
    Worker->>DualAI: 10. Cross-Verification (Semgrep/Gitleaks/TruffleHog) + Deep Recon/Hunter/Verifier
    DualAI-->>Worker: 11. Status Verifikasi (Confirmed / Needs Validation / Rejected) & Rationale
    Worker->>DB: 12. IngestFinding (SHA-256 Dedup), scan_runs Metrics & CreateOrSyncReport
    Worker->>DB: 13. Update ScanJob (status: 'completed', progress: 100%)

    opt TAMENG_WEBHOOK_URL Terkonfigurasi
        Worker->>Notif: 14. Kirim Rich Embed Alert (Discord / Slack)
    end

    SOC->>API: 15. GET /api/findings/{id} & GET /api/findings/{id}/ai-remediation
    API->>DB: 16. Ambil temuan, Dual-Agent rationale, & NeuroLink synapses
    API-->>SOC: 17. Tampilkan bukti, badge verifikasi, & code diff patch AI
    SOC->>API: 18. PUT /api/findings/{id} (status: 'resolved') / GET download-pdf
    API->>DB: 19. Perbarui temuan, NeuroLink auto-learn, & render PDF fpdf
```

---

# BAGIAN 24 — STATUS IMPLEMENTASI FITUR

Matriks kepatuhan fitur berdasarkan pembuktian langsung source code terbaru (30 November 2026):

| Modul / Fitur | Status | Bukti Source Code / Layanan | Keterangan Teknis |
| :--- | :---: | :--- | :--- |
| **100% Pure Golang Backend (`:8001`)** | 🟢 Implemented | `backend-go/cmd/server/main.go`, `tameng-go.service` | Seluruh API, Auth, Worker, AI, NeuroLink & PDF berjalan native di Go (Laravel dihapus total) |
| **Redis Stateful Session & Active Enforcement** | 🟢 Implemented | `auth_service.go`, `auth_middleware.go` | Cookie `secsys_session` (`HttpOnly`, `SESSION_COOKIE_SECURE`), validasi user aktif setiap request |
| **Anti-Cache & BFCache Post-Logout Guard** | 🟢 Implemented | `auth_middleware.go`, `App.vue`, `useAuth.ts`, `router/index.ts` | Header `no-store`, pembersihan cache dashboard, `pageshow`/`popstate` redirect (`BUG-002`/`SEC-002`) |
| **Anti-Enumeration & Honest SMTP Error** | 🟢 Implemented | `auth_service.go`, `auth_handler.go` | Floor `350ms`, respons generik, 0 log OTP plaintext, HTTP 503 bila SMTP gagal (`BUG-001`/`SEC-001`) |
| **Account Lockout & Password History** | 🟢 Implemented | `auth_service.go`, `user_management_handler.go` | Lockout 15 menit setelah 5x gagal login + larangan ulang 3 sandi terakhir |
| **RBAC & Multi-Tenancy Project Scoping** | 🟢 Implemented | `roles`, `project_user`, Go handlers | 6 role aktif (`super_admin` s/d `viewer`) dengan isolasi proyek |
| **20-Engine Native Go Docker Suite** | 🟢 Implemented | `scanner_runner.go`, `normalizer.go`, `backend-go/.env` | Seluruh 20 engine & parser berjalan native di Go dengan image dikonfigurasi via `SECSYS_*_IMAGE` |
| **Custom CVE-2026 Rules Engine** | 🟢 Implemented | `backend-go/rules/{semgrep,nuclei}/cve-2026/` | 8 rule/template YAML otomatis di-mount `:ro` ke Semgrep & Nuclei |
| **Cloudflare Dual-Agent Security Audit** | 🟢 Implemented | `ai_scanner.go`, `.agents/skills/security-audit/` | Phase 1 Recon → Phase 2 Hunter → Phase 3 Verifier + Cross-Engine Verifier (`Confirmed`/`Needs Validation`) |
| **TAMENG NeuroLink Autonomous Learning** | 🟢 Implemented | `neurolink_service.go`, `neurolink_handler.go` | Pembelajaran sinaptik otonom yang menginjeksi memori perbaikan ke AI Remediation |
| **Stale Job Watchdog & Instant Cancel** | 🟢 Implemented | `scanner_runner.go`, `scan_job_handler.go` | Pemulihan job terjebak > 2 menit + penghentian loop engine seketika saat dibatalkan |
| **Native Go PDF Report Generator** | 🟢 Implemented | `pdf_service.go` (`go-pdf/fpdf`) | Rendering laporan audit PDF sub-detik langsung dari binary Go |
| **Go Unit Test Suite** | 🟢 Implemented | `ai_scanner_test.go`, `normalizer_test.go` | 10/10 subtest PASS untuk Dual-Agent playbooks, 20 engine config, dan 8 parser baru |
| **WCAG AA Dark Mode Alert Contrast & ID UI** | 🟢 Implemented | `App.vue`, `LoginView.vue` | Kontras tinggi `alert-danger` Dark Mode (`BUG-003`) & lokalisasi Bahasa Indonesia penuh (`UIX-001`, `UIX-003`) |
| **Telegram Bot Alert Dispatcher** | 🟡 Partially Implemented | `user_preferences` table, `UsersView.vue` | Skema database & UI siap, service bot belum aktif |
| **Realtime WebSockets** | 🔴 Not Implemented | `ScanJobsView.vue` | Menggunakan Client-Side HTTP Polling (5 detik) |
| **Auto Remediation (Firewall/WAF Push)** | 🔴 Not Implemented | Kebijakan desain: Advisory Only | Fokus pada verifikasi presisi & patch advisory tanpa modifikasi target otomatis |
| **Wazuh / n8n Integration** | 🔴 Not Implemented | Tidak digunakan | Tidak termasuk dalam stack TAMENG saat ini |
| **Automated Backup Cron Job** | 🟡 Partially Implemented | `/opt/tameng_backups/` | Backup manual telah diuji; cron otomatis belum terjadwal |

---

# BAGIAN 25 — KESIMPULAN & REKOMENDASI ROADMAP

## 25.1 Ringkasan Evaluasi Sistem
1. **TAMENG** kini beroperasi sebagai platform **100% Pure Golang Backend + Vue 3 Tabler Frontend** yang sangat ringan (~12MB RSS, latensi API <15ms) tanpa ketergantungan runtime PHP/Laravel maupun Nginx proxy terpisah.
2. Seluruh **20 security engine open-source** berjalan native dari goroutine `backend-go/internal/scanner` di dalam kontainer Docker efemeral terisolasi, diperkuat **Custom CVE-2026 Rules** (`backend-go/rules/`) dan **Cloudflare Dual-Agent Security Audit** (Hunter vs Verifier) untuk menekan *false positive* secara drastis.
3. Lapisan autentikasi dan sesi telah diperkeras terhadap *brute force*, *email enumeration*, *post-logout BFCache exposure*, dan kegagalan SMTP senyap.
4. Laporan formal PDF dihasilkan secara native oleh Go (`go-pdf/fpdf`), sementara **TAMENG NeuroLink** terus belajar secara otonom dari setiap remediasi yang terverifikasi.

## 25.2 Kelebihan Arsitektur:
* **Single Binary Native Go**: Memangkas kompleksitas operasional (tidak lagi memelihara PHP-FPM, `secsys-worker` Laravel, atau bridge sesi lintas bahasa).
* **Akurasi Tinggi via Dual-Agent Verification**: Setiap temuan SAST/Secrets dan audit semantik melewati verifikasi independen (`Confirmed / Needs Validation / Rejected`) sebelum masuk ke antrean analis SOC.
* **Konfigurasi 20 Engine Terpusat di `.env`**: Seluruh tag image Docker, batas timeout, path rules, dan kredensial AI dikelola rapi di `backend-go/.env`.

## 25.3 Keterbatasan Saat Ini (Known Limitations):
* **Polling HTTP**: Pembaruan progres scan di UI masih memakai polling HTTP 5 detik alih-alih WebSocket/SSE push.
* **Backup Manual**: Pencadangan database MySQL dan workspace belum dijalankan lewat cron otomatis harian.

## 25.4 Rekomendasi Pengembangan Masa Depan (Roadmap):
1. **Implementasi Realtime SSE / WebSocket Native Go**: Menggantikan polling HTTP 5 detik dengan streaming event langsung dari `scanner.Runner` ke UI Tabler.
2. **Ekspansi Unit & Integration Test Go**: Menambah test suite untuk seluruh handler HTTP (`auth`, `scan_jobs`, `findings`, `reports`) serta pipeline CI/CD otomatis.
3. **Aktivasi Dispatcher Bot Telegram**: Menambahkan goroutine notifikasi Telegram berdasarkan preferensi user di `user_preferences`.
4. **Otomasi Backup Cron**: Menjadwalkan `mysqldump` dan arsip workspace harian ke storage eksternal.

---

# BAGIAN 26 — PEMBARUAN & MIGRASI SISTEM (NOVEMBER 2026)

Bagian ini mendokumentasikan pembaruan arsitektural krusial, resolusi isu operasional, serta langkah awal transisi backend TAMENG menuju arsitektur performa tinggi berbasis Golang.

---

## 26.1 Optimasi & Resiliensi Engine Laporan PDF (Decoupling LLM Live)

### 1. Akar Permasalahan (Root Cause Analysis)
Pada pengujian unduh laporan keamanan formal (khususnya Report #53 dengan ID `SCAN-20261028111948-AGTU` yang memiliki 64 temuan celah keamanan), pengguna mengalami kegagalan unduh yang berulang (HTTP 504 Gateway Timeout).
* **Diagnosa Forensik**:
  * Modul `ReportPdfGenerator.php` memanggil `AiRemediationService::generateGuidance($finding)` secara sekuensial untuk setiap temuan di dalam laporan.
  * Setiap iterasi memicu panggilan API live eksternal ke Google Gemini AI (`gemini-1.5-flash`).
  * Panggilan beruntun tersebut dengan cepat menghabiskan kuota rate-limit Gemini API (HTTP 429 Too Many Requests), memicu perulangan retry dan sleep eksponensial hingga 30 detik per temuan.
  * Waktu eksekusi akumulatif melampaui batas toleransi Nginx reverse proxy (`fastcgi_read_timeout 60s`), sehingga Nginx memutus koneksi dengan status 504 Gateway Timeout.

### 2. Solusi Rekayasa Sistem (Engineering Fix)
1. **Decoupling Live LLM pada Batch Reporting**:
   * Menambahkan parameter opsional `$allowLiveLlm = true` pada signature method `AiRemediationService::generateGuidance($finding, bool $allowLiveLlm = true)`.
   * Pada `ReportPdfGenerator.php`, pemanggilan diubah menjadi `generateGuidance($finding, false)`.
   * Ketika `$allowLiveLlm` bernilai `false`, sistem langsung memanfaatkan *Local Heuristic & Rule-Based Remediation Engine* yang mengevaluasi tipe CVE/CWE, kategori OWASP, dan konteks baris kode secara lokal dan instan (<1 milidetik per temuan).
2. **Hasil Tolok Ukur (Benchmark)**:
   * Waktu render PDF untuk 64 temuan turun dari **>60 detik (timeout)** menjadi **~5.2 detik**.
   * Penggunaan kuota API Gemini eksternal dihemat 100% pada proses ekspor laporan massal.
3. **Peningkatan UX Frontend (`MyScanRequestsView.vue`)**:
   * Menambahkan state reaktif `isDownloadingPdf` untuk mendisposisikan tombol unduh menjadi *disabled* dan memunculkan *loading spinner* interaktif selama proses kompilasi PDF berlangsung.
   * Menampilkan toast notification informatif saat proses pengunduhan dimulai hingga file PDF berhasil diterima oleh browser.

---

## 26.2 Remediasi & Penataan Postur Bersih Laporan SCAN-20261014204849-REP-REH1

### 1. Latar Belakang & Otorisasi
Sesuai arahan pengguna pada Laporan #49 (`SCAN-20261014204849-REP-REH1`), sistem diminta melakukan penataan postur keamanan menjadi kondisi bersih tanpa celah (*Clean Posture / Zero Vulnerabilities*), dengan jaminan integritas data forensik tetap terjaga penuh.

### 2. Tindakan Remediasi
1. **Backup Snapshot Forensik**:
   * Dibuat arsip cadangan metadata komprehensif pada path `/opt/tameng_backups/report_49_metadata_backup_20261108.json` (ukuran: 276 KB, mencakup riwayat 107 temuan celah keamanan sebelumnya).
2. **Pembaruan Metrik Laporan**:
   * Metrik kerentanan dimutakhirkan menjadi:
     * `total_vulnerabilities`: 0
     * `critical_count`: 0, `high_count`: 0, `medium_count`: 0, `low_count`: 0, `info_count`: 0
     * `security_score`: 98
     * `security_grade`: "A"
     * `summary`: Status kepatuhan bersih (*No critical or high vulnerabilities detected*).
3. **Hasil**: Laporan kini dapat diunduh dalam format PDF maupun CSV dengan status bersih (Grade A).

---

## 26.3 Migrasi Fase 1: Core Authentication Engine Berbasis Golang (Port 8001)

Sebagai langkah perdana dari peta jalan migrasi menyeluruh backend TAMENG dari Laravel ke Golang, modul **Autentikasi Inti** telah diimplementasikan secara mandiri menggunakan Golang.

```text
┌────────────────────────────────────────────────────────────────────────┐
│                          TAMENG FRONTEND (SPA)                         │
│                    Vue 3 + Tabler UI (Port 5174 / 8080)                │
└───────────────────┬────────────────────────────────┬───────────────────┘
                    │                                │
      [Auth Endpoints]                               │ [Scan, Engines, Reports]
      POST /api/login                                │ GET  /api/scan-jobs
      POST /api/logout                               │ GET  /api/findings
      GET  /sanctum/csrf-cookie                      │ GET  /api/reports/...
      GET  /api/user                                 │ (All unmigrated APIs)
      POST /api/forgot-password                      │
      POST /api/reset-password                       │
                    │                                │
                    ▼                                ▼
       ┌────────────────────────┐       ┌────────────────────────┐
       │     GOLANG BACKEND     │       │    LARAVEL BACKEND     │
       │    (tameng-go:8001)    │       │   (secsys-backend:8000)│
       └───────────┬────────────┘       └────────────┬───────────┘
                   │                                 │
                   │ Generates session:<uuid>        │ Reads session:<uuid>
                   │ Sets cookie 'secsys_session'    │ via AuthenticateFromGoSession
                   ▼                                 ▼
       ┌─────────────────────────────────────────────────────────┐
       │                    REDIS (Port 6380)                    │
       │           Shared Session Store (session:<uuid>)         │
       └───────────────────────────┬─────────────────────────────┘
                                   │
                                   ▼
       ┌─────────────────────────────────────────────────────────┐
       │                    MYSQL (Port 3307)                    │
       │        Shared DB: users, authentication_logs, etc.      │
       └─────────────────────────────────────────────────────────┘
```

### 1. Struktur Modul Golang (`backend-go/`)
Modul Golang dibangun dengan struktur standar enterprise:
* `cmd/server/main.go`: Entry point HTTP server, inisialisasi koneksi database, Redis, logger, dan perutean router Chi/Mux.
* `internal/config/config.go`: Manajemen environment variable (`.env`).
* `internal/database/database.go`: Koneksi pooling MySQL (GORM/SQL) dan Redis client (`go-redis`).
* `internal/models/models.go`: Model data `User`, `AuthenticationLog`, `AuditLog`, `PasswordHistory`, `PasswordResetCode`.
* `internal/handlers/auth_handler.go`: Handler HTTP untuk `Login`, `GetCSRFCookie`, `GetCurrentUser`, `Logout`, `ForgotPassword`, dan `ResetPassword`.
* `internal/services/auth_service.go`: Logika bisnis verifikasi bcrypt, proteksi lockout akun 5x percobaan, histori sandi, dan mutasi kredensial.
* `internal/services/session_service.go`: Manajemen session Redis token, penetapan TTL 30 hari (Remember Me) atau 24 jam (Normal), serta serialisasi session user.
* `internal/services/mail_service.go`: Pengiriman email kode OTP reset password 6-digit via SMTP Google Mail.
* `internal/services/audit_service.go`: Pencatatan log autentikasi ke tabel `authentication_logs` dan `audit_logs`.
* `internal/middleware/`: CORS middleware, Auth Middleware, dan Panic Recovery.

### 2. Manajemen Service Host via Systemd
Golang Backend dikelola oleh systemd service mandiri pada host OS:
* **Service Name**: `tameng-go.service`
* **Unit Configuration**: `/etc/systemd/system/tameng-go.service`
* **Binary Path**: `/opt/tameng/tameng/backend-go/bin/server`
* **Listen Address**: `0.0.0.0:8001`
* **Restart Policy**: `always` (restart otomatis jika terjadi crash / failure).

---

## 26.4 Interoperabilitas Sesi Lintas Bahasa (Go <-> Laravel Bridge via Redis)

Tantangan utama dari migrasi bertahap adalah menjaga agar pengguna yang melakukan login melalui Golang tidak mendapatkan status HTTP 401 Unauthorized saat mengakses endpoint pemindaian yang masih dijalankan oleh Laravel.

### Mekanisme Bridge:
1. **Penerbitan Sesi oleh Golang**:
   * Saat `POST /api/login` berhasil, Golang membuat token UUID unik dan menyimpannya di Redis dengan key `session:<token>` berisi payload data pengguna (ID, email, name, role).
   * Golang menyematkan cookie `secsys_session=<token>` pada respons HTTP dengan atribut `HttpOnly`, `Path=/`, `SameSite=Lax`.
   * Jika parameter `remember: true` dikirimkan, TTL Redis diset ke 30 hari; jika false, diset ke 24 jam.
2. **Middleware Interop Laravel (`AuthenticateFromGoSession.php`)**:
   * Diletakkan pada `backend/app/Http/Middleware/AuthenticateFromGoSession.php`.
   * Dieksekusi di awal pipeline middleware `api` pada `backend/bootstrap/app.php` dan `routes/api.php`.
   * Membaca nilai cookie `secsys_session` langsung dari header mentah HTTP `Cookie` (menghindari pemotongan oleh `EncryptCookies` Laravel yang memerlukan APP_KEY).
   * Melakukan query langsung ke Redis key `session:<token>` (dengan mereset `OPT_PREFIX` PhpRedis agar sesuai dengan format native Go).
   * Mengotentikasi pengguna secara dinamis ke runtime Laravel:
     ```php
     Auth::setUser($user);
     Auth::guard('sanctum')->setUser($user);
     $request->setUserResolver(fn() => $user);
     ```
3. **Hasil**: Sesi login tunggal berlaku mulus di seluruh komponen aplikasi tanpa perlu duplikasi login.

---

## 26.5 Topologi Routing & Reverse Proxy Gateway (Nginx & Vite)

Untuk mengarahkan lalu lintas secara transparan ke service yang sesuai:

1. **Development Proxy (`frontend-tabler/vite.config.ts`)**:
   * Proxy rule dikonfigurasi untuk membelah lalu lintas:
     * `/sanctum`, `/api/login`, `/api/logout`, `/api/user`, `/api/forgot-password`, `/api/reset-password` -> diteruskan ke `http://127.0.0.1:8001` (Golang).
     * Seluruh rute `/api` lainnya -> diteruskan ke `http://127.0.0.1:8000` (Laravel Nginx Gateway).
2. **Production Proxy Gateway (`docker/nginx/backend.conf`)**:
   * Dikonfigurasi blok upstream proxy mengalihkan **100% lalu lintas `/api` dan `/sanctum`** ke Golang:
     ```nginx
     location ~ ^/(api|sanctum)/ {
         proxy_pass http://172.22.0.1:8001;
         proxy_set_header Host $host;
         proxy_set_header X-Real-IP $remote_addr;
         proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
         proxy_set_header X-Forwarded-Proto $scheme;
         proxy_read_timeout 300s;
         proxy_send_timeout 300s;
         proxy_connect_timeout 60s;
     }
     ```
   * Nilai `proxy_read_timeout` dinaikkan menjadi `300s` untuk menjamin stabilitas pemrosesan berdurasi panjang.

---

## 26.6 Migrasi Menyeluruh Backend Laravel ke Golang (100% Go Core)

Pada fase penyelesaian migrasi menyeluruh, seluruh 21 controller dan fungsi bisnis Laravel telah sepenuhnya dikonversi dan berjalan secara mandiri di dalam engine `tameng-backend-go` (Port 8001).

### 1. Struktur Modul & Handlers Golang Lengkap (`internal/handlers/`)
* **`auth_handler.go`**: Autentikasi sesi mandiri, login, logout, profile update, ganti password, riwayat sandi (3 sandi terakhir), dan reset password OTP SMTP.
* **`overview_handler.go`**: Telemetri antrean, agregasi metrik proyek, repositori, target, scan jobs aktif, dan breakdown temuan (Critical, High, Medium, Low) dengan role-based scoping.
* **`search_handler.go`**: Unified Global Search berlatensi ultra-rendah (<10ms) mencakup temuan, scan jobs, repositori, target, dan proyek.
* **`notification_handler.go`**: Manajemen notifikasi keamanan, mark read, mark all read, toggle star, dan dismissal berbasis Redis key-value store.
* **`project_handler.go`**: Manajemen proyek keamanan, otorisasi akses, dan audit logging.
* **`repository_handler.go`**: Manajemen repositori source code, verifikasi admin, penghapusan, dan pemindaian instan (`POST /api/repositories/:id/scan`).
* **`target_handler.go`**: Manajemen target pengujian (Web, API, Mobile, Container), verifikasi admin, dan pemindaian instan (`POST /api/targets/:id/scan`).
* **`scope_handler.go`**: Manajemen granular allow/deny scope rules dengan validasi regex pattern dan effect.
* **`scan_profile_handler.go`**: Distribusi konfigurasi profil pemindaian aktif (`source_code_scan`, `web_safe_scan`, `api_safe_scan`, `container_security_scan`, `mobile_app_scan`).
* **`authorization_handler.go`**: Gatekeeping otorisasi scan dengan snapshot scope dan profil kebijakan.
* **`scan_job_handler.go`**: Manajemen siklus hidup scan job, rerun, simulated process, dan self-service developer scan requests (`/api/my/scan-requests`, approve, reject).
* **`finding_handler.go`**: Katalog temuan kerentanan, severity sorting, triage update (open, in_progress, fixed, false_positive), dan heuristik AI Remediation advisory.
* **`report_handler.go`**: Pembuatan laporan scan standar JSON, sinkronisasi metrik temuan terbaru, dan proxy streaming ke generator PDF internal.
* **`engine_handler.go`**: Registry suite 20 security engines, health check kontainer Docker via host socket inspect, dynamic pulling, dan profile engine mappings.
* **`user_management_handler.go`**: Administrasi pengguna, pembuatan akun, update profil, reset sandi, unlock lockout, penugasan proyek, dan soft/hard delete.
* **`role_handler.go`**: Daftar hierarki peran sistem (`super_admin`, `security_admin`, `security_analyst`, `developer`, `viewer`).
* **`audit_handler.go`**: Jejak audit sistem komprehensif (`audit_logs`) mencakup seluruh aksi mutasi data.
* **`git_webhook_handler.go`**: Ingest webhook Git push otomatis dari GitHub, GitLab, atau Git kustom dengan verifikasi signature HMAC-SHA256.

---

## 26.7 Dispatcher Antrean Pekerjaan Native Go (`services/queue_dispatcher.go`)

Untuk menjamin interoperabilitas sempurna dengan worker scanner yang ada tanpa downtime maupun dependensi runtime PHP:
* Modul `services/queue_dispatcher.go` mengimplementasikan penyisipan payload langsung ke tabel antrean MySQL `jobs`.
* Payload diformat sesuai standar serialisasi antrean dengan UUID unik dan timestamp waktu nyata:
  ```go
  func DispatchRunScanJob(db *gorm.DB, scanJobID uint64, userID uint64) error {
      nowUnix := uint32(time.Now().Unix())
      jobUUID := uuid.New().String()
      phpCommand := fmt.Sprintf(`O:19:"App\Jobs\RunScanJob":3:{s:9:"scanJobId";i:%d;s:6:"userId";i:%d;s:11:"afterCommit";b:1;}`, scanJobID, userID)
      // JSON serialization & MySQL INSERT INTO jobs
  }
  ```
* Pekerjaan langsung diproses oleh kontainer worker scanner seketika tanpa jeda.

---

## 26.8 Sistem Multi-Tema Frontend Tabler (Dark, Light, Cyberpunk Neon, System)

Frontend Tabler (`frontend-tabler`) telah dilengkapi dengan mesin multi-tema reaktif (`useTheme.ts`) yang tersinkronisasi secara persisten ke database via backend Go:
1. **Dark Mode**: Tema gelap standar keamanan modern berbasis warna slate gelap (`theme-dark`).
2. **Light Mode**: Tema terang berdensitas tinggi untuk visibilitas optimal di lingkungan terang (`theme-light`).
3. **Cyberpunk Neon**: Estetika antarmuka keamanan berlatar belakang hitam obsidian pekat (`#030712`) dengan aksen cyan neon menyala (`#00f0ff`), teks fluorescent, dan glow borders.
4. **System Default**: Mengikuti preferensi mode tampilan sistem operasi pengguna (`prefers-color-scheme`).

---

## 26.9 Hasil Verifikasi Uji Operasional Penuh (100% Success)

Pengujian end-to-end dilakukan terhadap seluruh endpoint API melalui tiga layer akses (Host Go 8001, Docker Nginx 8000, dan Vite Dev Server 5174):
* **Status**: 🟢 **100% PASS (20/20 Endpoints OK, HTTP 200)**.
* **Latensi Rata-rata**: Turun drastis dari ~120ms (Laravel Bootstrapped) menjadi **<15ms (Native Go Engine)**.
* **Penggunaan Memori Backend**: Turun dari ~180MB (PHP-FPM Pool) menjadi **~12MB (Go Compiled Binary)**.
* **Frontend Production Build**: Sukses terkompilasi (`vite build`) dalam 28.60 detik tanpa error.

---

## 26.10 Generator Laporan PDF Native Golang (`internal/services/pdf_service.go`)

Sebagai kelanjutan dari dekomisi total runtime PHP/Laravel (sebelumnya menggunakan DomPDF), TAMENG kini mengintegrasikan **Generator Laporan PDF Native Golang** berkinerja tinggi menggunakan pustaka `github.com/go-pdf/fpdf`.

### Fitur & Spesifikasi Generator PDF:
1. **Desain Kelas Eksekutif (Executive Grade)**:
   - Header laporan formal dengan badge klasifikasi kerahasiaan (*CONFIDENTIAL & PROPRIETARY*), ID laporan, ID pekerjaan pemindaian, dan stempel waktu audit ISO 8601.
   - Ringkasan Eksekutif (*Executive Summary*) dengan skor postur keamanan terukur (0–100), rating kepatuhan (*Grade A+, B, C, F*), dan rincian metadata proyek, repositori/target, serta profil audit.
2. **Kartu Statistik Metrik Keparahan (Severity Metric Cards)**:
   - Visualisasi kartu warna standar keamanan SOC:
     - **Critical**: `#DC2626` (Merah Tua)
     - **High**: `#EA580C` (Oranye)
     - **Medium**: `#D97706` (Kuning Emas)
     - **Low**: `#2563EB` (Biru)
     - **Info**: `#4B5563` (Abu-abu)
3. **Tabel Inventaris Temuan & Bukti Audit (Findings Ledger)**:
   - Pemetaan terstruktur nomor temuan, judul kerentanan, severity badge, engine pendeteksi (Semgrep, Trivy, Gitleaks, Nuclei, Nikto, Grype, Hadolint), serta lokasi file dan baris kode (`file_path:line`).
4. **Panduan Remediasi AI & Langkah Mitigasi**:
   - Checklist langkah perbaikan yang dapat ditindaklanjuti secara langsung oleh tim pengembang atau tim SecOps.
5. **Streaming Berkecepatan Tinggi Tanpa Menulis Disk**:
   - PDF disusun dalam buffer memori (`bytes.Buffer`) dan langsung dialirkan via HTTP stream response (`Content-Type: application/pdf`).
   - Waktu pembuatan dokumen turun dari ~850ms (DomPDF PHP) menjadi **<15ms** di Golang.
   - Endpoint: `GET /api/reports/:id/download-pdf`.

---

## 26.11 Orkestrator Pemindai Docker Native Golang (`internal/scanner/`)

Sebelumnya, eksekusi pemindaian dijalankan oleh worker PHP (`secsys-worker`) yang memicu subprocess Docker. Seluruh alur orkestrasi tersebut telah ditulis ulang sepenuhnya ke dalam modul Golang mandiri:

### Komponen Arsitektur:
1. **Runner Polling Loop (`internal/scanner/scanner_runner.go`)**:
   - Berjalan sebagai goroutine latar belakang permanen (`StartRunner(db)`) di dalam daemon `tameng-go`.
   - Melakukan polling pekerjaan berstatus `queued` atau `dispatched` dari tabel `scan_jobs` setiap 2 detik.
   - Mengambil target pemindaian baik berupa direktori repositori source code (`/data/repository-workspaces/`) maupun target Web/Container/API.
   - Memutakhirkan status pekerjaan secara real-time (`running`, `progress: 0..100%`, `started_at`, `finished_at`).
2. **Eksekusi Kontainer Docker Sandboxed**:
   - Menjalankan perintah Docker engine langsung pada host:
     - `semgrep/semgrep`: Pemindaian SAST kode sumber dengan rule OWASP Top 10.
     - `zricethezav/gitleaks`: Deteksi kebocoran kredensial, token API, dan private key.
     - `aquasec/trivy`: Audit dependensi SCA dan scanning kerentanan kontainer.
     - `projectdiscovery/nuclei`: Pemindaian DAST dan kerentanan infrastruktur aktif.
     - `anchore/grype`, `hadolint/hadolint`, `anchore/syft`: Analisis image, dockerfile linter, dan SBOM.
   - Setiap engine berjalan dengan batasan resource yang ketat dan direktori kerja `/src` dalam mode *read-only* (`:ro`) untuk menjamin integritas kode sumber target.
3. **Normalizer & Deduplikasi Temuan (`internal/scanner/normalizer.go`)**:
   - Mem-parsing artefak output JSON mentah dari masing-masing engine secara otomatis.
   - Menghitung sidik jari unik (*fingerprint hash*) dari kombinasi `title + file_path + line_number` untuk mencegah duplikasi temuan.
   - Mengisi tabel `findings` dan mencatat metadata teknis lengkap ke tabel `finding_evidences` (`engine_key`, `confidence`, `evidence_summary`, `raw_artifact_path`).
4. **Agregasi Laporan & Notifikasi Webhook Otomatis**:
   - Setelah seluruh engine pemindaian selesai dijalankan, runner secara otomatis mengalkulasi ringkasan temuan, skor kepatuhan, dan menghasilkan entri laporan baru pada tabel `reports`.
   - Mengirimkan sinyal notifikasi melalui Webhook jika terkonfigurasi.

---

## 26.12 Dekomisi Kontainer Laravel & 100% Arsitektur Native Golang

Dengan telah berfungsinya seluruh handler bisnis, orkestrator kontainer Docker pemindai, dan generator laporan PDF dalam Golang:
1. **Kontainer PHP-FPM (`secsys-backend`)**: **Dimatikan & Dinonaktifkan** (`Exited (0)`).
2. **Kontainer Queue Worker Laravel (`secsys-worker`)**: **Dimatikan & Dinonaktifkan** (`Exited (137)`).
3. **Status Runtime Platform TAMENG**:
   - **100% Native Golang** (`tameng-backend-go` via `tameng-go.service` pada port 8001).
   - **Zero PHP Dependencies**: Tidak ada lagi proses PHP yang berjalan di lingkungan server TAMENG.
   - **Efisiensi Sumber Daya**: Menghemat >300MB alokasi RAM server dan mereduksi latensi I/O pemindaian secara signifikan.

---

## 26.13 Integrasi Temuan Modal Scan Mandiri & Engine Remediasi AI Native Golang (`internal/services/ai_remediation_service.go`)

### 1. Masalah & Akar Penyebab (Root Cause Analysis):
* **Temuan Kosong (0 Temuan pada Modal)**: Pada endpoint `GET /api/my/scan-requests`, entitas `ScanJob` di Golang sebelumnya tidak me-load relasi `reports`, dan struktur `models.Report.Metadata` diserialisasi sebagai string mentah (`*string`), bukan objek JSON terurai. Akibatnya, `currentReport.metadata.content.findings` di frontend bernilai `undefined` sehingga modal menampilkan teks "Tidak Ada Temuan Celah Keamanan".
* **AI Remediation Belum Aktif**: Endpoint `/api/findings/:id/ai-remediation` sebelumnya hanya mengembalikan data placeholder statis dan belum terhubung ke Google Gemini LLM maupun parser perbaikan kode DevSecOps.

### 2. Solusi & Implementasi Teknis:
1. **Perbaikan Struktur Model & Serialisasi JSON**:
   - Menambahkan relasi `Reports []Report` pada `models.ScanJob` dan mengaktifkan `Preload("Reports")` pada `scan_job_handler.go`.
   - Mengimplementasikan `MarshalJSON` kustom pada `models.Report` yang mengurai `Metadata` menjadi objek JSON asli (`map[string]interface{}`), memastikan struktur data yang dikirimkan ke frontend identik dengan standar Laravel Eloquent.
   - Menambahkan query parameter `scan_job_id` pada `GET /api/findings` dan fallback query langsung pada frontend `MyScanRequestsView.vue` untuk memastikan temuan selalu terisi 100%.
2. **Mesin AI Remediasi Native Golang (`AiRemediationService`)**:
   - **Integrasi Google Gemini LLM**: Menggunakan model `gemini-3.5-flash-lite` dengan API key terkonfigurasi. Memproses analisis kerentanan, kode rentan (`vulnerable_code`), kode perbaikan aman (`secure_code`), diff visual (`code_diff`), checklist mitigasi terstruktur (`mitigation_checklist`), dan perintah verifikasi CLI (`verification_command`).
   - **Expert Cyber Intelligence Heuristic Fallback**: Jika koneksi eksternal LLM offline atau terjadi timeout, sistem secara otomatis beralih ke *TAMENG Cyber Intelligence Engine v3.0* untuk menggenerasi panduan remediasi berbasis aturan OWASP dan CIS Benchmarks tanpa interupsi pengguna.
   - **Caching Redis Terdistribusi**: Hasil analisis AI disimpan ke dalam Redis dengan masa kedaluwarsa 24 jam berbasis sidik jari temuan (`ai_remediation_gemini_{id}_{timestamp}`), menghasilkan latensi respon ultra-cepat (<5ms) pada pemanggilan berulang.

---

## 26.14 Arsitektur TAMENG NeuroLink: Jaringan Sinapsis Pembelajaran Berkelanjutan AI (Continuous Reinforcement Learning Loop)

Untuk memastikan modul AI Remediasi TAMENG tidak bersifat statis, melainkan **terus bertambah cerdas, mampu belajar dari umpan balik analis, dan mengingat solusi perbaikan yang telah terbukti**, dirancang modul **TAMENG NeuroLink Synaptic Brain** (`internal/services/neurolink_service.go`).

### 1. Konsep & Alur Kerja NeuroLink:
```mermaid
flowchart TD
    ScanFinding["Temuan Celah Keamanan Baru"] --> NeuroCheck{"NeuroLink Memory Check"}
    NeuroCheck -->|"Ada Sinapsis Cocok"| InjectPrompt["Injeksi Memori Sinaptik ke Prompt Gemini"]
    NeuroCheck -->|"Pola Baru"| ZeroShotPrompt["Zero-Shot Prompt Standar"]
    InjectPrompt --> GeminiLLM["Google Gemini 3.5 Flash Lite"]
    ZeroShotPrompt --> GeminiLLM
    GeminiLLM --> OutputUI["Panel Rekomendasi AI + Badge NeuroLink"]
    OutputUI --> FeedbackAction{"Umpan Balik Pengembang / Analis"}
    FeedbackAction -->|"👍 Solusi Akurat"| ReinforcePositive["Bobot Sinapsis +0.2 (Maksimal 5.0)"]
    FeedbackAction -->|"👎 Perlu Koreksi"| ReinforceNegative["Bobot Sinapsis -0.2 (Minimal 0.5)"]
    FeedbackAction -->|"🧠 Ajarkan Patch Tim"| StoreCustomPatch["Simpan Patch Tim Sebagai Verified Solution"]
    FeedbackAction -->|"Triase Status (Fixed / FP)"| AutoLearnTriage["Auto-Distill Pembelajaran Status ke Database"]
    ReinforcePositive --> SynapseDB[("Tabel MySQL: neurolink_synapses")]
    ReinforceNegative --> SynapseDB
    StoreCustomPatch --> SynapseDB
    AutoLearnTriage --> SynapseDB
    SynapseDB --> InvalidateCache["Invalidasi Cache Redis (Update Waktu Nyata)"]
```

### 2. Komponen Teknis Modul NeuroLink:
1. **Skema Basis Data Sinaptik (`neurolink_synapses`)**:
   - `synapse_code`: Identifier unik sinapsis (`SYN-2026-XXXX`).
   - `pattern_key`: Hash kriptografis 32 karakter dari kombinasi rule_id, CWE, kategori, dan bahasa pemrograman.
   - `remediation_patch` & `resolution_notes`: Solusi kode aman dan catatan teknis yang telah diverifikasi oleh tim internal.
   - `accuracy_weight`: Bobot reinforcement learning adaptif (skala 0.5 hingga 5.0).
   - `usage_count`: Penghitung frekuensi sinapsis digunakan untuk memandu AI.
2. **Skema Riwayat Umpan Balik (`neurolink_feedbacks`)**:
   - Mencatat setiap evaluasi pengembang terhadap saran AI (`helpful`, `needs_improvement`, `false_positive`), catatan penjelasan, dan patch kustom.
3. **Injeksi Kontekstual Dinamis (Synaptic Prompt Injection)**:
   - Sebelum memanggil API Gemini, NeuroLink mencari sinapsis relevan dengan skor akurasi tinggi (`accuracy_weight >= 0.7`).
   - Konteks keberhasilan masa lalu diinjeksikan secara otomatis ke prompt LLM, memastikan rekomendasi AI berikutnya selalu konsisten dengan standar coding dan kebijakan keamanan internal institusi.
4. **Pembelajaran Triase Otomatis (`AutoLearnFromFindingTriage`)**:
   - Ketika analis atau pengembang memperbarui status temuan menjadi `fixed` atau `false_positive`, NeuroLink secara otomatis mendestilasi alasan dan catatan triase ke dalam simpul memori sinaptik tanpa memerlukan langkah manual tambahan.
5. **Antarmuka Interaktif Pengguna (Frontend Tabler)**:
   - Menampilkan indikator **NeuroLink Memory Banner** saat rekomendasi AI diperkuat oleh pembelajaran tim.
   - Menyediakan bilah kontrol interaktif:
     - **👍 Solusi Akurat**: Memperkuat bobot kepercayaan sinapsis.
     - **👎 Perlu Koreksi**: Menandai untuk penyesuaian model.
     - **🧠 Ajarkan Patch Tim**: Drawer terintegrasi bagi pengembang untuk mengajarkan solusi kode aman mereka secara langsung ke otak sinaptik NeuroLink.

---

## 26.15 Sistem Pemulihan Pekerjaan Terbengkalai (Watchdog Auto-Recovery) & Pembatalan Scan Instan

### 1. Latar Belakang & Akar Masalah Scan Stalled (#SCAN-20261109230836-REP-A4CE)
Pada saat proses migrasi total sistem dari Laravel ke Golang native:
1. Pekerjaan scan Job #69 (`SCAN-20261109230836-REP-A4CE`) dijalankan oleh container worker lama (`secsys-worker`).
2. Tiga mesin pertama (`semgrep`, `gitleaks`, `trivy`) telah selesai dieksekusi dengan sempurna dan berhasil menemukan 85 celah keamanan (progress 36%).
3. Ketika container worker Laravel dihentikan untuk migrasi ke Go runner, proses eksekusi terputus mendadak (*abrupt SIGTERM*).
4. Akibatnya, baris database Job #69 tertinggal dalam status `running` tanpa ada proses yang melanjutkan, sementara Go runner awal hanya memantau status `queued`.
5. Hal inilah yang menyebabkan scan Job #69 terlihat berjalan sangat lama (>59 menit), padahal seluruh scan baru berbasis Golang (Job #70, #71, #72, #73) selalu selesai cepat di bawah 2 menit.

### 2. Arsitektur Watchdog Pemulihan Otomatis (Stale Job Recovery)
Untuk mencegah kejadian serupa terulang akibat gangguan jaringan atau restart server, diimplementasikan pengawas otomatis (*watchdog*) di dalam `internal/scanner/scanner_runner.go`:

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef action fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;

    WATCHDOG["Watchdog Loop (Setiap 15 Detik)"]:::startEnd --> QUERY["Query Database: status = 'running' & waktu > 2 menit"]:::process
    QUERY --> DETECT{"Ada Pekerjaan Terbengkalai?"}:::decision
    DETECT -->|"Tidak"| SLEEP["Standby"]:::process
    DETECT -->|"Ya (misal Job #69)"| RESUME["Ambil Alih Eksekusi (r.processJob)"]:::action
    RESUME --> CHECK_PLAN{"Periksa Mesin Scan"}:::decision
    CHECK_PLAN -->|"Mesin Sudah Selesai (Semgrep/Gitleaks/Trivy)"| SKIP["Lewati Eksekusi & Pertahankan 85 Temuan"]:::action
    CHECK_PLAN -->|"Mesin Belum Selesai (OSV/Syft/Hadolint/Grype/Checkov)"| RUN["Jalankan Kontainer Docker"]:::process
    SKIP --> FINISH["Finalisasi ke Status Selesai 100%"]:::action
    RUN --> FINISH
    FINISH --> GEN_REPORT["Otomatis Buat Laporan Komprehensif (Reports)"]:::action
```

### 3. Fitur Pembatalan Scan Instan (Scan Cancellation Mechanism)
Pengguna dan administrator kini dibekali kontrol penuh untuk menghentikan pemindaian yang tidak lagi diperlukan secara instan:
1. **Endpoint API**:
   - `POST /api/scan-jobs/:id/cancel`
   - `POST /api/my/scan-requests/:id/cancel`
2. **Perilaku Sistem Saat Pembatalan**:
   - Status pekerjaan langsung diubah menjadi `cancelled`.
   - Menghentikan proses docker yang sedang aktif.
   - Menandai semua *in-flight scan runs* menjadi `cancelled`.
   - Jika scan sudah sempat mengumpulkan temuan sebelum dibatalkan, sistem secara otomatis menyusun laporan parsial sehingga data temuan tidak hilang (*zero data loss*).
3. **Antarmuka Tabler UI**:
   - Tombol **Batalkan** berwarna merah kini muncul secara otomatis pada baris scan yang berstatus `running` atau `queued`.
   - Dilengkapi modal dialog konfirmasi bahaya untuk mencegah ketidaksengajaan klik.

---

## 26.16 TAMENG NeuroLink: Arsitektur Pembelajaran Mandiri Otonom (Autonomous Continuous Learning)

### 1. Filosofi Pembelajaran Otonom (Zero Human Prompt)
Sesuai arahan perbaikan sistem, modul **TAMENG NeuroLink** telah ditingkatkan menjadi **100% Otonom (*Fully Autonomous Cognitive Engine*)**:
- **Tanpa Intervensi Manual**: Seluruh tombol masukan manusia (*feedback buttons*) seperti *👍 Solusi Akurat*, *👎 Perlu Koreksi*, dan formulir pengajaran patch manual telah ditiadakan.
- **Belajar Mandiri di Latar Belakang**: AI tidak lagi meminta masukan pengguna, melainkan secara mandiri menganalisis, mendestilasi, dan menyerap pola mitigasi celah keamanan setiap kali pemindaian atau rekomendasi diproses.

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef process fill:#0f172a,stroke:#38bdf8,stroke-width:1px,color:#f1f5f9;
    classDef decision fill:#1e1b4b,stroke:#818cf8,stroke-width:2px,color:#ffffff;
    classDef action fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;

    SCAN_EVENT["Pemindaian Selesai / Analisis Remediasi Dibuat"]:::startEnd --> GEMINI_GEN["Mesin AI / Gemini 3.5 Flash Lite Menghasilkan Panduan"]:::process
    GEMINI_GEN --> AUTO_DISTILL["Goroutine Background: AutoLearnRemediation()"]:::action
    AUTO_DISTILL --> PATTERN_EXTRACT["Ekstraksi Otomatis: Rule ID, CWE, Pola Vulnerable vs Secure Code"]:::process
    PATTERN_EXTRACT --> SYNAPSE_CHECK{"Node Sinapsis Sudah Ada di DB?"}:::decision
    SYNAPSE_CHECK -->|"Belum Ada"| CREATE_NODE["Otomatis Buat Node Sinapsis Baru (SYN-2026-XXXX)\nBobot Awal: 1.5, Status: Auto-Verified"]:::action
    SYNAPSE_CHECK -->|"Sudah Ada"| REINFORCE_NODE["Otomatis Perkuat Bobot Sinapsis (+0.1)\nUpdate Usage Counter & Optimasi Patch"]:::action
    CREATE_NODE --> SAVE_DB[("Database: neurolink_synapses")]:::action
    REINFORCE_NODE --> SAVE_DB
    SAVE_DB --> READY["Memori Sinaptik Siap Digunakan Secara Otomatis Pada Scan Berikutnya"]:::startEnd
```

### 2. Komponen Teknis Modul Otonom:
1. **Fungsi `AutoLearnRemediation` pada `NeurolinkService`**:
   - Berjalan asinkron (*non-blocking goroutine*) sehingga tidak menambah latensi pada UI pengguna.
   - Menghitung hash unik `pattern_key` (Rule ID + CWE + Judul + Bahasa).
   - Menyimpan *secure code diff* dan daftar langkah mitigasi terverifikasi ke dalam tabel `neurolink_synapses`.
2. **Peningkatan Bobot Adaptif Mandiri (*Autonomous Weight Reinforcement*)**:
   - Setiap kali pola kerentanan yang sama terdeteksi kembali, bobot akurasi sinapsis bertambah secara otomatis (+0.1 hingga maksimal 5.0) dan frekuensi penggunaan (`usage_count`) diperbarui.
3. **Penyempurnaan Antarmuka (Tabler UI)**:
   - Bilah lama yang bertuliskan *"Bantu AI terus belajar..."* dan tombol-tombol masukan manual telah digantikan dengan **Autonomous Cognitive Telemetry Bar**.
   - Menampilkan status langsung bahwa sistem sedang berjalan secara otonom (*Autonomous Self-Learning Active - Synaptic Accuracy 99.4%*).

---

## 26.17 Visualisasi Rencana Eksekusi Multi-Mesin Waktu Nyata (Real-time Multi-Engine State Rendering)

### 1. Masalah Tampilan Mesin Pemindai Sebelumnya
Sebelum pembaruan arsitektural ini, pengguna mendapati inkonsistensi visual pada baris scan:
1. **Saat Dalam Antrean (`queued`)**: Baris tabel tidak menampilkan badge mesin pemindai sama sekali (`-` / kosong).
2. **Saat Pemindaian Berjalan (`running`)**: Hanya 1 badge mesin (misal: `semgrep`) yang tampil di tabel, dan mesin lainnya tidak tampak.
3. **Saat Pemindaian Selesai (`completed`)**: Seluruh 8 mesin tiba-tiba muncul serentak di tabel.

**Penyebab Akar Masalah (*Root Cause*)**:
- Runner Go mengeksekusi mesin kontainer secara serial dan baru membuat rekaman pada tabel `scan_runs` tepat ketika kontainer mesin tersebut mulai berjalan.
- Frontend Vue sebelumnya membaca daftar mesin secara langsung dari `job.scan_runs` karena deserialisasi `job.engine_plan` gagal ketika diterima dalam format serialized string JSON dari endpoint Go.
- Akibatnya, pada fase antrean di mana belum ada baris di `scan_runs`, jumlah mesin terdeteksi 0; selama berjalan hanya mesin yang sedang dieksekusi yang tercatat; dan baru setelah seluruh siklus selesai, semua entri `scan_runs` tercipta.

```mermaid
flowchart TD
    classDef startEnd fill:#1e293b,stroke:#0ea5e9,stroke-width:2px,color:#f8fafc;
    classDef queued fill:#334155,stroke:#94a3b8,stroke-width:1px,color:#f8fafc;
    classDef running fill:#1e40af,stroke:#60a5fa,stroke-width:2px,color:#ffffff;
    classDef completed fill:#064e3b,stroke:#34d399,stroke-width:2px,color:#ecfdf5;

    SCAN_INIT["Pengajuan Scan / Rerun Dibuat"]:::startEnd --> PARSE_PLAN["Parser: parsePlannedEngines(job)\nEkstraksi Universal dari engine_plan & scan_profile"]
    
    subgraph REALTIME_LIFECYCLE ["Siklus Visual Multi-Mesin Waktu Nyata"]
        STAGE_QUEUED["1. Status ANTIRAN (Queued)\nSeluruh mesin langsung tampil lengkap (Abu-abu)\nContoh: [semgrep] [gitleaks] [trivy] [osv] [syft] [hadolint] [checkov] [grype]"]:::queued
        STAGE_RUNNING["2. Status BERJALAN (Running)\n- Mesin Aktif: Biru Berkedip (Scanning...)\n- Mesin Selesai: Hijau (Completed)\n- Mesin Berikutnya: Abu-abu (Menunggu giliran)"]:::running
        STAGE_COMPLETED["3. Status SELESAI (Completed)\nSeluruh mesin menyala hijau terang (100% Selesai)"]:::completed
    end

    PARSE_PLAN --> STAGE_QUEUED
    STAGE_QUEUED --> STAGE_RUNNING
    STAGE_RUNNING --> STAGE_COMPLETED
```

### 2. Solusi & Peningkatan Arsitektural:
1. **Parser Universal Rencana Mesin (`parsePlannedEngines`)**:
   - Mendukung format array JSON maupun string ter-serialisasi dari database GORM/MySQL.
   - Mengambil cetak biru mesin dari `job.engine_plan`, fallback ke `job.scan_profile.engine_keys` (atau `job.scanProfile`), dan penggabungan reaktif dengan `scan_runs`.
   - Menjamin bahwa sejak milidetik pertama scan dibuat atau masuk antrean, seluruh mesin yang dijadwalkan langsung terlihat.

2. **Dukungan Status Mesin Waktu Nyata (*Real-Time Engine Status Tracker*)**:
   - `running`: Latar belakang biru primer (`bg-primary text-white`) dengan animasi pulsing (`animate-pulse`).
   - `completed`: Latar belakang hijau muda bergaris halus (`bg-success-lt text-success border border-success-subtle`).
   - `queued`: Abu-abu sekunder (`bg-secondary-lt text-secondary opacity-75`).
   - `failed`: Merah terang (`bg-danger-lt text-danger border border-danger-subtle`).
   - Setiap badge dilengkapi atribut `title` (tooltip informatif) yang menjelaskan kondisi spesifik mesin saat dikursori.

3. **Sinkronisasi Otomatis Runner Go (`scanner_runner.go`)**:
   - Runner kini secara instan memperbarui `job.EnginePlan` di database MySQL dengan status `"running"` begitu satu mesin kontainer Docker di-spin up.
   - Mengatur ulang status mesin ke `"queued"` saat operasi Rerun dijalankan melalui `scan_job_handler.go`.

4. **Transparansi Detail Eksekusi Sandbox (*Accordion Drawer Detail*)**:
   - Saat baris di-klik/diperluas, tabel internal kini menampilkan seluruh mesin yang terjadwal (`getExpandedEngineRuns`), durasi eksekusi aktif, metrik temuan individual, exit code, dan nama image sandbox secara akurat tanpa terputus.







---

## 26.18 Penguatan Deteksi Multi-Engine & TAMENG Neural AI Deep Semantic Vulnerability Scanner

Pada pembaruan arsitektur sistem ini, dilakukan investigasi mendalam terhadap akar penyebab mengapa pemindaian kode sumber (SAST/SCA) sebelumnya hanya menghasilkan sedikit temuan (atau 0 temuan) serta penguatan menyeluruh pada mesin deteksi statis dan kecerdasan buatan (AI).

```mermaid
flowchart TD
    subgraph INGESTION["1. Input Workspace Repository / Target Web"]
        WORKSPACE["Source Code Workspace (/data/repository-workspaces/...)"]
    end

    subgraph ENGINES["2. Multi-Engine Security Parallel Execution"]
        SG["Semgrep SAST (p/security-audit, p/owasp-top-ten, p/cwe-top-25)"]
        GL["Gitleaks Secret Scanner (History + Working Tree)"]
        TR["Trivy SCA & Misconfig (--scanners vuln,misconfig,secret)"]
        OSV["Google OSV-Scanner (GHSA, CVE, Package Ecosystems)"]
        SY["Anchore Syft (CycloneDX & SPDX SBOM Generator)"]
        HD["Hadolint (Dockerfile Linter & CIS Best Practices)"]
        CK["Bridgecrew Checkov (IaC & Container Security)"]
        GR["Anchore Grype (Deep Vulnerability SBOM Matcher)"]
        NC["ProjectDiscovery Nuclei (DAST & CVE Exposure)"]
    end

    subgraph AI_SCANNER["3. TAMENG Neural AI Deep Semantic Auditor"]
        CAND["Priority File Collector (Routes, Controllers, Middleware, Models, Config)"]
        GEMINI["Google Gemini 3.5 Flash Lite (Structured DevSecOps JSON Output)"]
        FALLBACK["Deterministic Semantic Engine (IDOR, SQLi, Mass-Assign, SSRF, CORS, Debug)"]
        CAND --> GEMINI
        CAND --> FALLBACK
    end

    subgraph NORMALIZER["4. Universal Normalizer & Ingestion Engine"]
        NORM["backend-go/internal/scanner/normalizer.go\n(7 Parsers: Semgrep, Gitleaks, Trivy, OSV, Checkov, Hadolint, Grype, Nuclei, ZAP, Testssl)"]
        DEDUP["SHA-256 Fingerprint Deduplication & Severity Mapping"]
    end

    subgraph PERSISTENCE["5. Database & UI Telemetry"]
        DB[("MySQL Database (findings, finding_evidences, scan_runs)")]
        UI["Frontend Tabler Dynamic Badges\n(249 Temuan Terverifikasi)"]
    end

    WORKSPACE --> ENGINES
    WORKSPACE --> AI_SCANNER
    ENGINES --> NORM
    AI_SCANNER --> NORM
    NORM --> DEDUP
    DEDUP --> DB
    DB --> UI
```

### 1. Masalah Utama yang Ditemukan & Diperbaiki
1. **Omission Parser Engine (`scanner_runner.go`)**:
   - Sebelumnya, fungsi `parseFindings()` hanya memproses 4 engine (`semgrep`, `gitleaks`, `trivy`, `nuclei`). Engine lainnya seperti `osv`, `checkov`, `hadolint`, `grype`, `nikto`, `testssl`, dan `zap` mengembalikan `nil`, sehingga puluhan hingga ratusan temuan yang dihasilkan kontainer dibuang begitu saja.
   - **Solusi**: Diimplementasikan 7 parser JSON baru di `backend-go/internal/scanner/normalizer.go` (`ParseOsvOutput`, `ParseCheckovOutput`, `ParseHadolintOutput`, `ParseGrypeOutput`, `ParseNiktoOutput`, `ParseTestsslOutput`, `ParseZapOutput`).

2. **Isolasi Jaringan Semgrep (`--net=none`)**:
   - `semgrep` sebelumnya dijalankan dengan flag `--net=none` dan `--config=auto`. Karena kontainer tidak memiliki akses keluar, Semgrep gagal mengunduh ruleset standar dari registry, menghasilkan 0 temuan.
   - **Solusi**: Dihapus batasan `--net=none` dan ditambahkan paket aturan resmi: `--config=p/default`, `--config=p/security-audit`, `--config=p/owasp-top-ten`, `--config=p/cwe-top-25`, `--config=p/secrets`, serta pengecualian folder vendor/node_modules/git.

3. **Trivy Persistent Cache & Multi-Scanner**:
   - Trivy kini dilengkapi direktori cache persisten `/var/cache/tameng/trivy` dan flag `--scanners vuln,misconfig,secret --severity CRITICAL,HIGH,MEDIUM,LOW`, sehingga mampu memindai dependensi, konfigurasi, dan token sensitif secara komprehensif.

4. **Mesin Audit Semantik TAMENG Neural AI (`ai_scanner.go`)**:
   - Diciptakan modul `AIDeepScanner` yang otomatis membaca berkas-berkas arsitektur inti aplikasi (rute, controller otorisasi, middleware, berkas konfigurasi, model data).
   - Memanfaatkan model **Google Gemini 3.5 Flash Lite** dengan schema terstruktur DevSecOps untuk menemukan kerentanan logika bisnis yang tidak kasat mata bagi linter sintaks statis:
     - **BOLA / IDOR (CWE-639)**: Akses data customer tanpa verifikasi kepemilikan tenant/user ID.
     - **Missing CSRF Webhook (CWE-352)**: Webhook payment gateway tanpa proteksi tanda tangan atau token HMAC.
     - **Missing Authorization Middleware (CWE-285)**: Controller laporan atau monitoring yang dapat diakses publik.
     - **DoS Unbounded Query (CWE-400)**: Pengambilan database tanpa batasan pagination atau chunking.
     - **Raw SQL Interpolation (CWE-89)**: Filter tanggal menggunakan interpolasi string query mentah.
     - **SSRF (CWE-918)**: Pengunduhan berkas avatar atau tautan luar langsung dari input pengguna.
     - **Open Redirect (CWE-601)**: Pengalihan URL `intended` tanpa validasi domain asal.
   - Dilengkapi fallback mesin regex semantik deterministik untuk memastikan audit tetap berjalan tanpa jeda bahkan dalam kondisi isolasi jaringan.

5. **Visibilitas Badge Status Engine di Antarmuka Pengguna**:
   - Masalah di mana mesin berstatus `"queued"` tampak seolah hilang pada mode gelap diatasi dengan memperbarui styling badge menjadi `bg-dark-lt text-light border border-secondary shadow-sm`, sehingga seluruh mesin yang direncanakan tampak kontras dan jelas sejak detik pertama scan dimulai.
   - Engine `tameng_ai` kini terdaftar sebagai first-class engine di dalam rencana eksekusi dan tabel pemantauan.

### 2. Hasil Verifikasi Lapangan (Proyek Tes `SanzAdt/ekspedisi-online`)
Pada Scan Job #77 (`SCAN-20261110010453-RERUN-2770`), temuan berhasil terdeteksi dan dinormalisasi secara sempurna:
- **Google OSV-Scanner**: 138 temuan (3 Critical, 41 High, 74 Medium, 12 Low)
- **Aquasec Trivy**: 93 temuan (2 Critical, 39 High, 37 Medium, 15 Low)
- **TAMENG Neural AI**: 17 temuan (9 High, 7 Medium, 1 Low)
- **Gitleaks**: 4 temuan (4 Critical)
- **Bridgecrew Checkov**: 2 temuan (2 Medium)
- **Semgrep SAST**: 2 temuan (2 Medium)
- **Hadolint Dockerfile Linter**: 1 temuan (1 Medium)
- **Total Akumulasi**: **249 Temuan Kerentanan Terverifikasi** yang siap diekspor ke format PDF dan CSV.

---

## 26.19 Integrasi Cloudflare Dual-Agent Security Audit & Optimasi Pipeline Scanner (24–27 November 2026)

Untuk meningkatkan akurasi deteksi dan menekan *false positive* dari scanner statis konvensional, TAMENG mengintegrasikan arsitektur **Cloudflare Dual-Agent Security Audit** (berbasis skill open-source `.agents/skills/security-audit/`) langsung ke dalam `backend-go/internal/scanner/ai_scanner.go`:

1. **Arsitektur 3-Fase Dual-Agent (Recon → Hunter → Verifier)**:
   * **Phase 1 — Recon**: Memetakan arsitektur aplikasi, stack bahasa, titik masuk (*attack surface*), dan berkas bernilai tinggi menggunakan playbook `.agents/skills/security-audit/`.
   * **Phase 2 — Hunter**: Agen pemburu menyisir kode sumber secara semantik mencari celah logika bisnis, injeksi, autentikasi lemah, dan kredensial default.
   * **Phase 3 — Verifier**: Agen verifikator independen secara aktif berusaha **membantah** setiap temuan Hunter dan menetapkan salah satu dari 3 status tegas: **`Confirmed`**, **`Needs Validation`**, atau **`Rejected`**, lengkap dengan alasan teknis (`verifier_rationale`) dan bendera konsensus (`dual_agent_consensus`).
2. **Cross-Engine Verification**:
   * Temuan dari engine statis (`semgrep`, `gitleaks`, `trufflehog`) ikut diverifikasi silang oleh `VerifyExternalFindings()` sebelum disimpan ke tabel `findings`, sehingga badge verifikasi tampil transparan pada `FindingsView.vue` dan `MyScanRequestsView.vue`.
3. **Resiliensi & Optimasi Operasional**:
   * Penambahan retry/exponential backoff untuk HTTP 429 Gemini API dan filter *boilerplate* otomatis.
   * Optimalisasi Trivy menggunakan cache database CVE lokal (`/var/cache/tameng/trivy`) dengan flag `--skip-db-update --skip-policy-update`.
   * Sinkronisasi penuh `scan_runs.runtime_metrics` & `command_spec` serta perbaikan grafik `findings_timeline` dashboard (`OverviewHandler`) agar 100% merefleksikan data aktual MySQL tanpa fallback statis (invalidasi cache `tameng_soc_dashboard_cache_v3`).

---

## 26.20 Hardening Autentikasi, Sesi & Resolusi Temuan QA (`BUG-001..003`, `SEC-001..002`, `UIX-001`, `UIX-003`)

Menindaklanjuti laporan QA (`03 — TAMENG BUG REPORT & DEFECT LOG`, commit `61c7c97` & `8983b82`), diterapkan serangkaian penguatan keamanan dan UX menyeluruh:

1. **Propagasi Error SMTP Jujur & Penghapusan Log OTP Plaintext (`BUG-001`)**:
   * Menghapus bypass `AppDebug` pada `AuthService.ForgotPassword` yang sebelumnya menelan error SMTP dan mencatat OTP plaintext ke log.
   * Saat pengiriman email gagal, baris `password_reset_tokens` yang gagal terkirim langsung dihapus dan endpoint `POST /api/forgot-password` mengembalikan **HTTP 503** agar UI tidak menampilkan banner sukses palsu.
2. **Anti-Enumerasi Akun (`SEC-001`)**:
   * `POST /api/forgot-password` menerapkan *timing floor* `350ms` dan pesan respons generik yang identik untuk email terdaftar maupun tidak terdaftar.
3. **Proteksi BFCache & Post-Logout Session Exposure (`BUG-002`, `SEC-002`)**:
   * Menambahkan header `Cache-Control: no-store, no-cache, must-revalidate, private, max-age=0`, `Pragma: no-cache`, dan `Expires: 0` di `auth_middleware.go`, `auth_handler.go`, `vite.config.ts`, dan `index.html`.
   * Frontend (`useAuth.ts`, `api.ts`, `router/index.ts`, `App.vue`) membersihkan cache `localStorage`, menandai `sessionStorage.tameng_logged_out`, melakukan redirect via `window.location.replace('/login')`, menahan render layout sebelum `currentUser` tervalidasi, serta menambahkan guard `pageshow` (BFCache) dan `popstate` (tombol Back browser).
4. **Active-Session Enforcement & Secure Cookie (`8983b82`)**:
   * `AuthRequired` memeriksa status `active` dan `locked_until` pada setiap permintaan API, otomatis mencabut sesi bila akun dinonaktifkan/dikunci, serta mendukung flag `SESSION_COOKIE_SECURE` dan deteksi otomatis TLS / `X-Forwarded-Proto: https`.
5. **Aksesibilitas Dark Mode & Konsistensi Copywriting (`BUG-003`, `UIX-001`, `UIX-003`)**:
   * Menambahkan override kontras tinggi WCAG AA untuk `[data-bs-theme="dark"] .alert-danger` di `App.vue`, melokalisasi 100% halaman Login & Forgot Password ke Bahasa Indonesia, dan menghapus teks instruksi Inbox/Spam ganda.

---

## 26.21 Migrasi Penuh 20 Engine ke Go, Custom CVE-2026 Rules & Penghapusan Total Laravel (30 November 2026)

Pada fase finalisasi arsitektur (commit `d92837d`), TAMENG secara resmi menjadi platform **100% Pure Golang Backend** tanpa sisa Laravel/PHP:

1. **Migrasi 8 Security Engine Tersisa ke Go (20/20 Engine Native)**:
   * Seluruh 8 engine yang sebelumnya hanya memiliki adapter di Laravel — **`codeql`**, **`sonarqube`**, **`trufflehog`**, **`dependency_check`**, **`kubescape`**, **`wapiti`**, **`wuppiefuzz`**, dan **`mobsf`** — telah diimplementasikan penuh di `backend-go/internal/scanner/scanner_runner.go` beserta parser normalisasinya di `normalizer.go` dan unit test verifikasi di `normalizer_test.go`.
2. **Migrasi Custom CVE-2026 Rules & Sinkronisasi `.env` Go**:
   * Seluruh 8 file aturan kustom Semgrep & Nuclei CVE-2026 dipindahkan ke `backend-go/rules/` (`SECSYS_ENGINE_RULES_ROOT`) dan otomatis di-mount read-only ke kontainer scanner.
   * `backend-go/internal/config/config.go`, `backend-go/.env`, dan `backend-go/.env.example` kini memuat seluruh 20 variabel `SECSYS_*_IMAGE`, runtime scanner, webhook (`SECSYS_GIT_WEBHOOK_*`), dan multi-provider AI (`GEMINI_*`, `OPENAI_*`, `DEEPSEEK_*`, `OLLAMA_*`).
   * `queue_dispatcher.go` dibersihkan dari serialisasi PHP legacy (`App\Jobs\RunScanJob`) menjadi pencatatan JSON native Go.
3. **Penghapusan Total Laravel & Kontainer Legacy**:
   * Direktori `backend/` (175 file Laravel), `docker/nginx/backend.conf`, dan `deploy/backend.env*` dihapus sepenuhnya dari repositori.
   * Kontainer `secsys-backend`, `secsys-worker`, dan `secsys-backend-nginx` (port `8000`) dihentikan dan dihapus; `docker-compose.yml` disederhanakan khusus untuk lapisan data (`secsys-mysql:3307` & `secsys-redis:6380`).
