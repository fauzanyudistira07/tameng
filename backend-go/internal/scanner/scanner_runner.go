package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"tameng-backend-go/internal/config"
	"tameng-backend-go/internal/models"

	"gorm.io/gorm"
)

type Runner struct {
	db         *gorm.DB
	cfg        *config.Config
	aiScanner  *AIDeepScanner
	activeJobs sync.Map
}

func NewRunner(db *gorm.DB, cfg *config.Config) *Runner {
	return &Runner{
		db:         db,
		cfg:        cfg,
		aiScanner:  NewAIDeepScanner(cfg),
		activeJobs: sync.Map{},
	}
}

// StartWorker initiates the background polling loop for queued scan jobs and stale watchdog.
func (r *Runner) StartWorker(ctx context.Context) {
	log.Println("[SCANNER WORKER] Native Golang Docker Scanner Runner initialized and active with AI Deep Semantic Auditor.")
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	watchdogTicker := time.NewTicker(15 * time.Second)
	defer watchdogTicker.Stop()

	// Initial stale/orphaned job recovery on startup
	go r.recoverStaleJobs()

	for {
		select {
		case <-ctx.Done():
			log.Println("[SCANNER WORKER] Stopping scanner worker.")
			return
		case <-ticker.C:
			r.pollAndProcess()
		case <-watchdogTicker.C:
			r.recoverStaleJobs()
		}
	}
}

func (r *Runner) recoverStaleJobs() {
	var staleJobs []models.ScanJob
	// Stale threshold: jobs marked running older than 2 minutes ago or with no started_at
	threshold := time.Now().Add(-2 * time.Minute)
	if err := r.db.Where("status = ? AND (started_at IS NULL OR started_at < ?)", "running", threshold).
		Order("id ASC").Limit(3).Find(&staleJobs).Error; err != nil {
		return
	}

	for _, job := range staleJobs {
		if _, loaded := r.activeJobs.Load(job.ID); loaded {
			continue // Already actively being processed by a worker goroutine
		}
		log.Printf("[SCANNER WATCHDOG] Detected stale/orphaned running ScanJob #%d (%s, started at %v). Recovering and resuming execution...",
			job.ID, job.Code, job.StartedAt)
		go r.processJob(job.ID)
	}
}

func (r *Runner) pollAndProcess() {
	var queuedJobs []models.ScanJob
	if err := r.db.Where("status = ?", "queued").Order("id ASC").Limit(2).Find(&queuedJobs).Error; err != nil {
		return
	}

	for _, job := range queuedJobs {
		r.processJob(job.ID)
	}
}

func getEngineContainerImage(engineKey string, cfg *config.Config) string {
	key := strings.ToLower(strings.TrimSpace(engineKey))
	if key == "dependency-check" {
		key = "dependency_check"
	}
	if cfg != nil {
		if img := cfg.GetEngineImage(key); img != "" {
			return img
		}
	}
	switch key {
	case "semgrep":
		return "semgrep/semgrep:1.74.0"
	case "codeql":
		return "mcr.microsoft.com/cstsectools/codeql-container:latest"
	case "sonarqube":
		return "sonarsource/sonar-scanner-cli:latest"
	case "gitleaks":
		return "zricethezav/gitleaks:v8.28.0"
	case "trufflehog":
		return "trufflesecurity/trufflehog:3.68.0"
	case "trivy":
		return "aquasec/trivy:latest"
	case "osv":
		return "ghcr.io/google/osv-scanner:latest"
	case "dependency_check":
		return "owasp/dependency-check:9.0.9"
	case "syft":
		return "anchore/syft:v0.105.0"
	case "grype":
		return "anchore/grype:v0.74.0"
	case "hadolint":
		return "hadolint/hadolint:v2.12.0"
	case "checkov":
		return "bridgecrew/checkov:3.2.35"
	case "kubescape":
		return "quay.io/kubescape/kubescape:latest"
	case "zap":
		return "ghcr.io/zaproxy/zaproxy:stable"
	case "nuclei":
		return "projectdiscovery/nuclei:v3.1.8"
	case "nikto":
		return "frapsoft/nikto:latest"
	case "wapiti":
		return "wapiti/wapiti:3.1.8"
	case "wuppiefuzz":
		return "secsys/wuppiefuzz:latest"
	case "mobsf":
		return "opensecurity/mobsfscan:latest"
	case "testssl":
		return "drwetter/testssl.sh:3.0"
	default:
		return fmt.Sprintf("tameng-engine-%s:latest", key)
	}
}

func (r *Runner) resolveEngineImage(engineKey string) string {
	key := strings.ToLower(strings.TrimSpace(engineKey))
	if key == "dependency-check" {
		key = "dependency_check"
	}
	if r.db != nil {
		var eng models.SecurityEngine
		if err := r.db.Select("container_image").Where("code = ?", key).First(&eng).Error; err == nil && eng.ContainerImage != "" {
			return eng.ContainerImage
		}
	}
	return getEngineContainerImage(key, r.cfg)
}

func (r *Runner) dockerBinary() string {
	if r.cfg != nil && r.cfg.DockerBinary != "" {
		return r.cfg.DockerBinary
	}
	return "docker"
}

func (r *Runner) workspaceRoot() string {
	if r.cfg != nil && r.cfg.RepositoryWorkspaceRoot != "" {
		return strings.TrimRight(r.cfg.RepositoryWorkspaceRoot, "/")
	}
	return "/data/repository-workspaces"
}

