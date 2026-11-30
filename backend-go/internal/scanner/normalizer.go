package scanner

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"tameng-backend-go/internal/models"

	"gorm.io/gorm"
)

type NormalizedFinding struct {
	RuleID          string
	Title           string
	Severity        string
	Confidence      float64
	AssetType       string
	AssetIdentifier string
	FilePath        string
	LineStart       uint32
	LineEnd         uint32
	Endpoint        string
	HTTPMethod      string
	CWE             string
	OWASP           string
	CVE                string
	CVSS               float64
	Evidence           string
	VerificationStatus string // "confirmed", "needs_validation", "rejected"
	VerifierRationale  string
	DualAgentConsensus bool
}

// IngestFinding persists a normalized finding into the database with deduplication.
func IngestFinding(db *gorm.DB, scanJob *models.ScanJob, scanRun *models.ScanRun, engineKey string, f NormalizedFinding) error {
	assetType := f.AssetType
	if assetType == "" {
		if scanJob.RepositoryID != nil {
			assetType = "repository"
		} else {
			assetType = "target"
		}
	}

	assetIdentifier := f.AssetIdentifier
	if assetIdentifier == "" {
		if scanJob.Repository != nil {
			assetIdentifier = scanJob.Repository.Name
		} else if scanJob.Target != nil {
			if scanJob.Target.Hostname != nil {
				assetIdentifier = *scanJob.Target.Hostname
			} else {
				assetIdentifier = scanJob.Target.Name
			}
		} else {
			assetIdentifier = "asset"
		}
	}

	// Compute Dedup Key
	dedupRaw := fmt.Sprintf("%d|%s|%s|%s|%s|%s|%s|%d",
		scanJob.ID,
		engineKey,
		f.RuleID,
		assetType,
		assetIdentifier,
		f.FilePath,
		f.Endpoint,
		f.LineStart,
	)
	hasher := sha256.New()
	hasher.Write([]byte(dedupRaw))
	dedupKey := hex.EncodeToString(hasher.Sum(nil))

	sev := strings.ToLower(f.Severity)
	if sev == "" {
		sev = "medium"
	}

	conf := f.Confidence
	if conf == 0 {
		conf = 0.85
	}

	now := time.Now()
	findingCode := fmt.Sprintf("FIND-%s-%s", now.Format("20060102150405"), strings.ToUpper(dedupKey[:6]))

	var existing models.Finding
	if err := db.Where("scan_job_id = ? AND dedup_key = ?", scanJob.ID, dedupKey).First(&existing).Error; err == nil {
		// Update existing finding
		existing.UpdatedAt = now
		return db.Save(&existing).Error
	}

	var filePathPtr *string
	if f.FilePath != "" {
		filePathPtr = &f.FilePath
	}
	var lineStartPtr *uint32
	if f.LineStart > 0 {
		lineStartPtr = &f.LineStart
	}
	var lineEndPtr *uint32
	if f.LineEnd > 0 {
		lineEndPtr = &f.LineEnd
	}
	var endpointPtr *string
	if f.Endpoint != "" {
		endpointPtr = &f.Endpoint
	}
	var httpMethodPtr *string
	if f.HTTPMethod != "" {
		httpMethodPtr = &f.HTTPMethod
	}
	var cwePtr *string
	if f.CWE != "" {
		cwePtr = &f.CWE
	}
	var owaspPtr *string
	if f.OWASP != "" {
		owaspPtr = &f.OWASP
	}
	var cvePtr *string
	if f.CVE != "" {
		cvePtr = &f.CVE
	}
	var cvssPtr *float64
	if f.CVSS > 0 {
		cvssPtr = &f.CVSS
	}
	var ruleIDPtr *string
	if f.RuleID != "" {
		ruleIDPtr = &f.RuleID
	}

	metaMap := map[string]interface{}{
		"source":            engineKey + "_runner",
		"scanner_execution": true,
		"normalized_at":     now.Format(time.RFC3339),
	}
	metaBytes, _ := json.Marshal(metaMap)
	metaStr := string(metaBytes)

	var scanRunID *uint64
	if scanRun != nil {
		scanRunID = &scanRun.ID
	}

	var verifStatusPtr *string
	if f.VerificationStatus != "" {
		verifStatusPtr = &f.VerificationStatus
	} else {
		defaultStatus := "confirmed"
		verifStatusPtr = &defaultStatus
	}
	var verifierRationalePtr *string
	if f.VerifierRationale != "" {
		verifierRationalePtr = &f.VerifierRationale
	}

	finding := models.Finding{
		Code:                  findingCode,
		ProjectID:             scanJob.ProjectID,
		ScanJobID:             scanJob.ID,
		ScanRunID:             scanRunID,
		EngineKey:             engineKey,
		RuleID:                ruleIDPtr,
		Title:                 f.Title,
		Severity:              sev,
		Confidence:            &conf,
		AssetType:             assetType,
		AssetIdentifier:       assetIdentifier,
		FilePath:              filePathPtr,
		LineStart:             lineStartPtr,
		LineEnd:               lineEndPtr,
		HTTPMethod:            httpMethodPtr,
		Endpoint:              endpointPtr,
		CWE:                   cwePtr,
		OWASP:                 owaspPtr,
		CVE:                   cvePtr,
		CVSS:                  cvssPtr,
		Status:                "open",
		DedupKey:              dedupKey,
		NormalizationMetadata: &metaStr,
		VerificationStatus:    verifStatusPtr,
		VerifierRationale:     verifierRationalePtr,
		DualAgentConsensus:    f.DualAgentConsensus,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	if err := db.Create(&finding).Error; err != nil {
		return err
	}

	// Create FindingEvidence
	evSummaryMap := map[string]interface{}{
		"engine_key": engineKey,
		"raw_sample": f.Evidence,
	}
	evSummaryBytes, _ := json.Marshal(evSummaryMap)
	evSummaryStr := string(evSummaryBytes)

	evidence := models.FindingEvidence{
		FindingID:       finding.ID,
		EngineKey:       engineKey,
		Confidence:      conf,
		EvidenceSummary: &evSummaryStr,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	return db.Create(&evidence).Error
}

// ParseSemgrepOutput parses Semgrep JSON format.
func ParseSemgrepOutput(data []byte) []NormalizedFinding {
	var parsed struct {
		Results []struct {
			CheckID string `json:"check_id"`
			Path    string `json:"path"`
			Start   struct {
				Line int `json:"line"`
			} `json:"start"`
			End struct {
				Line int `json:"line"`
			} `json:"end"`
			Extra struct {
				Message  string `json:"message"`
				Severity string `json:"severity"`
				Lines    string `json:"lines"`
				Metadata struct {
					CWE   interface{} `json:"cwe"`
					OWASP interface{} `json:"owasp"`
				} `json:"metadata"`
			} `json:"extra"`
		} `json:"results"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, r := range parsed.Results {
		sev := "medium"
		switch strings.ToUpper(r.Extra.Severity) {
		case "ERROR":
			sev = "high"
		case "WARNING":
			sev = "medium"
		case "INFO":
			sev = "low"
		}

		cweStr := ""
		if cweSlice, ok := r.Extra.Metadata.CWE.([]interface{}); ok && len(cweSlice) > 0 {
			cweStr = fmt.Sprintf("%v", cweSlice[0])
		} else if s, ok := r.Extra.Metadata.CWE.(string); ok {
			cweStr = s
		}

		owaspStr := ""
		if owaspSlice, ok := r.Extra.Metadata.OWASP.([]interface{}); ok && len(owaspSlice) > 0 {
			owaspStr = fmt.Sprintf("%v", owaspSlice[0])
		} else if s, ok := r.Extra.Metadata.OWASP.(string); ok {
			owaspStr = s
		}

		title := r.Extra.Message
		if title == "" {
			title = r.CheckID
		}
		if len(title) > 250 {
			title = title[:247] + "..."
		}

		results = append(results, NormalizedFinding{
			RuleID:     r.CheckID,
			Title:      title,
			Severity:   sev,
			Confidence: 0.90,
			FilePath:   r.Path,
			LineStart:  uint32(r.Start.Line),
			LineEnd:    uint32(r.End.Line),
			CWE:        cweStr,
			OWASP:      owaspStr,
			Evidence:   r.Extra.Lines,
		})
	}

	return results
}

// ParseGitleaksOutput parses Gitleaks JSON format.
func ParseGitleaksOutput(data []byte) []NormalizedFinding {
	var leaks []struct {
		Description string `json:"Description"`
		RuleID      string `json:"RuleID"`
		File        string `json:"File"`
		StartLine   int    `json:"StartLine"`
		EndLine     int    `json:"EndLine"`
		Secret      string `json:"Secret"`
	}

	if err := json.Unmarshal(data, &leaks); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, l := range leaks {
		title := l.Description
		if title == "" {
			title = fmt.Sprintf("Hardcoded Secret Exposed (%s)", l.RuleID)
		}

		results = append(results, NormalizedFinding{
			RuleID:     l.RuleID,
			Title:      title,
			Severity:   "critical",
			Confidence: 0.95,
			FilePath:   l.File,
			LineStart:  uint32(l.StartLine),
			LineEnd:    uint32(l.EndLine),
			CWE:        "CWE-798: Use of Hard-coded Credentials",
			OWASP:      "A07:2021-Identification and Authentication Failures",
			Evidence:   "[REDACTED SECRET DETECTED]",
		})
	}

	return results
}

// ParseTrivyOutput parses Trivy JSON format.
func ParseTrivyOutput(data []byte) []NormalizedFinding {
	var parsed struct {
		Results []struct {
			Target          string `json:"Target"`
			Vulnerabilities []struct {
				VulnerabilityID  string      `json:"VulnerabilityID"`
				PkgName          string      `json:"PkgName"`
				InstalledVersion string      `json:"InstalledVersion"`
				FixedVersion     string      `json:"FixedVersion"`
				Title            string      `json:"Title"`
				Description      string      `json:"Description"`
				Severity         string      `json:"Severity"`
				CweIDs           []string    `json:"CweIDs"`
				CVSS             interface{} `json:"CVSS"`
			} `json:"Vulnerabilities"`
			Misconfigurations []struct {
				ID          string `json:"ID"`
				Title       string `json:"Title"`
				Description string `json:"Description"`
				Message     string `json:"Message"`
				Severity    string `json:"Severity"`
			} `json:"Misconfigurations"`
		} `json:"Results"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, res := range parsed.Results {
		for _, v := range res.Vulnerabilities {
			title := v.Title
			if title == "" {
				title = fmt.Sprintf("%s in %s %s", v.VulnerabilityID, v.PkgName, v.InstalledVersion)
			}
			cweStr := ""
			if len(v.CweIDs) > 0 {
				cweStr = v.CweIDs[0]
			}

			results = append(results, NormalizedFinding{
				RuleID:     v.VulnerabilityID,
				Title:      title,
				Severity:   strings.ToLower(v.Severity),
				Confidence: 0.90,
				FilePath:   res.Target,
				CVE:        v.VulnerabilityID,
				CWE:        cweStr,
				Evidence:   fmt.Sprintf("Package: %s, Installed: %s, Fixed: %s", v.PkgName, v.InstalledVersion, v.FixedVersion),
			})
		}

		for _, m := range res.Misconfigurations {
			results = append(results, NormalizedFinding{
				RuleID:     m.ID,
				Title:      m.Title,
				Severity:   strings.ToLower(m.Severity),
				Confidence: 0.85,
				FilePath:   res.Target,
				Evidence:   m.Message,
			})
		}
	}

	return results
}

// ParseNucleiOutput parses Nuclei JSONL format.
func ParseNucleiOutput(data []byte) []NormalizedFinding {
	var results []NormalizedFinding
	scanner := bufio.NewScanner(bytes.NewReader(data))

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}

		var item struct {
			TemplateID string `json:"template-id"`
			Info       struct {
				Name           string `json:"name"`
				Severity       string `json:"severity"`
				Description    string `json:"description"`
				Classification struct {
					CveID     interface{} `json:"cve-id"`
					CweID     interface{} `json:"cwe-id"`
					CvssScore float64     `json:"cvss-score"`
				} `json:"classification"`
			} `json:"info"`
			MatchedAt string `json:"matched-at"`
			Type      string `json:"type"`
		}

		if err := json.Unmarshal(line, &item); err != nil {
			continue
		}

		cveStr := ""
		if cveSlice, ok := item.Info.Classification.CveID.([]interface{}); ok && len(cveSlice) > 0 {
			cveStr = fmt.Sprintf("%v", cveSlice[0])
		} else if s, ok := item.Info.Classification.CveID.(string); ok {
			cveStr = s
		}

		cweStr := ""
		if cweSlice, ok := item.Info.Classification.CweID.([]interface{}); ok && len(cweSlice) > 0 {
			cweStr = fmt.Sprintf("%v", cweSlice[0])
		} else if s, ok := item.Info.Classification.CweID.(string); ok {
			cweStr = s
		}

		title := item.Info.Name
		if title == "" {
			title = item.TemplateID
		}

		results = append(results, NormalizedFinding{
			RuleID:     item.TemplateID,
			Title:      title,
			Severity:   strings.ToLower(item.Info.Severity),
			Confidence: 0.90,
			Endpoint:   item.MatchedAt,
			CVE:        cveStr,
			CWE:        cweStr,
			CVSS:       item.Info.Classification.CvssScore,
			Evidence:   item.Info.Description,
		})
	}

	return results
}

// ParseOsvOutput parses Google OSV-Scanner JSON format.
func ParseOsvOutput(data []byte) []NormalizedFinding {
	var parsed struct {
		Results []struct {
			Source struct {
				Path string `json:"path"`
			} `json:"source"`
			PackageSource struct {
				Path string `json:"path"`
			} `json:"packageSource"`
			Packages []struct {
				Package struct {
					Name      string `json:"name"`
					Version   string `json:"version"`
					Ecosystem string `json:"ecosystem"`
				} `json:"package"`
				Vulnerabilities []struct {
					ID               string   `json:"id"`
					Summary          string   `json:"summary"`
					Details          string   `json:"details"`
					Aliases          []string `json:"aliases"`
					DatabaseSpecific struct {
						Severity string   `json:"severity"`
						CweIDs   []string `json:"cwe_ids"`
					} `json:"database_specific"`
				} `json:"vulnerabilities"`
			} `json:"packages"`
		} `json:"results"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, res := range parsed.Results {
		filePath := res.Source.Path
		if filePath == "" {
			filePath = res.PackageSource.Path
		}
		filePath = strings.TrimPrefix(filePath, "/src/")

		for _, pkg := range res.Packages {
			for _, v := range pkg.Vulnerabilities {
				sev := "medium"
				if v.DatabaseSpecific.Severity != "" {
					sev = strings.ToLower(v.DatabaseSpecific.Severity)
				}
				if sev == "moderate" {
					sev = "medium"
				}

				cveStr := v.ID
				for _, alias := range v.Aliases {
					if strings.HasPrefix(alias, "CVE-") {
						cveStr = alias
						break
					}
				}

				cweStr := ""
				if len(v.DatabaseSpecific.CweIDs) > 0 {
					cweStr = v.DatabaseSpecific.CweIDs[0]
				}

				title := v.Summary
				if title == "" {
					title = fmt.Sprintf("%s in %s (%s)", v.ID, pkg.Package.Name, pkg.Package.Version)
				}
				if len(title) > 250 {
					title = title[:247] + "..."
				}

				evidence := v.Details
				if evidence == "" {
					evidence = fmt.Sprintf("Package: %s, Ecosystem: %s, Installed Version: %s", pkg.Package.Name, pkg.Package.Ecosystem, pkg.Package.Version)
				}
				if len(evidence) > 1000 {
					evidence = evidence[:1000] + "..."
				}

				results = append(results, NormalizedFinding{
					RuleID:     v.ID,
					Title:      title,
					Severity:   sev,
					Confidence: 0.95,
					FilePath:   filePath,
					CVE:        cveStr,
					CWE:        cweStr,
					OWASP:      "A06:2021-Vulnerable and Outdated Components",
					Evidence:   evidence,
				})
			}
		}
	}
	return results
}

// ParseCheckovOutput parses Bridgecrew Checkov JSON format (handles both array and object root).
func ParseCheckovOutput(data []byte) []NormalizedFinding {
	type CheckItem struct {
		CheckID       string        `json:"check_id"`
		CheckName     string        `json:"check_name"`
		FilePath      string        `json:"file_path"`
		FileLineRange []int         `json:"file_line_range"`
		Severity      string        `json:"severity"`
		Guideline     string        `json:"guideline"`
		CodeBlock     []interface{} `json:"code_block"`
	}

	var checks []CheckItem

	// Try unmarshaling as array of framework results
	var arrayRoot []struct {
		Results struct {
			FailedChecks []CheckItem `json:"failed_checks"`
		} `json:"results"`
	}
	if err := json.Unmarshal(data, &arrayRoot); err == nil && len(arrayRoot) > 0 {
		for _, frame := range arrayRoot {
			checks = append(checks, frame.Results.FailedChecks...)
		}
	} else {
		// Try unmarshaling as single object root
		var objRoot struct {
			Results struct {
				FailedChecks []CheckItem `json:"failed_checks"`
			} `json:"results"`
		}
		if err := json.Unmarshal(data, &objRoot); err == nil {
			checks = append(checks, objRoot.Results.FailedChecks...)
		}
	}

	var results []NormalizedFinding
	for _, c := range checks {
		sev := strings.ToLower(c.Severity)
		if sev == "" {
			sev = "medium"
		}
		var lineStart, lineEnd uint32
		if len(c.FileLineRange) >= 2 {
			lineStart = uint32(c.FileLineRange[0])
			lineEnd = uint32(c.FileLineRange[1])
		} else if len(c.FileLineRange) == 1 {
			lineStart = uint32(c.FileLineRange[0])
			lineEnd = lineStart
		}

		filePath := strings.TrimPrefix(c.FilePath, "/src/")

		evidence := c.Guideline
		if evidence == "" {
			evidence = fmt.Sprintf("Failed check: %s (%s)", c.CheckName, c.CheckID)
		}

		results = append(results, NormalizedFinding{
			RuleID:     c.CheckID,
			Title:      c.CheckName,
			Severity:   sev,
			Confidence: 0.90,
			FilePath:   filePath,
			LineStart:  lineStart,
			LineEnd:    lineEnd,
			CWE:        "CWE-1188: Insecure Default Initialization of Resource",
			OWASP:      "A05:2021-Security Misconfiguration",
			Evidence:   evidence,
		})
	}
	return results
}

// ParseHadolintOutput parses Hadolint Dockerfile linter JSON.
func ParseHadolintOutput(data []byte) []NormalizedFinding {
	var items []struct {
		Code    string `json:"code"`
		Level   string `json:"level"`
		Message string `json:"message"`
		Line    int    `json:"line"`
		File    string `json:"file"`
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, item := range items {
		sev := "medium"
		switch strings.ToLower(item.Level) {
		case "error":
			sev = "high"
		case "warning":
			sev = "medium"
		case "info", "style":
			sev = "low"
		}

		filePath := strings.TrimPrefix(item.File, "/src/")
		if filePath == "" {
			filePath = "Dockerfile"
		}

		results = append(results, NormalizedFinding{
			RuleID:     item.Code,
			Title:      item.Message,
			Severity:   sev,
			Confidence: 0.92,
			FilePath:   filePath,
			LineStart:  uint32(item.Line),
			LineEnd:    uint32(item.Line),
			CWE:        "CWE-250: Execution with Unnecessary Privileges",
			OWASP:      "A05:2021-Security Misconfiguration",
			Evidence:   fmt.Sprintf("Dockerfile Line %d: %s (%s)", item.Line, item.Message, item.Code),
		})
	}
	return results
}

// ParseGrypeOutput parses Anchore Grype JSON format.
func ParseGrypeOutput(data []byte) []NormalizedFinding {
	var parsed struct {
		Matches []struct {
			Vulnerability struct {
				ID          string `json:"id"`
				Severity    string `json:"severity"`
				Description string `json:"description"`
				Fix         struct {
					Versions []string `json:"versions"`
				} `json:"fix"`
			} `json:"vulnerability"`
			Artifact struct {
				Name      string `json:"name"`
				Version   string `json:"version"`
				Locations []struct {
					Path string `json:"path"`
				} `json:"locations"`
			} `json:"artifact"`
		} `json:"matches"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, m := range parsed.Matches {
		sev := strings.ToLower(m.Vulnerability.Severity)
		if sev == "" {
			sev = "medium"
		}

		filePath := ""
		if len(m.Artifact.Locations) > 0 {
			filePath = strings.TrimPrefix(m.Artifact.Locations[0].Path, "/src/")
		}

		title := fmt.Sprintf("%s in %s %s", m.Vulnerability.ID, m.Artifact.Name, m.Artifact.Version)
		if m.Vulnerability.Description != "" {
			title = m.Vulnerability.Description
			if len(title) > 250 {
				title = title[:247] + "..."
			}
		}

		evidence := fmt.Sprintf("Package: %s, Version: %s", m.Artifact.Name, m.Artifact.Version)
		if len(m.Vulnerability.Fix.Versions) > 0 {
			evidence += fmt.Sprintf(", Fix Available: %s", strings.Join(m.Vulnerability.Fix.Versions, ", "))
		}

		results = append(results, NormalizedFinding{
			RuleID:     m.Vulnerability.ID,
			Title:      title,
			Severity:   sev,
			Confidence: 0.90,
			FilePath:   filePath,
			CVE:        m.Vulnerability.ID,
			OWASP:      "A06:2021-Vulnerable and Outdated Components",
			Evidence:   evidence,
		})
	}
	return results
}

// ParseNiktoOutput parses Nikto JSON format.
func ParseNiktoOutput(data []byte) []NormalizedFinding {
	var parsed struct {
		Host            string `json:"host"`
		Port            string `json:"port"`
		Vulnerabilities []struct {
			ID     string `json:"id"`
			OSVDB  string `json:"OSVDB"`
			Msg    string `json:"msg"`
			Method string `json:"method"`
			URL    string `json:"url"`
		} `json:"vulnerabilities"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, v := range parsed.Vulnerabilities {
		sev := "medium"
		msgLower := strings.ToLower(v.Msg)
		if strings.Contains(msgLower, "critical") || strings.Contains(msgLower, "remote code") || strings.Contains(msgLower, "sql") {
			sev = "critical"
		} else if strings.Contains(msgLower, "vulnerability") || strings.Contains(msgLower, "traversal") {
			sev = "high"
		} else if strings.Contains(msgLower, "header") || strings.Contains(msgLower, "options") {
			sev = "low"
		}

		ruleID := v.ID
		if ruleID == "" {
			ruleID = v.OSVDB
		}
		if ruleID == "" {
			ruleID = "NIKTO-VULN"
		}

		results = append(results, NormalizedFinding{
			RuleID:     ruleID,
			Title:      v.Msg,
			Severity:   sev,
			Confidence: 0.85,
			Endpoint:   v.URL,
			HTTPMethod: v.Method,
			CWE:        "CWE-16: Configuration",
			OWASP:      "A05:2021-Security Misconfiguration",
			Evidence:   v.Msg,
		})
	}
	return results
}

// ParseTestsslOutput parses testssl.sh JSON format.
func ParseTestsslOutput(data []byte) []NormalizedFinding {
	var items []struct {
		ID       string `json:"id"`
		Severity string `json:"severity"`
		Finding  string `json:"finding"`
		CWE      string `json:"cwe"`
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, item := range items {
		sev := strings.ToLower(item.Severity)
		if sev == "ok" || sev == "info" || sev == "" {
			continue
		}
		if sev == "warn" {
			sev = "medium"
		} else if sev == "fatal" {
			sev = "critical"
		}

		cweStr := item.CWE
		if cweStr == "" {
			cweStr = "CWE-326: Inadequate Encryption Strength"
		}

		results = append(results, NormalizedFinding{
			RuleID:     "TLS-" + item.ID,
			Title:      item.Finding,
			Severity:   sev,
			Confidence: 0.95,
			CWE:        cweStr,
			OWASP:      "A02:2021-Cryptographic Failures",
			Evidence:   item.Finding,
		})
	}
	return results
}

// ParseZapOutput parses OWASP ZAP JSON format.
func ParseZapOutput(data []byte) []NormalizedFinding {
	var parsed struct {
		Site []struct {
			Alerts []struct {
				PluginID string `json:"pluginId"`
				Alert    string `json:"alert"`
				RiskDesc string `json:"riskdesc"`
				Desc     string `json:"desc"`
				CWEID    string `json:"cweid"`
				Instances []struct {
					URI    string `json:"uri"`
					Method string `json:"method"`
				} `json:"instances"`
			} `json:"alerts"`
		} `json:"site"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, site := range parsed.Site {
		for _, a := range site.Alerts {
			sev := "medium"
			riskLower := strings.ToLower(a.RiskDesc)
			if strings.HasPrefix(riskLower, "high") {
				sev = "high"
			} else if strings.HasPrefix(riskLower, "critical") {
				sev = "critical"
			} else if strings.HasPrefix(riskLower, "low") {
				sev = "low"
			} else if strings.HasPrefix(riskLower, "informational") {
				sev = "informational"
			}

			cweStr := ""
			if a.CWEID != "" && a.CWEID != "0" {
				cweStr = "CWE-" + a.CWEID
			}

			endpoint := ""
			method := ""
			if len(a.Instances) > 0 {
				endpoint = a.Instances[0].URI
				method = a.Instances[0].Method
			}

			results = append(results, NormalizedFinding{
				RuleID:     "ZAP-" + a.PluginID,
				Title:      a.Alert,
				Severity:   sev,
				Confidence: 0.90,
				Endpoint:   endpoint,
				HTTPMethod: method,
				CWE:        cweStr,
				OWASP:      "A05:2021-Security Misconfiguration",
				Evidence:   a.Desc,
			})
		}
	}
	return results
}


// ParseCodeqlOutput parses GitHub CodeQL SARIF JSON output.
func ParseCodeqlOutput(data []byte) []NormalizedFinding {
	var sarif struct {
		Runs []struct {
			Tool struct {
				Driver struct {
					Rules []struct {
						ID               string `json:"id"`
						ShortDescription struct {
							Text string `json:"text"`
						} `json:"shortDescription"`
						DefaultConfiguration struct {
							Level string `json:"level"`
						} `json:"defaultConfiguration"`
						Properties struct {
							Tags []string `json:"tags"`
						} `json:"properties"`
					} `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID  string `json:"ruleId"`
				Level   string `json:"level"`
				Message struct {
					Text string `json:"text"`
				} `json:"message"`
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct {
							URI string `json:"uri"`
						} `json:"artifactLocation"`
						Region struct {
							StartLine int `json:"startLine"`
							EndLine   int `json:"endLine"`
						} `json:"region"`
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}

	if err := json.Unmarshal(data, &sarif); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, run := range sarif.Runs {
		ruleTitle := map[string]string{}
		ruleLevel := map[string]string{}
		ruleCWE := map[string]string{}
		for _, rule := range run.Tool.Driver.Rules {
			if rule.ShortDescription.Text != "" {
				ruleTitle[rule.ID] = rule.ShortDescription.Text
			}
			if rule.DefaultConfiguration.Level != "" {
				ruleLevel[rule.ID] = rule.DefaultConfiguration.Level
			}
			for _, tag := range rule.Properties.Tags {
				lower := strings.ToLower(tag)
				if strings.HasPrefix(lower, "external/cwe/cwe-") {
					ruleCWE[rule.ID] = strings.ToUpper(strings.TrimPrefix(lower, "external/cwe/"))
					break
				}
			}
		}

		for _, res := range run.Results {
			ruleID := res.RuleID
			if ruleID == "" {
				ruleID = "codeql.finding"
			}
			level := res.Level
			if level == "" {
				level = ruleLevel[ruleID]
			}
			sev := "medium"
			switch strings.ToLower(level) {
			case "error":
				sev = "high"
			case "warning":
				sev = "medium"
			case "note":
				sev = "low"
			default:
				sev = "informational"
			}

			filePath := ""
			var lineStart, lineEnd uint32
			if len(res.Locations) > 0 {
				loc := res.Locations[0].PhysicalLocation
				filePath = strings.TrimPrefix(loc.ArtifactLocation.URI, "/src/")
				if loc.Region.StartLine > 0 {
					lineStart = uint32(loc.Region.StartLine)
				}
				if loc.Region.EndLine > 0 {
					lineEnd = uint32(loc.Region.EndLine)
				} else {
					lineEnd = lineStart
				}
			}

			title := ruleTitle[ruleID]
			if title == "" {
				title = ruleID
			}
			cwe := ruleCWE[ruleID]
			if cwe == "" {
				cwe = "CWE-79"
			}
			msg := res.Message.Text
			if msg == "" {
				msg = "CodeQL detected vulnerability"
			}
			evidence := msg
			if filePath != "" {
				evidence = fmt.Sprintf("%s in %s:%d", msg, filePath, lineStart)
			}

			results = append(results, NormalizedFinding{
				RuleID:     ruleID,
				Title:      title,
				Severity:   sev,
				Confidence: 0.85,
				AssetType:  "repository",
				FilePath:   filePath,
				LineStart:  lineStart,
				LineEnd:    lineEnd,
				CWE:        cwe,
				OWASP:      "A03:2021-Injection",
				Evidence:   evidence,
			})
		}
	}
	return results
}

// ParseSonarQubeOutput parses SonarQube Scanner JSON issues/hotspots output.
func ParseSonarQubeOutput(data []byte) []NormalizedFinding {
	type SonarIssue struct {
		Rule                     string `json:"rule"`
		SecurityCategory         string `json:"securityCategory"`
		Component                string `json:"component"`
		File                     string `json:"file"`
		Message                  string `json:"message"`
		Severity                 string `json:"severity"`
		VulnerabilityProbability string `json:"vulnerabilityProbability"`
		Line                     int    `json:"line"`
		CWE                      string `json:"cwe"`
		TextRange                struct {
			StartLine int `json:"startLine"`
			EndLine   int `json:"endLine"`
		} `json:"textRange"`
	}
	var parsed struct {
		Issues   []SonarIssue `json:"issues"`
		Hotspots []SonarIssue `json:"hotspots"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	items := parsed.Issues
	if len(items) == 0 {
		items = parsed.Hotspots
	}

	var results []NormalizedFinding
	for _, issue := range items {
		comp := issue.Component
		if comp == "" {
			comp = issue.File
		}
		filePath := strings.TrimLeft(strings.NewReplacer("/src", "", "/repo", "", "secsys-scan:", "").Replace(comp), "/\\")

		rawSev := issue.Severity
		if rawSev == "" {
			rawSev = issue.VulnerabilityProbability
		}
		sev := "medium"
		switch strings.ToUpper(rawSev) {
		case "BLOCKER", "CRITICAL":
			sev = "critical"
		case "MAJOR", "HIGH":
			sev = "high"
		case "MINOR", "MEDIUM":
			sev = "medium"
		case "INFO", "LOW":
			sev = "low"
		default:
			sev = "informational"
		}

		ruleID := issue.Rule
		if ruleID == "" {
			ruleID = issue.SecurityCategory
		}
		if ruleID == "" {
			ruleID = "sonarqube.issue"
		}
		title := issue.Message
		if title == "" {
			title = ruleID
		}
		lineStart := issue.Line
		if lineStart == 0 {
			lineStart = issue.TextRange.StartLine
		}
		lineEnd := issue.TextRange.EndLine
		if lineEnd == 0 {
			lineEnd = lineStart
		}
		cwe := issue.CWE
		if cwe == "" {
			cwe = "CWE-710"
		}
		evidence := title
		if filePath != "" {
			evidence = fmt.Sprintf("%s in %s", title, filePath)
		}

		results = append(results, NormalizedFinding{
			RuleID:     ruleID,
			Title:      title,
			Severity:   sev,
			Confidence: 0.80,
			AssetType:  "repository",
			FilePath:   filePath,
			LineStart:  uint32(lineStart),
			LineEnd:    uint32(lineEnd),
			CWE:        cwe,
			OWASP:      "A05:2021-Security Misconfiguration",
			Evidence:   evidence,
		})
	}
	return results
}

// ParseTrufflehogOutput parses TruffleHog v3 JSONL output with secret redaction.
func ParseTrufflehogOutput(data []byte) []NormalizedFinding {
	var results []NormalizedFinding
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)

	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}

		var item struct {
			DetectorName string `json:"DetectorName"`
			Verified     bool   `json:"Verified"`
			Raw          string `json:"Raw"`
			DecoderName  string `json:"DecoderName"`
			SourceMeta   struct {
				Data struct {
					Filesystem struct {
						File string `json:"file"`
						Line int    `json:"line"`
					} `json:"Filesystem"`
					Git struct {
						File string `json:"file"`
						Line int    `json:"line"`
					} `json:"Git"`
				} `json:"Data"`
			} `json:"SourceMetadata"`
		}

		if err := json.Unmarshal(line, &item); err != nil {
			continue
		}
		if item.DetectorName == "" && item.Raw == "" && item.SourceMeta.Data.Filesystem.File == "" && item.SourceMeta.Data.Git.File == "" {
			continue
		}

		detector := item.DetectorName
		if detector == "" {
			detector = "Secret"
		}
		filePath := item.SourceMeta.Data.Filesystem.File
		lineNum := item.SourceMeta.Data.Filesystem.Line
		if filePath == "" {
			filePath = item.SourceMeta.Data.Git.File
			lineNum = item.SourceMeta.Data.Git.Line
		}
		filePath = strings.TrimLeft(strings.NewReplacer("/src", "", "/repo", "").Replace(filePath), "/\\")

		masked := "******"
		if len(item.Raw) > 6 {
			masked = item.Raw[:3] + "***" + item.Raw[len(item.Raw)-3:]
		}

		sev := "high"
		conf := 0.85
		if item.Verified {
			sev = "critical"
			conf = 0.95
		}

		evidence := fmt.Sprintf("Exposed %s token detected: %s", detector, masked)
		if filePath != "" {
			evidence += fmt.Sprintf(" in %s", filePath)
		}

		results = append(results, NormalizedFinding{
			RuleID:     "trufflehog." + strings.ToLower(detector),
			Title:      fmt.Sprintf("TruffleHog detected %s credential", detector),
			Severity:   sev,
			Confidence: conf,
			AssetType:  "repository",
			FilePath:   filePath,
			LineStart:  uint32(lineNum),
			LineEnd:    uint32(lineNum),
			CWE:        "CWE-798",
			OWASP:      "A07:2021-Identification and Authentication Failures",
			Evidence:   evidence,
		})
	}
	return results
}

// ParseDependencyCheckOutput parses OWASP Dependency-Check JSON output.
func ParseDependencyCheckOutput(data []byte) []NormalizedFinding {
	var parsed struct {
		Dependencies []struct {
			FileName        string `json:"fileName"`
			FilePath        string `json:"filePath"`
			Vulnerabilities []struct {
				Name        string   `json:"name"`
				Severity    string   `json:"severity"`
				Description string   `json:"description"`
				CWEs        []string `json:"cwes"`
				CVSSv3      struct {
					BaseScore float64 `json:"baseScore"`
				} `json:"cvssv3"`
				CVSSv2 struct {
					Score float64 `json:"score"`
				} `json:"cvssv2"`
			} `json:"vulnerabilities"`
		} `json:"dependencies"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for _, dep := range parsed.Dependencies {
		depName := dep.FileName
		if depName == "" {
			depName = dep.FilePath
		}
		if depName == "" {
			depName = "dependency"
		}
		depPath := strings.TrimLeft(strings.NewReplacer("/src", "", "/repo", "").Replace(dep.FilePath), "/\\")
		if depPath == "" {
			depPath = depName
		}

		for _, vuln := range dep.Vulnerabilities {
			cveName := vuln.Name
			if cveName == "" {
				cveName = "CVE-UNKNOWN"
			}
			sev := "medium"
			switch strings.ToUpper(vuln.Severity) {
			case "CRITICAL":
				sev = "critical"
			case "HIGH":
				sev = "high"
			case "MEDIUM", "MODERATE":
				sev = "medium"
			case "LOW":
				sev = "low"
			}

			score := vuln.CVSSv3.BaseScore
			if score == 0 {
				score = vuln.CVSSv2.Score
			}
			cwe := "CWE-1395"
			if len(vuln.CWEs) > 0 && vuln.CWEs[0] != "" {
				cwe = vuln.CWEs[0]
			}
			desc := vuln.Description
			if desc == "" {
				desc = "Known dependency vulnerability."
			}
			if len(desc) > 900 {
				desc = desc[:900] + "..."
			}

			results = append(results, NormalizedFinding{
				RuleID:     cveName,
				Title:      fmt.Sprintf("OWASP DC: %s in %s", cveName, depName),
				Severity:   sev,
				Confidence: 0.85,
				AssetType:  "repository",
				FilePath:   depPath,
				CVE:        cveName,
				CVSS:       score,
				CWE:        cwe,
				OWASP:      "A06:2021-Vulnerable and Outdated Components",
				Evidence:   fmt.Sprintf("%s (%s)", desc, depName),
			})
		}
	}
	return results
}

// ParseKubescapeOutput parses ARMO Kubescape JSON controls output.
func ParseKubescapeOutput(data []byte) []NormalizedFinding {
	type KSControl struct {
		ID               string  `json:"id"`
		ControlID        string  `json:"controlID"`
		Name             string  `json:"name"`
		Status           string  `json:"status"`
		ComplianceStatus string  `json:"complianceStatus"`
		BaseScore        float64 `json:"baseScore"`
		Score            float64 `json:"score"`
		Description      string  `json:"description"`
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}

	var controls []KSControl
	if cBytes, ok := raw["controls"]; ok {
		var list []KSControl
		if err := json.Unmarshal(cBytes, &list); err == nil {
			controls = list
		} else {
			var byID map[string]KSControl
			if err := json.Unmarshal(cBytes, &byID); err == nil {
				for _, c := range byID {
					controls = append(controls, c)
				}
			}
		}
	} else if rBytes, ok := raw["results"]; ok {
		_ = json.Unmarshal(rBytes, &controls)
	}

	var results []NormalizedFinding
	for _, ctrl := range controls {
		status := strings.ToLower(ctrl.Status)
		if status == "" {
			status = strings.ToLower(ctrl.ComplianceStatus)
		}
		if status == "passed" || status == "action_required_none" {
			continue
		}

		ctrlID := ctrl.ID
		if ctrlID == "" {
			ctrlID = ctrl.ControlID
		}
		if ctrlID == "" {
			ctrlID = "kubescape.misconfig"
		}
		name := ctrl.Name
		if name == "" {
			name = ctrlID
		}
		score := ctrl.BaseScore
		if score == 0 {
			score = ctrl.Score
		}
		if score == 0 {
			score = 5.0
		}
		sev := "low"
		if score >= 8.0 {
			sev = "high"
		} else if score >= 4.0 {
			sev = "medium"
		}
		desc := ctrl.Description
		if desc == "" {
			desc = "Kubernetes security posture issue"
		}

		results = append(results, NormalizedFinding{
			RuleID:     ctrlID,
			Title:      fmt.Sprintf("Kubescape: %s", name),
			Severity:   sev,
			Confidence: 0.85,
			AssetType:  "repository",
			FilePath:   "k8s/manifest.yaml",
			CWE:        "CWE-1008",
			OWASP:      "A05:2021-Security Misconfiguration",
			Evidence:   fmt.Sprintf("%s - %s", name, desc),
		})
	}
	return results
}

// ParseWapitiOutput parses Wapiti JSON vulnerabilities and anomalies output.
func ParseWapitiOutput(data []byte) []NormalizedFinding {
	type WapitiItem struct {
		Method    string `json:"method"`
		Path      string `json:"path"`
		Parameter string `json:"parameter"`
		Info      string `json:"info"`
	}
	var parsed struct {
		Vulnerabilities map[string][]WapitiItem `json:"vulnerabilities"`
		Anomalies       map[string][]WapitiItem `json:"anomalies"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	slug := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.NewReplacer(" ", "-", "/", "-", "_", "-").Replace(s)
		return s
	}

	catSeverity := func(cat string) string {
		c := strings.ToLower(cat)
		switch {
		case strings.Contains(c, "sql") || strings.Contains(c, "command") || strings.Contains(c, "rce") || strings.Contains(c, "ssrf"):
			return "critical"
		case strings.Contains(c, "xss") || strings.Contains(c, "csrf") || strings.Contains(c, "file_inclusion") || strings.Contains(c, "upload"):
			return "high"
		case strings.Contains(c, "redirect") || strings.Contains(c, "crlf") || strings.Contains(c, "xxe"):
			return "medium"
		default:
			return "low"
		}
	}

	catCWE := func(cat string) string {
		c := strings.ToLower(cat)
		switch {
		case strings.Contains(c, "sql"):
			return "CWE-89"
		case strings.Contains(c, "xss"):
			return "CWE-79"
		case strings.Contains(c, "ssrf"):
			return "CWE-918"
		case strings.Contains(c, "csrf"):
			return "CWE-352"
		case strings.Contains(c, "crlf"):
			return "CWE-113"
		default:
			return "CWE-20"
		}
	}

	var results []NormalizedFinding
	for category, items := range parsed.Vulnerabilities {
		for _, item := range items {
			method := item.Method
			if method == "" {
				method = "GET"
			}
			path := item.Path
			if path == "" {
				path = "/"
			}
			title := fmt.Sprintf("Wapiti: %s", category)
			if item.Parameter != "" {
				title += fmt.Sprintf(" in parameter '%s'", item.Parameter)
			}
			evidence := fmt.Sprintf("%s identified at %s %s", category, method, path)
			if item.Parameter != "" {
				evidence += fmt.Sprintf(" (Parameter: %s)", item.Parameter)
			}

			results = append(results, NormalizedFinding{
				RuleID:     "wapiti." + slug(category),
				Title:      title,
				Severity:   catSeverity(category),
				Confidence: 0.85,
				AssetType:  "web_target",
				Endpoint:   path,
				HTTPMethod: method,
				CWE:        catCWE(category),
				OWASP:      "A03:2021-Injection",
				Evidence:   evidence,
			})
		}
	}

	for category, items := range parsed.Anomalies {
		for _, item := range items {
			method := item.Method
			if method == "" {
				method = "GET"
			}
			path := item.Path
			if path == "" {
				path = "/"
			}
			evidence := item.Info
			if evidence == "" {
				evidence = fmt.Sprintf("Anomaly detected in %s", category)
			}
			results = append(results, NormalizedFinding{
				RuleID:     "wapiti.anomaly." + slug(category),
				Title:      fmt.Sprintf("Wapiti Anomaly: %s", category),
				Severity:   "low",
				Confidence: 0.70,
				AssetType:  "web_target",
				Endpoint:   path,
				HTTPMethod: method,
				CWE:        "CWE-200",
				OWASP:      "A05:2021-Security Misconfiguration",
				Evidence:   evidence,
			})
		}
	}
	return results
}

// ParseWuppieFuzzOutput parses WuppieFuzz REST API fuzzer JSON output.
func ParseWuppieFuzzOutput(data []byte) []NormalizedFinding {
	type FuzzItem struct {
		Method         string `json:"method"`
		HTTPMethod     string `json:"http_method"`
		Endpoint       string `json:"endpoint"`
		Path           string `json:"path"`
		Type           string `json:"type"`
		AnomalyType    string `json:"anomaly_type"`
		StatusCode     int    `json:"status_code"`
		ResponseStatus int    `json:"response_status"`
	}
	var parsed struct {
		Findings  []FuzzItem `json:"findings"`
		Anomalies []FuzzItem `json:"anomalies"`
		Results   []FuzzItem `json:"results"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	items := parsed.Findings
	if len(items) == 0 {
		items = parsed.Anomalies
	}
	if len(items) == 0 {
		items = parsed.Results
	}

	var results []NormalizedFinding
	for _, item := range items {
		method := item.Method
		if method == "" {
			method = item.HTTPMethod
		}
		if method == "" {
			method = "POST"
		}
		endpoint := item.Endpoint
		if endpoint == "" {
			endpoint = item.Path
		}
		if endpoint == "" {
			endpoint = "/api"
		}
		ftype := item.Type
		if ftype == "" {
			ftype = item.AnomalyType
		}
		if ftype == "" {
			ftype = "API Fuzzing Anomaly"
		}
		code := item.StatusCode
		if code == 0 {
			code = item.ResponseStatus
		}
		if code == 0 {
			code = 500
		}
		sev := "medium"
		if code >= 500 {
			sev = "high"
		}

		ruleSlug := strings.NewReplacer(" ", "-", "/", "-").Replace(strings.ToLower(ftype))
		results = append(results, NormalizedFinding{
			RuleID:     "wuppiefuzz." + ruleSlug,
			Title:      fmt.Sprintf("WuppieFuzz: %s on %s %s", ftype, method, endpoint),
			Severity:   sev,
			Confidence: 0.80,
			AssetType:  "api_target",
			Endpoint:   endpoint,
			HTTPMethod: method,
			CWE:        "CWE-20",
			OWASP:      "A04:2021-Insecure Design",
			Evidence:   fmt.Sprintf("Fuzzing triggered %d anomaly: %s on %s %s", code, ftype, method, endpoint),
		})
	}
	return results
}

// ParseMobSFOutput parses MobSFScan JSON output for Android/iOS mobile repositories.
func ParseMobSFOutput(data []byte) []NormalizedFinding {
	var parsed struct {
		Results map[string]struct {
			Metadata struct {
				Description string `json:"description"`
				Severity    string `json:"severity"`
				OwaspMobile string `json:"owasp-mobile"`
				CWE         string `json:"cwe"`
			} `json:"metadata"`
			Files []struct {
				FilePath    string `json:"file_path"`
				MatchLines  []int  `json:"match_lines"`
				MatchString string `json:"match_string"`
			} `json:"files"`
		} `json:"results"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil
	}

	var results []NormalizedFinding
	for ruleID, ruleData := range parsed.Results {
		desc := ruleData.Metadata.Description
		if desc == "" {
			desc = fmt.Sprintf("MobSF security finding: %s", ruleID)
		}
		sev := "informational"
		switch strings.ToUpper(ruleData.Metadata.Severity) {
		case "ERROR":
			sev = "high"
		case "WARNING":
			sev = "medium"
		case "INFO":
			sev = "low"
		}
		owasp := ruleData.Metadata.OwaspMobile
		if owasp == "" {
			owasp = "OWASP Mobile Top 10"
		}
		cwe := ruleData.Metadata.CWE
		if cwe == "" {
			cwe = "CWE-200"
		}

		if len(ruleData.Files) == 0 {
			results = append(results, NormalizedFinding{
				RuleID:     ruleID,
				Title:      fmt.Sprintf("MobSF: %s", desc),
				Severity:   sev,
				Confidence: 0.85,
				AssetType:  "mobile",
				FilePath:   "Mobile Manifest / Config",
				LineStart:  1,
				LineEnd:    1,
				CWE:        cwe,
				OWASP:      owasp,
				Evidence:   desc,
			})
			continue
		}

		for _, f := range ruleData.Files {
			cleanPath := strings.TrimLeft(strings.NewReplacer("/src", "", "/repo", "").Replace(f.FilePath), "/\\")
			if cleanPath == "" {
				cleanPath = "Mobile Source Code"
			}
			var lineStart, lineEnd uint32 = 1, 1
			if len(f.MatchLines) >= 1 && f.MatchLines[0] > 0 {
				lineStart = uint32(f.MatchLines[0])
				lineEnd = lineStart
			}
			if len(f.MatchLines) >= 2 && f.MatchLines[1] > 0 {
				lineEnd = uint32(f.MatchLines[1])
			}
			evidence := desc
			if f.MatchString != "" {
				evidence = fmt.Sprintf("%s | Snippet: %s", desc, f.MatchString)
			}

			results = append(results, NormalizedFinding{
				RuleID:     ruleID,
				Title:      fmt.Sprintf("MobSF: %s", desc),
				Severity:   sev,
				Confidence: 0.85,
				AssetType:  "mobile",
				FilePath:   cleanPath,
				LineStart:  lineStart,
				LineEnd:    lineEnd,
				CWE:        cwe,
				OWASP:      owasp,
				Evidence:   evidence,
			})
		}
	}
	return results
}
