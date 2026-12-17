package database

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"tameng-backend-go/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedOptions configures optional behaviors when seeding default TAMENG records.
type SeedOptions struct {
	SkipDockerInspect bool
}

// SeedDefaults populates missing roles, bootstrap users (if empty), scan profiles, and 20 security engines idempotently.
func SeedDefaults(db *gorm.DB, opts ...SeedOptions) error {
	if db == nil {
		return fmt.Errorf("database handle is nil")
	}
	var opt SeedOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	if err := seedRoles(db); err != nil {
		return fmt.Errorf("seed roles: %w", err)
	}
	if err := seedBootstrapUsers(db); err != nil {
		return fmt.Errorf("seed users: %w", err)
	}
	if err := seedScanProfiles(db); err != nil {
		return fmt.Errorf("seed scan_profiles: %w", err)
	}
	if err := seedSecurityEngines(db, opt.SkipDockerInspect); err != nil {
		return fmt.Errorf("seed security_engines: %w", err)
	}
	return nil
}

func seedRoles(db *gorm.DB) error {
	defaults := []struct {
		name, display, desc string
	}{
		{"super_admin", "Super Admin", "Full system administration."},
		{"security_admin", "Security Admin", "Manage projects, targets, scopes, authorization, and scans."},
		{"security_analyst", "Security Analyst", "Review findings, AI analysis, and reports."},
		{"developer", "Developer", "View assigned project findings and remediation guidance."},
		{"auditor", "Auditor", "Read-only access to reports and audit logs."},
		{"viewer", "Viewer", "Read-only dashboard access."},
	}
	now := time.Now()
	for _, r := range defaults {
		var existing models.Role
		if err := db.Where("name = ?", r.name).First(&existing).Error; err == nil {
			continue
		}
		desc := r.desc
		role := models.Role{
			Name:        r.name,
			DisplayName: r.display,
			Description: &desc,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := db.Create(&role).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedBootstrapUsers(db *gorm.DB) error {
	var userCount int64
	if err := db.Model(&models.User{}).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount > 0 {
		return nil
	}

	var superRole models.Role
	if err := db.Where("name = ?", "super_admin").First(&superRole).Error; err != nil {
		return err
	}

	adminEmail := strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL"))
	if adminEmail == "" {
		adminEmail = "admin@secsys.local"
	}
	adminPass := os.Getenv("SEED_ADMIN_PASSWORD")
	if adminPass == "" {
		adminPass = "Admin123!"
	}

	kawalEmail := strings.TrimSpace(os.Getenv("KAWAL_SERVICE_EMAIL"))
	if kawalEmail == "" {
		kawalEmail = "kawal-service@secsys.local"
	}
	kawalPass := os.Getenv("KAWAL_SERVICE_PASSWORD")
	if kawalPass == "" {
		kawalPass = "4fceb1ddb4780357710e2fa9b1af8fce"
	}

	accounts := []struct {
		name, username, email, rawPass string
	}{
		{"System Admin", "admin", adminEmail, adminPass},
		{"Kawal Service", "kawal-service", kawalEmail, kawalPass},
	}

	now := time.Now()
	for _, acc := range accounts {
		hash, err := bcrypt.GenerateFromPassword([]byte(acc.rawPass), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		uname := acc.username
		u := models.User{
			Name:            acc.name,
			Username:        &uname,
			Email:           acc.email,
			AuthProvider:    "local",
			EmailVerifiedAt: &now,
			Password:        string(hash),
			Status:          "active",
			RoleID:          superRole.ID,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := db.Create(&u).Error; err != nil {
			return err
		}
		pref := models.UserPreference{
			UserID:           u.ID,
			AlertEmail:       true,
			AlertMinSeverity: "high",
			Theme:            "dark",
			CreatedAt:        now,
			UpdatedAt:        now,
		}
		_ = db.Create(&pref).Error
	}
	log.Printf("[SEEDER] Seeded %d bootstrap admin accounts.", len(accounts))
	return nil
}

func seedScanProfiles(db *gorm.DB) error {
	defaults := []struct {
		key, name, desc, targets, engines, policy string
		activeTesting                             bool
	}{
		{
			key: "source_code_scan", name: "Source Code Scan",
			desc:          "SAST, secret, dependency, and filesystem checks for verified repositories.",
			targets:       `["repository"]`,
			engines:       `["semgrep", "gitleaks", "trivy", "osv", "syft", "hadolint", "checkov"]`,
			policy:        `{"network": "disabled", "requires_repository_verification": true}`,
			activeTesting: false,
		},
		{
			key: "web_safe_scan", name: "Web Safe Scan",
			desc:          "Passive/spider web assessment, TLS/SSL cipher audit, and safe Nuclei template allowlist.",
			targets:       `["web"]`,
			engines:       `["zap", "nuclei", "testssl"]`,
			policy:        `{"network": "egress_proxy_required", "template_mode": "allowlist"}`,
			activeTesting: true,
		},
		{
			key: "api_safe_scan", name: "API Safe Scan",
			desc:          "OpenAPI/API scan with strict scope, TLS audit, and egress policy.",
			targets:       `["api"]`,
			engines:       `["zap", "nuclei", "testssl"]`,
			policy:        `{"network": "egress_proxy_required", "openapi_import": true}`,
			activeTesting: true,
		},
		{
			key: "full_mvp_assessment", name: "Full MVP Assessment",
			desc:          "Repository, dependency, TLS, web/API safe assessment using all MVP engines.",
			targets:       `["repository", "web", "api"]`,
			engines:       `["semgrep", "gitleaks", "trivy", "osv", "zap", "nuclei", "testssl"]`,
			policy:        `{"network": "egress_proxy_required", "requires_authorization_snapshot": true}`,
			activeTesting: true,
		},
		{
			key: "container_security_scan", name: "Container & Docker Security Scan",
			desc:          "Container image vulnerability, CVE, OS packages, and SBOM inventory analysis.",
			targets:       `["repository", "container"]`,
			engines:       `["trivy", "grype", "hadolint", "syft"]`,
			policy:        `{"network": "disabled", "requires_image_or_dockerfile": true}`,
			activeTesting: false,
		},
		{
			key: "mobile_app_scan", name: "Mobile Application Security Scan",
			desc:          "Static analysis, permission checks, cryptographic audit, and mobile vulnerability scanning via MobSF.",
			targets:       `["repository", "mobile"]`,
			engines:       `["mobsf", "semgrep", "gitleaks", "trivy"]`,
			policy:        `{"network": "disabled", "requires_mobile_artifact_or_repo": true}`,
			activeTesting: false,
		},
	}

	now := time.Now()
	for _, p := range defaults {
		var existing models.ScanProfile
		if err := db.Where("`key` = ?", p.key).First(&existing).Error; err == nil {
			continue
		}
		desc := p.desc
		prof := models.ScanProfile{
			Key:                p.key,
			Name:               p.name,
			Description:        &desc,
			AllowedTargetTypes: p.targets,
			EngineKeys:         p.engines,
			Policy:             p.policy,
			ActiveTesting:      p.activeTesting,
			IsActive:           true,
			CreatedAt:          now,
			UpdatedAt:          now,
		}
		if err := db.Create(&prof).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedSecurityEngines(db *gorm.DB, skipDockerInspect bool) error {
	now := time.Now()
	defaults := []struct {
		code, name, domain, category, image, res string
		targets                                  string
	}{
		{"semgrep", "Semgrep SAST", "SOURCE_CODE", "sast", "semgrep/semgrep:1.74.0", "MEDIUM", `["repository","mobile"]`},
		{"codeql", "GitHub CodeQL", "SOURCE_CODE", "sast", "mcr.microsoft.com/cstsectools/codeql-container:latest", "HEAVY", `["repository"]`},
		{"sonarqube", "SonarQube Scanner", "SOURCE_CODE", "sast", "sonarsource/sonar-scanner-cli:latest", "HEAVY", `["repository"]`},
		{"gitleaks", "Gitleaks Secrets", "SECRET", "secrets", "zricethezav/gitleaks:v8.28.0", "LIGHT", `["repository","mobile"]`},
		{"trufflehog", "TruffleHog v3", "SECRET", "secrets", "trufflesecurity/trufflehog:3.68.0", "LIGHT", `["repository"]`},
		{"trivy", "Aqua Trivy", "DEPENDENCY", "sca", "aquasec/trivy:latest", "MEDIUM", `["repository","container"]`},
		{"osv", "Google OSV-Scanner", "DEPENDENCY", "sca", "ghcr.io/google/osv-scanner:latest", "LIGHT", `["repository"]`},
		{"dependency_check", "OWASP Dependency-Check", "DEPENDENCY", "sca", "owasp/dependency-check:9.0.9", "HEAVY", `["repository"]`},
		{"syft", "Anchore Syft", "SBOM", "sbom", "anchore/syft:v0.105.0", "LIGHT", `["repository","container"]`},
		{"grype", "Anchore Grype", "CONTAINER", "container", "anchore/grype:v0.74.0", "MEDIUM", `["container","repository"]`},
		{"hadolint", "Hadolint Linter", "CONTAINER", "container", "hadolint/hadolint:v2.12.0", "LIGHT", `["repository","container"]`},
		{"checkov", "Bridgecrew Checkov", "IAC", "iac", "bridgecrew/checkov:3.2.35", "MEDIUM", `["repository"]`},
		{"kubescape", "ARMO Kubescape", "IAC", "iac", "quay.io/kubescape/kubescape:latest", "MEDIUM", `["repository","container"]`},
		{"zap", "OWASP ZAP", "WEB_DAST", "dast", "ghcr.io/zaproxy/zaproxy:stable", "HEAVY", `["web","api"]`},
		{"nuclei", "ProjectDiscovery Nuclei", "WEB_DAST", "dast", "projectdiscovery/nuclei:v3.1.8", "MEDIUM", `["web","api"]`},
		{"nikto", "Sullo Nikto Web Scanner", "WEB_DAST", "dast", "frapsoft/nikto:latest", "MEDIUM", `["web"]`},
		{"wapiti", "Wapiti Web Scanner", "WEB_DAST", "dast", "wapiti/wapiti:3.1.8", "MEDIUM", `["web"]`},
		{"wuppiefuzz", "WuppieFuzz REST API", "API", "api", "secsys/wuppiefuzz:latest", "MEDIUM", `["api"]`},
		{"mobsf", "Mobile Security (MobSF)", "MOBILE", "mobile", "opensecurity/mobsfscan:latest", "HEAVY", `["mobile"]`},
		{"testssl", "TestSSL.sh TLS Audit", "TLS", "tls", "drwetter/testssl.sh:3.0", "LIGHT", `["web","api"]`},
	}

	var count int64
	if err := db.Model(&models.SecurityEngine{}).Count(&count).Error; err != nil {
		return err
	}

	engineIDByCode := make(map[string]uint64, len(defaults))
	if count == 0 {
		for _, d := range defaults {
			status := "STANDBY"
			if !skipDockerInspect {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				if err := exec.CommandContext(ctx, "docker", "image", "inspect", d.image).Run(); err == nil {
					status = "AVAILABLE"
				}
				cancel()
			}
			sup := d.targets
			eng := models.SecurityEngine{
				Code:             d.code,
				Name:             d.name,
				Domain:           d.domain,
				Category:         d.category,
				Version:          "1.0.0",
				AdapterVersion:   "1.0.0",
				ContainerImage:   d.image,
				ResourceClass:    d.res,
				Enabled:          true,
				Status:           status,
				SupportedTargets: &sup,
				DefaultTimeout:   300,
				CPULimit:         1.50,
				MemoryLimitMB:    2048,
				CreatedAt:        now,
				UpdatedAt:        now,
			}
			if err := db.Create(&eng).Error; err != nil {
				return err
			}
			engineIDByCode[d.code] = eng.ID
		}
		log.Printf("[SEEDER] Seeded %d security engines into security_engines.", len(engineIDByCode))
	} else {
		var existing []models.SecurityEngine
		if err := db.Select("id, code").Find(&existing).Error; err != nil {
			return err
		}
		for _, e := range existing {
			engineIDByCode[strings.ToLower(e.Code)] = e.ID
		}
	}

	var mapCount int64
	if err := db.Model(&models.ScanProfileEngine{}).Count(&mapCount).Error; err == nil && mapCount == 0 {
		var profiles []models.ScanProfile
		if err := db.Find(&profiles).Error; err == nil {
			for _, prof := range profiles {
				var keys []string
				if err := json.Unmarshal([]byte(prof.EngineKeys), &keys); err != nil {
					continue
				}
				for order, rawKey := range keys {
					k := strings.ToLower(strings.TrimSpace(rawKey))
					if engID, ok := engineIDByCode[k]; ok {
						mapping := models.ScanProfileEngine{
							ProfileCode:      prof.Key,
							SecurityEngineID: engID,
							IsRequired:       true,
							ExecutionOrder:   order + 1,
							CreatedAt:        now,
							UpdatedAt:        now,
						}
						_ = db.Create(&mapping).Error
					}
				}
			}
		}
	}
	return nil
}