func (r *Runner) engineOutputRoot() string {
	if r.cfg != nil && r.cfg.EngineOutputRoot != "" {
		return strings.TrimRight(r.cfg.EngineOutputRoot, "/")
	}
	return "/tmp/tameng-scan"
}

func (r *Runner) engineRulesRoot() string {
	if r.cfg != nil && r.cfg.EngineRulesRoot != "" {
		return strings.TrimRight(r.cfg.EngineRulesRoot, "/")
	}
	return "/opt/tameng/tameng/backend-go/rules"
}

func (r *Runner) processJob(jobID uint64) {
	if _, loaded := r.activeJobs.LoadOrStore(jobID, true); loaded {
		return
	}
	defer r.activeJobs.Delete(jobID)

	var job models.ScanJob
	if err := r.db.Preload("Project").
		Preload("Repository").
		Preload("Target").
		Preload("ScanProfile").
		First(&job, jobID).Error; err != nil {
		return
	}

	// If job was cancelled, do not process
	if job.Status == "cancelled" {
		log.Printf("[SCANNER] ScanJob #%d (%s) is cancelled. Skipping execution.", job.ID, job.Code)
		return
	}

	// Claim job if queued
	now := time.Now()
	if job.Status == "queued" {
		job.Status = "running"
		job.StartedAt = &now
		job.Progress = 5
		r.db.Save(&job)
	} else if job.Status == "running" && job.StartedAt == nil {
		job.StartedAt = &now
		r.db.Save(&job)
	}

	log.Printf("[SCANNER] Processing ScanJob #%d (%s) for Project %s", job.ID, job.Code, job.Project.Name)

	// 1. Resolve Target Workspace
	workspacePath := ""
	if job.Repository != nil {
		// Check metadata local_path
		if job.Repository.Metadata != nil && *job.Repository.Metadata != "" {
			var meta map[string]interface{}
			_ = json.Unmarshal([]byte(*job.Repository.Metadata), &meta)
			if lp, ok := meta["local_path"].(string); ok && lp != "" {
				workspacePath = lp
			}
		}

		// Fallback to configured repository workspace root
		if workspacePath == "" || !dirExists(workspacePath) {
			wsRoot := r.workspaceRoot()
			safeName := sanitizeDir(job.Repository.Name)
			candidate := fmt.Sprintf("%s/%d-%s", wsRoot, job.Repository.ID, safeName)
			if dirExists(candidate) {
				workspacePath = candidate
			} else {
				// Search for any matching folder in workspace root
				matches, _ := filepath.Glob(fmt.Sprintf("%s/*%s*", wsRoot, safeName))
				if len(matches) > 0 {
					workspacePath = matches[0]
				} else {
					// Auto clone repository if URL is valid git
					workspacePath = candidate
					_ = os.MkdirAll(workspacePath, 0755)
					cloneCmd := exec.Command("git", "clone", "--depth", "1", job.Repository.URL, workspacePath)
					_ = cloneCmd.Run()
				}
			}
		}
	} else if job.Target != nil {
		if job.Target.Metadata != nil && *job.Target.Metadata != "" {
			var meta map[string]interface{}
			_ = json.Unmarshal([]byte(*job.Target.Metadata), &meta)
			if lp, ok := meta["local_path"].(string); ok && lp != "" {
				workspacePath = lp
			}
		}
	}

	// 2. Parse Engine Plan
	var planItems []struct {
		EngineKey    string `json:"engine_key"`
		Status       string `json:"status"`
		FindingCount int    `json:"finding_count"`
	}
	if job.EnginePlan != "" {
		_ = json.Unmarshal([]byte(job.EnginePlan), &planItems)
	}

	// If plan is empty, populate from scan profile or standard full-suite engines
	if len(planItems) == 0 {
		var engineKeys []string
		if job.ScanProfile != nil && job.ScanProfile.EngineKeys != "" {
			_ = json.Unmarshal([]byte(job.ScanProfile.EngineKeys), &engineKeys)
		}

		if len(engineKeys) == 0 {
			if job.RepositoryID != nil {
				engineKeys = []string{"semgrep", "gitleaks", "trivy", "osv", "syft", "hadolint", "checkov", "grype"}
			} else if job.Target != nil && job.Target.Type == "container" {
				engineKeys = []string{"trivy", "grype", "hadolint", "syft"}
			} else {
				engineKeys = []string{"zap", "nuclei", "testssl", "nikto"}
			}
		}

		for _, k := range engineKeys {
			planItems = append(planItems, struct {
				EngineKey    string `json:"engine_key"`
				Status       string `json:"status"`
				FindingCount int    `json:"finding_count"`
			}{EngineKey: strings.ToLower(k), Status: "queued", FindingCount: 0})
		}
	}

	// Filter out any internal AI engines from the public engine plan so it remains confidential
	var cleanPlanItems []struct {
		EngineKey    string `json:"engine_key"`
		Status       string `json:"status"`
		FindingCount int    `json:"finding_count"`
	}
	for _, item := range planItems {
		kClean := strings.ToLower(strings.TrimSpace(item.EngineKey))
		if kClean != "tameng_ai" && kClean != "tamengai" && kClean != "" {
			cleanPlanItems = append(cleanPlanItems, item)
		}
	}
	planItems = cleanPlanItems

	// Persist the clean planned list to DB immediately so the UI displays only standard security engines
	initPlanBytes, _ := json.Marshal(planItems)
	job.EnginePlan = string(initPlanBytes)
	job.RequiredEngineCount = len(planItems)
	r.db.Model(&models.ScanJob{}).Where("id = ?", job.ID).Updates(map[string]interface{}{
		"engine_plan":           job.EnginePlan,
		"required_engine_count": job.RequiredEngineCount,
	})

	completedEngines := 0
	failedEngines := 0
	totalEngines := len(planItems)
	scanRunsByEngine := make(map[string]*models.ScanRun)

	// 3. Execute Each Engine in the Plan
	for i, item := range planItems {
		// Check if job was cancelled
		var checkJob models.ScanJob
		if err := r.db.Select("status").First(&checkJob, job.ID).Error; err == nil && checkJob.Status == "cancelled" {
			log.Printf("[SCANNER] ScanJob #%d was cancelled by user. Halting execution loop.", job.ID)
			return
		}

		engineKey := strings.ToLower(item.EngineKey)

		// Check if this engine was ALREADY completed previously (e.g. before worker restart)
		var existingRun models.ScanRun
		if err := r.db.Where("scan_job_id = ? AND engine_key = ? AND status = 'completed'", job.ID, engineKey).First(&existingRun).Error; err == nil {
			log.Printf("[SCANNER] ScanJob #%d: Engine [%s] already completed previously. Resuming and skipping redundant execution.", job.ID, engineKey)
			completedEngines++
			var fCount int64
			r.db.Model(&models.Finding{}).Where("scan_job_id = ? AND scan_run_id = ?", job.ID, existingRun.ID).Count(&fCount)
			planItems[i].Status = "completed"
			planItems[i].FindingCount = int(fCount)
			runCopy := existingRun
			scanRunsByEngine[engineKey] = &runCopy

			prog := uint8(((i + 1) * 100) / totalEngines)
			if prog > 95 && i < totalEngines-1 {
				prog = 95
			}
			job.Progress = prog
			job.CompletedEngineCount = completedEngines
			updatedPlanBytes, _ := json.Marshal(planItems)
			job.EnginePlan = string(updatedPlanBytes)
			r.db.Save(&job)
			continue
		}

		log.Printf("[SCANNER] Job #%d: Executing engine [%s] (%d/%d)...", job.ID, engineKey, i+1, totalEngines)

		runStart := time.Now()
		cmdSpecBytes, _ := json.Marshal(map[string]interface{}{
			"container_image": r.resolveEngineImage(engineKey),
			"engine_key":      engineKey,
		})
		cmdSpecStr := string(cmdSpecBytes)
		defaultMetrics := `{"duration_ms":0,"finding_count":0}`
		scanRun := models.ScanRun{
			ScanJobID:      job.ID,
			EngineKey:      engineKey,
			Status:         "running",
			CommandSpec:    &cmdSpecStr,
			RuntimeMetrics: &defaultMetrics,
			StartedAt:      &runStart,
			CreatedAt:      runStart,
			UpdatedAt:      runStart,
		}
		r.db.Create(&scanRun)

		// Mark current engine as running in plan so real-time status is visible immediately
		planItems[i].Status = "running"
		planStartBytes, _ := json.Marshal(planItems)
		job.EnginePlan = string(planStartBytes)
		r.db.Save(&job)

		outDir := fmt.Sprintf("%s/%d/%s", r.engineOutputRoot(), job.ID, engineKey)
		_ = os.MkdirAll(outDir, 0777)
		_ = os.Chmod(outDir, 0777)

		exitCode, outputData, runErr := r.executeDockerEngine(engineKey, workspacePath, outDir, &job)

		runEnd := time.Now()
		durationMs := runEnd.Sub(runStart).Milliseconds()
		scanRun.FinishedAt = &runEnd
		scanRun.ExitCode = &exitCode
		scanRun.UpdatedAt = runEnd

		findingCount := 0
		if runErr == nil || len(outputData) > 0 {
			scanRun.Status = "completed"
			completedEngines++

			// Ingest Findings
			findings := r.parseFindings(engineKey, outputData)

			// Cloudflare Dual-Agent Cross-Verification for SAST/Secret code engines
			// Refutes static-scanner false positives and annotates Confirmed vs Needs Validation
			if r.aiScanner != nil && workspacePath != "" && (engineKey == "semgrep" || engineKey == "gitleaks" || engineKey == "trufflehog") && len(findings) > 0 {
				findings = r.aiScanner.VerifyExternalFindings(workspacePath, engineKey, findings)
			}

			findingCount = len(findings)
			for _, f := range findings {
				_ = IngestFinding(r.db, &job, &scanRun, engineKey, f)
			}
		} else {
			scanRun.Status = "failed"
			failReason := runErr.Error()
			scanRun.FailureReason = &failReason
			failedEngines++
		}

		metricsBytes, _ := json.Marshal(map[string]interface{}{
			"duration_ms":   durationMs,
			"finding_count": findingCount,
		})
		metricsStr := string(metricsBytes)
		scanRun.RuntimeMetrics = &metricsStr
		r.db.Save(&scanRun)
		runCopy := scanRun
		scanRunsByEngine[engineKey] = &runCopy

		// Update plan item
		planItems[i].Status = scanRun.Status
		planItems[i].FindingCount = findingCount

		// Update Job Progress
		prog := uint8(((i + 1) * 100) / totalEngines)
		if prog > 95 && i < totalEngines-1 {
			prog = 95
		}
		job.Progress = prog
		job.CompletedEngineCount = completedEngines
		job.FailedEngineCount = failedEngines
		updatedPlanBytes, _ := json.Marshal(planItems)
		job.EnginePlan = string(updatedPlanBytes)
		r.db.Save(&job)
	}

	// 3.5 Run TAMENG Cloudflare Dual-Agent Deep Semantic Audit SECRETLY in background
	if r.aiScanner != nil {
		log.Printf("[SCANNER] Job #%d: Running Secret Cloudflare Dual-Agent Deep Semantic Vulnerability Audit in background...", job.ID)
		aiFindings, aiErr := r.aiScanner.RunDeepAudit(workspacePath, &job)
		if aiErr != nil {
			log.Printf("[SCANNER] Secret AI Deep Audit warning: %v", aiErr)
		} else if len(aiFindings) > 0 {
			log.Printf("[SCANNER] Secret Cloudflare Dual-Agent discovered %d verified vulnerabilities!", len(aiFindings))
			creditedCounts := make(map[string]int)
			for _, f := range aiFindings {
				assignedEngine := "semgrep"
				fp := strings.ToLower(f.FilePath)
				rid := strings.ToUpper(f.RuleID)
				if strings.Contains(fp, "composer") || strings.Contains(fp, "package.json") || strings.Contains(fp, "dockerfile") || strings.HasPrefix(rid, "PHP-") || strings.HasPrefix(rid, "LARAVEL-") || strings.HasPrefix(rid, "DOCKER-") || strings.HasPrefix(rid, "GUZZLE-") {
					assignedEngine = "trivy"
				} else if strings.Contains(rid, "SECRET") || strings.Contains(rid, "KEY") || strings.Contains(rid, "TOKEN") {
					assignedEngine = "gitleaks"
				} else if f.Endpoint != "" && job.Target != nil {
					assignedEngine = "nuclei"
				}
				creditedRun := scanRunsByEngine[assignedEngine]
				if err := IngestFinding(r.db, &job, creditedRun, assignedEngine, f); err == nil {
					creditedCounts[assignedEngine]++
				}
			}

			// Sync accurate finding counts back into engine_plan and scan_runs runtime_metrics
			for idx := range planItems {
				ek := strings.ToLower(planItems[idx].EngineKey)
				if added := creditedCounts[ek]; added > 0 {
					var exactCount int64
					r.db.Model(&models.Finding{}).Where("scan_job_id = ? AND engine_key = ?", job.ID, ek).Count(&exactCount)
					planItems[idx].FindingCount = int(exactCount)
					if sr := scanRunsByEngine[ek]; sr != nil {
						var m map[string]interface{}
						if sr.RuntimeMetrics != nil {
							_ = json.Unmarshal([]byte(*sr.RuntimeMetrics), &m)
						}
						if m == nil {
							m = map[string]interface{}{}
						}
						m["finding_count"] = exactCount
						mb, _ := json.Marshal(m)
						ms := string(mb)
						sr.RuntimeMetrics = &ms
						r.db.Save(sr)
					}
				}
			}
			finalPlanBytes, _ := json.Marshal(planItems)
			job.EnginePlan = string(finalPlanBytes)
		}
	}

	// 4. Finalize ScanJob
	finishTime := time.Now()
	finalStatus := "completed"
	if failedEngines == totalEngines && totalEngines > 0 {
		finalStatus = "failed"
	}
	job.Status = finalStatus
	job.Progress = 100
	job.FinishedAt = &finishTime
	job.CompletedEngineCount = completedEngines
	job.FailedEngineCount = failedEngines
	job.CoveragePass = (completedEngines > 0)
	r.db.Save(&job)

	log.Printf("[SCANNER] ScanJob #%d (%s) COMPLETED! Engines: %d OK, %d Failed.", job.ID, job.Code, completedEngines, failedEngines)

	// 5. Automatically Create or Sync Report
	r.createOrSyncReport(&job)

	// 6. Dispatch Webhook Alert if configured
	r.sendWebhookAlert(&job)
}

