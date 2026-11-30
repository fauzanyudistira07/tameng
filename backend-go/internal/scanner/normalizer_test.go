package scanner

import (
	"strings"
	"testing"

	"tameng-backend-go/internal/config"
)

func TestAll20EngineImagesResolveFromConfig(t *testing.T) {
	cfg := config.LoadConfig()
	engines := []string{
		"semgrep", "codeql", "sonarqube", "gitleaks", "trufflehog",
		"trivy", "osv", "dependency_check", "syft", "grype",
		"hadolint", "checkov", "kubescape", "zap", "nuclei",
		"nikto", "wapiti", "wuppiefuzz", "mobsf", "testssl",
	}
	for _, ek := range engines {
		img := getEngineContainerImage(ek, cfg)
		if img == "" || strings.HasPrefix(img, "tameng-engine-") {
			t.Fatalf("engine %s did not resolve to a real container image: got %q", ek, img)
		}
	}
}

func TestMigratedEngineParsers(t *testing.T) {
	t.Run("codeql_sarif", func(t *testing.T) {
		raw := `{"runs":[{"tool":{"driver":{"rules":[{"id":"js/sql-injection","shortDescription":{"text":"Database query built from user-controlled sources"},"properties":{"tags":["external/cwe/cwe-089"]}}]}},"results":[{"ruleId":"js/sql-injection","level":"error","message":{"text":"Unsanitized input flows into SQL query"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"/src/app/db.js"},"region":{"startLine":42,"endLine":45}}}]}]}]}`
		got := ParseCodeqlOutput([]byte(raw))
		if len(got) != 1 || got[0].Severity != "high" || got[0].FilePath != "app/db.js" || got[0].CWE != "CWE-089" {
			t.Fatalf("unexpected CodeQL parsed result: %+v", got)
		}
	})

	t.Run("sonarqube", func(t *testing.T) {
		raw := `{"issues":[{"rule":"php:S2076","component":"secsys-scan:/src/app/Exec.php","message":"OS commands should not be vulnerable to injection","severity":"BLOCKER","line":18}]}`
		got := ParseSonarQubeOutput([]byte(raw))
		if len(got) != 1 || got[0].Severity != "critical" || got[0].FilePath != "app/Exec.php" || got[0].LineStart != 18 {
			t.Fatalf("unexpected SonarQube parsed result: %+v", got)
		}
	})

	t.Run("trufflehog", func(t *testing.T) {
		raw := `{"DetectorName":"AWS","Verified":true,"Raw":"AKIAIOSFODNN7EXAMPLE","SourceMetadata":{"Data":{"Filesystem":{"file":"/src/.env.prod","line":9}}}}`
		got := ParseTrufflehogOutput([]byte(raw))
		if len(got) != 1 || got[0].Severity != "critical" || got[0].FilePath != ".env.prod" || strings.Contains(got[0].Evidence, "AKIAIOSFODNN7EXAMPLE") {
			t.Fatalf("unexpected TruffleHog parsed result (secret must be masked): %+v", got)
		}
	})

	t.Run("dependency_check", func(t *testing.T) {
		raw := `{"dependencies":[{"fileName":"lodash-4.17.15.tgz","filePath":"/src/package-lock.json","vulnerabilities":[{"name":"CVE-2020-8203","severity":"HIGH","description":"Prototype pollution","cwes":["CWE-1321"],"cvssv3":{"baseScore":7.4}}]}]}`
		got := ParseDependencyCheckOutput([]byte(raw))
		if len(got) != 1 || got[0].CVE != "CVE-2020-8203" || got[0].CVSS != 7.4 || got[0].Severity != "high" {
			t.Fatalf("unexpected Dependency-Check parsed result: %+v", got)
		}
	})

	t.Run("kubescape", func(t *testing.T) {
		raw := `{"controls":[{"id":"C-0016","name":"Allow privilege escalation","status":"failed","baseScore":8.5,"description":"Container allows privilege escalation"},{"id":"C-0001","name":"Passed control","status":"passed","baseScore":2.0}]}`
		got := ParseKubescapeOutput([]byte(raw))
		if len(got) != 1 || got[0].RuleID != "C-0016" || got[0].Severity != "high" {
			t.Fatalf("unexpected Kubescape parsed result: %+v", got)
		}
	})

	t.Run("wapiti", func(t *testing.T) {
		raw := `{"vulnerabilities":{"SQL Injection":[{"method":"POST","path":"/login","parameter":"email","info":"SQLi detected"}]},"anomalies":{"Internal Server Error":[{"method":"GET","path":"/crash","info":"HTTP 500"}]}}`
		got := ParseWapitiOutput([]byte(raw))
		if len(got) != 2 {
			t.Fatalf("expected 2 Wapiti findings, got %d: %+v", len(got), got)
		}
	})

	t.Run("wuppiefuzz", func(t *testing.T) {
		raw := `{"findings":[{"method":"POST","endpoint":"/api/v1/orders","type":"Unhandled Server Crash","status_code":500}]}`
		got := ParseWuppieFuzzOutput([]byte(raw))
		if len(got) != 1 || got[0].Severity != "high" || got[0].Endpoint != "/api/v1/orders" {
			t.Fatalf("unexpected WuppieFuzz parsed result: %+v", got)
		}
	})

	t.Run("mobsf", func(t *testing.T) {
		raw := `{"results":{"android_debuggable":{"metadata":{"description":"App is debuggable","severity":"ERROR","owasp-mobile":"M10","cwe":"CWE-489"},"files":[{"file_path":"/src/AndroidManifest.xml","match_lines":[12,12],"match_string":"android:debuggable=\"true\""}]}}}`
		got := ParseMobSFOutput([]byte(raw))
		if len(got) != 1 || got[0].Severity != "high" || got[0].FilePath != "AndroidManifest.xml" || got[0].LineStart != 12 {
			t.Fatalf("unexpected MobSF parsed result: %+v", got)
		}
	})
}