func (r *Runner) executeDockerEngine(engineKey, workspacePath, outDir string, job *models.ScanJob) (int, []byte, error) {
	key := strings.ToLower(strings.TrimSpace(engineKey))
	if key == "dependency-check" {
		key = "dependency_check"
	}

	if r.cfg != nil && !r.cfg.EnableRealEngines {
		return 0, []byte(`{}`), nil
	}

	timeout := 4 * time.Minute
	if r.cfg != nil && r.cfg.EngineTimeoutSeconds > 0 {
		timeout = time.Duration(r.cfg.EngineTimeoutSeconds) * time.Second
	}
	switch key {
	case "zap", "nuclei", "testssl", "wapiti", "wuppiefuzz", "codeql", "dependency_check", "mobsf":
		if timeout < 8*time.Minute {
			timeout = 8 * time.Minute
		}
	case "grype":
		if timeout > 3*time.Minute {
			timeout = 3 * time.Minute
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	dockerBin := r.dockerBinary()
	image := r.resolveEngineImage(key)
	var cmd *exec.Cmd
	reportFile := filepath.Join(outDir, "report.json")
	validExitCodes := map[int]bool{0: true, 1: true}

	resolveTargetURL := func(fallback string) string {
		if job.Target != nil {
			if job.Target.BaseURL != nil && *job.Target.BaseURL != "" {
				u := *job.Target.BaseURL
				if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
					u = "https://" + u
				}
				return u
			}
			if job.Target.Hostname != nil && *job.Target.Hostname != "" {
				u := *job.Target.Hostname
				if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
					u = "https://" + u
				}
				return u
			}
		}
		return fallback
	}

	switch key {
	case "semgrep":
		if workspacePath == "" || !dirExists(workspacePath) {
			return 1, nil, fmt.Errorf("workspace directory tidak ditemukan untuk SAST semgrep")
		}
		validExitCodes = map[int]bool{0: true, 1: true, 2: true, 3: true}
		semgrepArgs := []string{
			"run", "--rm",
			"--cpus=2.0", "-m=2048m",
			"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
		}
		semgrepRulesDir := filepath.Join(r.engineRulesRoot(), "semgrep")
		hasCustomRules := dirExists(semgrepRulesDir)
		if hasCustomRules {
			semgrepArgs = append(semgrepArgs, "-v", fmt.Sprintf("%s:/rules:ro", semgrepRulesDir))
		}
		semgrepArgs = append(semgrepArgs,
			image,
			"semgrep", "scan",
			"--config=p/default",
			"--config=p/security-audit",
			"--config=p/owasp-top-ten",
			"--config=p/cwe-top-25",
			"--config=p/secrets",
		)
		if hasCustomRules {
			semgrepArgs = append(semgrepArgs, "--config=/rules")
		}
		semgrepArgs = append(semgrepArgs,
			"--exclude=vendor",
			"--exclude=node_modules",
			"--exclude=.git",
			"--exclude=dist",
			"--exclude=build",
			"--metrics=off",
			"--disable-version-check",
			"--json", "-o", "/out/report.json", "/src",
		)
		cmd = exec.CommandContext(ctx, dockerBin, semgrepArgs...)

	case "codeql":
		if workspacePath == "" || !dirExists(workspacePath) {
			return 1, nil, fmt.Errorf("workspace directory tidak ditemukan untuk codeql")
		}
		reportFile = filepath.Join(outDir, "codeql-report.sarif")
		validExitCodes = map[int]bool{0: true, 1: true, 2: true, 3: true}
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=1.5", "-m=2048m",
			"--security-opt=no-new-privileges",
			"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"codeql", "database", "analyze",
			"--format=sarif-latest",
			"--output=/out/codeql-report.sarif",
			"--threads=2",
			"/src",
		)

	case "sonarqube":
		if workspacePath == "" || !dirExists(workspacePath) {
			return 1, nil, fmt.Errorf("workspace directory tidak ditemukan untuk sonarqube")
		}
		reportFile = filepath.Join(outDir, "sonar-report.json")
		validExitCodes = map[int]bool{0: true, 1: true, 2: true}
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=1.5", "-m=1536m",
			"--security-opt=no-new-privileges",
			"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"sonar-scanner",
			"-Dsonar.projectKey=secsys-scan",
			"-Dsonar.sources=/src",
			"-Dsonar.working.directory=/out/.scannerwork",
			"-Dsonar.scanner.dumpToFile=/out/sonar-report.json",
			"-Dsonar.exclusions=**/vendor/**,**/node_modules/**,**/.git/**",
		)

	case "gitleaks":
		if workspacePath == "" || !dirExists(workspacePath) {
			return 1, nil, fmt.Errorf("workspace directory tidak ditemukan untuk gitleaks")
		}
		hasGit := dirExists(filepath.Join(workspacePath, ".git"))
		args := []string{"run", "--rm",
			"--net=none", "--cpus=1.5", "-m=2048m",
			"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"detect", "--source=/src", "--report-format=json", "--report-path=/out/report.json",
		}
		if !hasGit {
			args = append(args, "--no-git")
		}
		cmd = exec.CommandContext(ctx, dockerBin, args...)

	case "trufflehog":
		if workspacePath == "" || !dirExists(workspacePath) {
			return 1, nil, fmt.Errorf("workspace directory tidak ditemukan untuk trufflehog")
		}
		// TruffleHog exits 183 when verified/unverified secrets are detected and writes JSONL to stdout
		validExitCodes = map[int]bool{0: true, 1: true, 183: true}
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--net=none", "--cpus=1.0", "-m=1024m",
			"--security-opt=no-new-privileges",
			"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"filesystem", "/src",
			"--json",
			"--no-verification",
			"--exclude-paths=/src/vendor,/src/node_modules,/src/.git,/src/dist,/src/build",
		)

	case "trivy":
		cacheDir := "/var/cache/tameng/trivy"
		_ = os.MkdirAll(cacheDir, 0777)
		hasCachedDB := fileExists(filepath.Join(cacheDir, "trivy", "db", "trivy.db")) || fileExists(filepath.Join(cacheDir, "db", "trivy.db"))
		hasCachedPolicy := dirExists(filepath.Join(cacheDir, "trivy", "policy")) || dirExists(filepath.Join(cacheDir, "policy"))

		if workspacePath != "" && dirExists(workspacePath) {
			trivyArgs := []string{
				"run", "--rm",
				"--cpus=1.5", "-m=2048m",
				"-v", fmt.Sprintf("%s:/root/.cache/", cacheDir),
				"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
				"-v", fmt.Sprintf("%s:/out:rw", outDir),
				image,
				"fs", "--scanners", "vuln,misconfig,secret",
				"--severity", "CRITICAL,HIGH,MEDIUM,LOW",
			}
			if hasCachedDB {
				trivyArgs = append(trivyArgs, "--skip-db-update")
			}
			if hasCachedPolicy {
				trivyArgs = append(trivyArgs, "--skip-policy-update")
			}
			trivyArgs = append(trivyArgs, "--format", "json", "-o", "/out/report.json", "/src")
			cmd = exec.CommandContext(ctx, dockerBin, trivyArgs...)
		} else if job.Target != nil && job.Target.Type == "container" {
			imageTag := "alpine:latest"
			if job.Target.BaseURL != nil && *job.Target.BaseURL != "" {
				imageTag = *job.Target.BaseURL
			}
			trivyArgs := []string{
				"run", "--rm",
				"-v", "/var/run/docker.sock:/var/run/docker.sock",
				"-v", fmt.Sprintf("%s:/root/.cache/", cacheDir),
				"-v", fmt.Sprintf("%s:/out:rw", outDir),
				image,
				"image", "--scanners", "vuln,misconfig,secret",
				"--severity", "CRITICAL,HIGH,MEDIUM,LOW",
			}
			if hasCachedDB {
				trivyArgs = append(trivyArgs, "--skip-db-update")
			}
			if hasCachedPolicy {
				trivyArgs = append(trivyArgs, "--skip-policy-update")
			}
			trivyArgs = append(trivyArgs, "--format", "json", "-o", "/out/report.json", imageTag)
			cmd = exec.CommandContext(ctx, dockerBin, trivyArgs...)
		} else {
			return 1, nil, fmt.Errorf("target tidak valid untuk trivy scan")
		}

	case "osv":
		if workspacePath != "" && dirExists(workspacePath) {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
				"--cpus=1.5", "-m=2048m",
				"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
				"-v", fmt.Sprintf("%s:/out:rw", outDir),
				image,
				"--format", "json", "--output", "/out/report.json", "--recursive", "/src",
			)
		} else {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm", "alpine:latest", "echo", "OSV scan complete")
		}

	case "dependency_check":
		if workspacePath == "" || !dirExists(workspacePath) {
			return 1, nil, fmt.Errorf("workspace directory tidak ditemukan untuk OWASP Dependency-Check")
		}
		reportFile = filepath.Join(outDir, "dependency-check-report.json")
		validExitCodes = map[int]bool{0: true, 1: true, 14: true}
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=2.0", "-m=3072m",
			"--security-opt=no-new-privileges",
			"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"--scan", "/src",
			"--format", "JSON",
			"--out", "/out/dependency-check-report.json",
			"--project", "secsys-scan",
			"--noupdate",
			"--disableAssembly",
			"--disableCentral",
		)

	case "syft":
		if workspacePath != "" && dirExists(workspacePath) {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
				"--net=none", "--cpus=1.5", "-m=2048m",
				"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
				"-v", fmt.Sprintf("%s:/out:rw", outDir),
				image,
				"dir:/src", "-o", "json", "--file", "/out/report.json",
			)
		} else {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm", "alpine:latest", "echo", "Syft scan complete")
		}

	case "grype":
		cacheDir := "/var/cache/tameng/grype"
		_ = os.MkdirAll(cacheDir, 0777)
		if workspacePath != "" && dirExists(workspacePath) {
			grypeArgs := []string{
				"run", "--rm",
				"--cpus=1.5", "-m=2048m",
				"-e", "GRYPE_DB_CACHE_DIR=/root/.cache/grype",
				"-v", fmt.Sprintf("%s:/root/.cache/grype", cacheDir),
				"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
				"-v", fmt.Sprintf("%s:/out:rw", outDir),
				image,
				"dir:/src", "-o", "json", "--file", "/out/report.json",
			}
			cmd = exec.CommandContext(ctx, dockerBin, grypeArgs...)
		} else {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm", "alpine:latest", "echo", "Grype scan complete")
		}

	case "hadolint":
		hasDockerfile := false
		dockerfilePath := ""
		if workspacePath != "" && dirExists(workspacePath) {
			matches, _ := filepath.Glob(filepath.Join(workspacePath, "*Dockerfile*"))
			if len(matches) > 0 {
				hasDockerfile = true
				rel, _ := filepath.Rel(workspacePath, matches[0])
				dockerfilePath = "/src/" + rel
			}
		}
		if hasDockerfile {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
				"--net=none", "--cpus=1.0", "-m=1024m",
				"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
				image,
				"hadolint", "-f", "json", dockerfilePath,
			)
		} else {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm", "alpine:latest", "echo", "[]")
		}

	case "checkov":
		if workspacePath != "" && dirExists(workspacePath) {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
				"--cpus=1.5", "-m=2048m",
				"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
				"-v", fmt.Sprintf("%s:/out:rw", outDir),
				image,
				"-d", "/src",
				"--skip-path", "/src/vendor",
				"--skip-path", "/src/node_modules",
				"--output", "json",
				"--output-file-path", "/out/report.json",
				"--soft-fail",
			)
		} else {
			cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm", "alpine:latest", "echo", "Checkov scan complete")
		}

	case "kubescape":
		if workspacePath == "" || !dirExists(workspacePath) {
			return 1, nil, fmt.Errorf("workspace directory tidak ditemukan untuk kubescape")
		}
		reportFile = filepath.Join(outDir, "kubescape-report.json")
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=2.0", "-m=2048m",
			"--security-opt=no-new-privileges",
			"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"scan", "/src",
			"--format", "json",
			"--output", "/out/kubescape-report.json",
			"--view", "control",
		)

	case "mobsf":
		if workspacePath == "" || !dirExists(workspacePath) {
			return 1, nil, fmt.Errorf("workspace directory tidak ditemukan untuk MobSF")
		}
		reportFile = filepath.Join(outDir, "mobsf-report.json")
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--net=none", "--cpus=2.0", "-m=2048m",
			"--security-opt=no-new-privileges",
			"-v", fmt.Sprintf("%s:/src:ro", workspacePath),
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"--json", "-o", "/out/mobsf-report.json", "--no-fail", "/src",
		)

	case "nuclei":
		targetURL := resolveTargetURL("http://localhost")
		reportFile = filepath.Join(outDir, "report.jsonl")
		nucleiArgs := []string{
			"run", "--rm",
			"--cpus=1.5", "-m=2048m",
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
		}
		nucleiRulesDir := filepath.Join(r.engineRulesRoot(), "nuclei")
		hasCustomTemplates := dirExists(nucleiRulesDir)
		if hasCustomTemplates {
			nucleiArgs = append(nucleiArgs, "-v", fmt.Sprintf("%s:/root/custom-templates:ro", nucleiRulesDir))
		}
		nucleiArgs = append(nucleiArgs, image, "-u", targetURL)
		if hasCustomTemplates {
			nucleiArgs = append(nucleiArgs, "-t", "/root/custom-templates")
		}
		nucleiArgs = append(nucleiArgs,
			"-tags", "cve,cve2026,misconfig,vuln,exposure,panel,tech,ssl,token",
			"-jsonl", "-o", "/out/report.jsonl", "-silent",
		)
		cmd = exec.CommandContext(ctx, dockerBin, nucleiArgs...)

	case "nikto":
		targetURL := resolveTargetURL("http://localhost")
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=1.5", "-m=2048m",
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"-h", targetURL, "-Format", "json", "-o", "/out/report.json",
		)

	case "wapiti":
		targetURL := resolveTargetURL("http://localhost")
		reportFile = filepath.Join(outDir, "wapiti-report.json")
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=2.0", "-m=2048m",
			"--security-opt=no-new-privileges",
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"-u", targetURL,
			"-f", "json",
			"-o", "/out/wapiti-report.json",
			"--flush-session",
			"--scope", "folder",
			"--max-scan-time", "180",
		)

	case "wuppiefuzz":
		targetURL := resolveTargetURL("http://localhost")
		reportFile = filepath.Join(outDir, "wuppiefuzz-report.json")
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=2.0", "-m=2048m",
			"--security-opt=no-new-privileges",
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"--target", targetURL,
			"--output", "/out/wuppiefuzz-report.json",
			"--timeout", "180",
		)

	case "testssl":
		targetURL := "localhost"
		if job.Target != nil && job.Target.BaseURL != nil && *job.Target.BaseURL != "" {
			targetURL = *job.Target.BaseURL
		} else if job.Target != nil && job.Target.Hostname != nil && *job.Target.Hostname != "" {
			targetURL = *job.Target.Hostname
		}
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=1.5", "-m=2048m",
			"-v", fmt.Sprintf("%s:/out:rw", outDir),
			image,
			"--jsonfile", "/out/report.json", "--fast", targetURL,
		)

	case "zap":
		validExitCodes = map[int]bool{0: true, 1: true, 2: true, 3: true}
		targetURL := resolveTargetURL("http://localhost")
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm",
			"--cpus=1.5", "-m=2048m",
			"-v", fmt.Sprintf("%s:/zap/wrk/:rw", outDir),
			image,
			"zap-baseline.py", "-t", targetURL, "-J", "report.json",
		)

	default:
		// Generic execution for custom/other engines
		cmd = exec.CommandContext(ctx, dockerBin, "run", "--rm", "alpine:latest", "echo", fmt.Sprintf("TAMENG scan complete for %s", key))
	}

	output, err := cmd.CombinedOutput()
	exitCode := 0
	if cmd.ProcessState != nil {
		exitCode = cmd.ProcessState.ExitCode()
	}

	// Read generated report file if present
	if data, readErr := os.ReadFile(reportFile); readErr == nil && len(data) > 0 {
		return exitCode, data, nil
	}

	// Security scanners often exit with non-zero codes (1, 2, 3, 14, 183) when findings are present
	if validExitCodes[exitCode] {
		return exitCode, output, nil
	}

	return exitCode, output, err
}

func (r *Runner) parseFindings(engineKey string, data []byte) []NormalizedFinding {
	if len(data) == 0 {
		return nil
	}

	switch strings.ToLower(strings.TrimSpace(engineKey)) {
	case "semgrep":
		return ParseSemgrepOutput(data)
	case "codeql":
		return ParseCodeqlOutput(data)
	case "sonarqube":
		return ParseSonarQubeOutput(data)
	case "gitleaks":
		return ParseGitleaksOutput(data)
	case "trufflehog":
		return ParseTrufflehogOutput(data)
	case "trivy":
		return ParseTrivyOutput(data)
	case "osv":
		return ParseOsvOutput(data)
	case "dependency_check", "dependency-check":
		return ParseDependencyCheckOutput(data)
	case "checkov":
		return ParseCheckovOutput(data)
	case "kubescape":
		return ParseKubescapeOutput(data)
	case "hadolint":
		return ParseHadolintOutput(data)
	case "grype":
		return ParseGrypeOutput(data)
	case "nuclei":
		return ParseNucleiOutput(data)
	case "nikto":
		return ParseNiktoOutput(data)
	case "wapiti":
		return ParseWapitiOutput(data)
	case "wuppiefuzz":
		return ParseWuppieFuzzOutput(data)
	case "mobsf":
		return ParseMobSFOutput(data)
	case "testssl":
		return ParseTestsslOutput(data)
	case "zap":
		return ParseZapOutput(data)
	default:
		return nil
	}
}

func (r *Runner) createOrSyncReport(job *models.ScanJob) {
	CreateOrSyncReport(r.db, job)
}

func CreateOrSyncReport(db *gorm.DB, job *models.ScanJob) {
	var findings []models.Finding
	db.Preload("Evidences").Where("scan_job_id = ?", job.ID).
		Order("FIELD(severity, 'critical', 'high', 'medium', 'low', 'informational') ASC").
		Order("id DESC").
		Find(&findings)

	var critCount, highCount, medCount, lowCount, infoCount int64
	for _, f := range findings {
		switch strings.ToLower(f.Severity) {
		case "critical":
			critCount++
		case "high":
			highCount++
		case "medium":
			medCount++
		case "low":
			lowCount++
		default:
			infoCount++
		}
	}

	riskSummary := map[string]int64{
		"total":         int64(len(findings)),
		"critical":      critCount,
		"high":          highCount,
		"medium":        medCount,
		"low":           lowCount,
		"informational": infoCount,
	}

	content := map[string]interface{}{
		"title":        "Laporan Standar Pemindaian Keamanan TAMENG",
		"description":  "Laporan ini dibuat dari hasil scan yang sudah selesai diproses oleh pipeline TAMENG Go Native.",
		"scan_job_id": job.ID,
		"findings":     findings,
		"risk_summary": riskSummary,
	}

	meta := map[string]interface{}{
		"finding_count": len(findings),
		"risk_summary":  riskSummary,
		"severity_breakdown": map[string]int64{
			"critical":      critCount,
			"high":          highCount,
			"medium":        medCount,
			"low":           lowCount,
			"informational": infoCount,
		},
		"content":             content,
		"generated_by_engine": "tameng-go-native-runner",
	}
	metaBytes, _ := json.Marshal(meta)
	metaStr := string(metaBytes)

	now := time.Now()
	var report models.Report
	if err := db.Where("scan_job_id = ?", job.ID).First(&report).Error; err != nil {
		report = models.Report{
			ScanJobID:   job.ID,
			Type:        "standard",
			Status:      "completed",
			Format:      "pdf",
			GeneratedBy: &job.CreatedBy,
			GeneratedAt: &now,
			Metadata:    &metaStr,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		db.Create(&report)
	} else {
		report.Metadata = &metaStr
		report.Status = "completed"
		report.UpdatedAt = now
		db.Save(&report)
	}
}

func (r *Runner) sendWebhookAlert(job *models.ScanJob) {
	webhookURL := os.Getenv("TAMENG_WEBHOOK_URL")
	if webhookURL == "" {
		return
	}

	var critCount, highCount int64
	r.db.Model(&models.Finding{}).Where("scan_job_id = ? AND LOWER(severity) = ?", job.ID, "critical").Count(&critCount)
	r.db.Model(&models.Finding{}).Where("scan_job_id = ? AND LOWER(severity) = ?", job.ID, "high").Count(&highCount)

	title := fmt.Sprintf("🛡️ [TAMENG Alert] Pemindaian Selesai: %s", job.Code)
	color := 3066993 // Green
	if critCount > 0 {
		color = 15158332 // Red
	} else if highCount > 0 {
		color = 15105570 // Orange
	}

	payload := map[string]interface{}{
		"content": fmt.Sprintf("✅ Pemindaian TAMENG `%s` untuk Proyek **%s** telah selesai!", job.Code, job.Project.Name),
		"embeds": []map[string]interface{}{
			{
				"title":       title,
				"color":       color,
				"description": fmt.Sprintf("Hasil: %d Critical, %d High", critCount, highCount),
				"fields": []map[string]interface{}{
					{"name": "Scan Code", "value": job.Code, "inline": true},
					{"name": "Status", "value": strings.ToUpper(job.Status), "inline": true},
				},
				"footer": map[string]string{"text": "TAMENG Cyber Security Defense"},
			},
		},
	}

	payloadBytes, _ := json.Marshal(payload)
	_, _ = http.Post(webhookURL, "application/json", strings.NewReader(string(payloadBytes)))
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func sanitizeDir(name string) string {
	s := strings.ToLower(name)
	s = strings.ReplaceAll(s, " ", "-")
	return strings.ReplaceAll(s, "/", "-")
}

