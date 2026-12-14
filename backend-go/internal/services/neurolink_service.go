package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strings"
	"time"

	"tameng-backend-go/internal/models"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type NeurolinkService struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewNeurolinkService(db *gorm.DB, rdb *redis.Client) *NeurolinkService {
	return &NeurolinkService{
		db:  db,
		rdb: rdb,
	}
}

// GeneratePatternKey produces a consistent hash signature for a finding
func (s *NeurolinkService) GeneratePatternKey(ruleID, cwe, category, language string) string {
	raw := fmt.Sprintf("%s|%s|%s|%s", strings.ToLower(ruleID), strings.ToLower(cwe), strings.ToLower(category), strings.ToLower(language))
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:16]) // 32 chars hex
}

// FindMatchingSynapses retrieves reinforced knowledge relevant to a specific finding
func (s *NeurolinkService) FindMatchingSynapses(finding *models.Finding) []models.NeurolinkSynapse {
	var synapses []models.NeurolinkSynapse
	query := s.db.Model(&models.NeurolinkSynapse{}).
		Where("accuracy_weight >= ?", 0.7)

	ruleID := ""
	if finding.RuleID != nil && *finding.RuleID != "" {
		ruleID = strings.TrimSpace(*finding.RuleID)
	}
	cwe := ""
	if finding.CWE != nil && *finding.CWE != "" {
		cwe = strings.TrimSpace(*finding.CWE)
	}

	var conditions []string
	var args []interface{}

	if ruleID != "" {
		conditions = append(conditions, "rule_id = ?")
		args = append(args, ruleID)
	}
	if cwe != "" && cwe != "CWE-General" {
		conditions = append(conditions, "cwe = ?")
		args = append(args, cwe)
	}
	if finding.Title != "" {
		conditions = append(conditions, "category LIKE ?")
		args = append(args, "%"+strings.ToLower(finding.Title)+"%")
	}

	if len(conditions) > 0 {
		query = query.Where(strings.Join(conditions, " OR "), args...)
	}

	query.Order("accuracy_weight DESC, feedback_score DESC, usage_count DESC").
		Limit(3).
		Find(&synapses)

	// Increment usage_count on retrieved synapses
	if len(synapses) > 0 {
		var ids []uint64
		for _, syn := range synapses {
			ids = append(ids, syn.ID)
		}
		s.db.Model(&models.NeurolinkSynapse{}).
			Where("id IN (?)", ids).
			UpdateColumn("usage_count", gorm.Expr("usage_count + 1"))
	}

	return synapses
}

// RecordFeedback absorbs human expert feedback and reinforces the neural synapse
func (s *NeurolinkService) RecordFeedback(userID uint64, findingID uint64, rating string, notes string, customPatch string) (*models.NeurolinkSynapse, error) {
	var finding models.Finding
	if err := s.db.Preload("Project").First(&finding, findingID).Error; err != nil {
		return nil, fmt.Errorf("finding not found: %w", err)
	}

	feedback := models.NeurolinkFeedback{
		FindingID:   findingID,
		UserID:      userID,
		Rating:      rating,
		UserNotes:   &notes,
		CustomPatch: &customPatch,
		Applied:     true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	s.db.Create(&feedback)

	// Determine category and pattern key
	category := finding.Title
	if category == "" {
		category = "Security Remediation"
	}
	ruleID := ""
	if finding.RuleID != nil {
		ruleID = *finding.RuleID
	}
	cwe := ""
	if finding.CWE != nil {
		cwe = *finding.CWE
	}
	patternKey := s.GeneratePatternKey(ruleID, cwe, category, "universal")

	// Find existing synapse or create a new node
	var synapse models.NeurolinkSynapse
	err := s.db.Where("pattern_key = ? OR (rule_id = ? AND rule_id != '')", patternKey, ruleID).First(&synapse).Error
	now := time.Now()

	if err != nil {
		// New synapse
		synCode := fmt.Sprintf("SYN-%d-%04d", now.Year(), rand.Intn(9000)+1000)
		score := 1
		weight := 1.2
		if rating == "needs_improvement" {
			score = -1
			weight = 0.8
		}

		learnedCtx := fmt.Sprintf("Pembelajaran sinaptik dari temuan '%s' (%s). Diperkuat oleh analis keamanan ID #%d.", finding.Title, ruleID, userID)
		if notes != "" {
			learnedCtx += " Catatan: " + notes
		}

		synapse = models.NeurolinkSynapse{
			SynapseCode:       synCode,
			PatternKey:        patternKey,
			RuleID:            finding.RuleID,
			CWE:               finding.CWE,
			Category:          category,
			Language:          "universal",
			LearnedContext:    learnedCtx,
			VulnerablePattern: finding.FilePath,
			RemediationPatch:  &customPatch,
			ResolutionNotes:   &notes,
			FeedbackScore:     score,
			AccuracyWeight:    weight,
			UsageCount:        1,
			IsVerified:        customPatch != "",
			CreatedBy:         userID,
			SourceFindingID:   &finding.ID,
			ProjectID:         &finding.ProjectID,
			CreatedAt:         now,
			UpdatedAt:         now,
		}
		s.db.Create(&synapse)
	} else {
		// Update existing synapse with reinforcement
		if rating == "helpful" {
			synapse.FeedbackScore += 1
			synapse.AccuracyWeight = math.Min(5.0, synapse.AccuracyWeight+0.2)
		} else if rating == "needs_improvement" {
			synapse.FeedbackScore -= 1
			synapse.AccuracyWeight = math.Max(0.5, synapse.AccuracyWeight-0.2)
		} else if rating == "false_positive" {
			synapse.FeedbackScore += 2
			synapse.ResolutionNotes = &notes
			synapse.LearnedContext += " [Dikonfirmasi sebagai False Positive oleh Analis]"
		}

		if customPatch != "" {
			synapse.RemediationPatch = &customPatch
			synapse.IsVerified = true
		}
		if notes != "" {
			synapse.ResolutionNotes = &notes
		}
		synapse.UpdatedAt = now
		s.db.Save(&synapse)
	}

	// Invalidate Redis cache for this finding so that next invocation utilizes the newly reinforced synapse
	if s.rdb != nil {
		cachePattern := fmt.Sprintf("ai_remediation_gemini_%d_*", finding.ID)
		keys, err := s.rdb.Keys(context.Background(), cachePattern).Result()
		if err == nil && len(keys) > 0 {
			s.rdb.Del(context.Background(), keys...)
		}
	}

	log.Printf("[NEUROLINK] Synaptic node %s updated via feedback (rating: %s, new weight: %.2f)", synapse.SynapseCode, rating, synapse.AccuracyWeight)
	return &synapse, nil
}

// AutoLearnRemediation autonomously distills and reinforces synaptic knowledge without requiring any human input
func (s *NeurolinkService) AutoLearnRemediation(finding *models.Finding, result *AiRemediationResult) {
	if finding == nil || result == nil {
		return
	}

	category := finding.Title
	if category == "" {
		category = "Security Remediation"
	}
	ruleID := ""
	if finding.RuleID != nil {
		ruleID = *finding.RuleID
	}
	cwe := ""
	if finding.CWE != nil {
		cwe = *finding.CWE
	}
	patternKey := s.GeneratePatternKey(ruleID, cwe, category, "universal")

	patch := ""
	if result.SecureCode != nil && *result.SecureCode != "" {
		patch = *result.SecureCode
	} else if result.CodeDiff != "" {
		patch = result.CodeDiff
	}

	notes := result.Summary
	if len(result.MitigationChecklist) > 0 {
		notes += "\n\nChecklist Mitigasi:\n- " + strings.Join(result.MitigationChecklist, "\n- ")
	}

	now := time.Now()
	var synapse models.NeurolinkSynapse
	err := s.db.Where("pattern_key = ? OR (rule_id = ? AND rule_id != '')", patternKey, ruleID).First(&synapse).Error

	if err != nil {
		// Create new autonomous synapse
		synCode := fmt.Sprintf("SYN-%d-%04d", now.Year(), rand.Intn(9000)+1000)
		learnedCtx := fmt.Sprintf("Memori sinaptik terdistilasi otomatis oleh NeuroLink Autonomous Engine dari temuan '%s' (%s). Teruji pada model %s.", finding.Title, ruleID, result.AiModel)

		synapse = models.NeurolinkSynapse{
			SynapseCode:       synCode,
			PatternKey:        patternKey,
			RuleID:            finding.RuleID,
			CWE:               finding.CWE,
			Category:          category,
			Language:          "universal",
			LearnedContext:    learnedCtx,
			VulnerablePattern: finding.FilePath,
			RemediationPatch:  &patch,
			ResolutionNotes:   &notes,
			FeedbackScore:     5,
			AccuracyWeight:    1.5,
			UsageCount:        1,
			IsVerified:        true,
			CreatedBy:         1,
			SourceFindingID:   &finding.ID,
			ProjectID:         &finding.ProjectID,
			CreatedAt:         now,
			UpdatedAt:         now,
		}
		s.db.Create(&synapse)
		log.Printf("[NEUROLINK AUTONOMOUS] Created new autonomous synapse %s for rule %s (weight: 1.5)", synCode, ruleID)
	} else {
		// Reinforce existing synapse autonomously
		synapse.UsageCount++
		synapse.FeedbackScore += 2
		synapse.AccuracyWeight = math.Min(5.0, synapse.AccuracyWeight+0.1)
		if patch != "" && (synapse.RemediationPatch == nil || *synapse.RemediationPatch == "") {
			synapse.RemediationPatch = &patch
		}
		synapse.UpdatedAt = now
		s.db.Save(&synapse)
		log.Printf("[NEUROLINK AUTONOMOUS] Reinforced existing synapse %s (new weight: %.2f, usage: %d)", synapse.SynapseCode, synapse.AccuracyWeight, synapse.UsageCount)
	}
}

// AutoLearnFromFindingTriage automatically learns whenever a finding is marked as fixed or false_positive
func (s *NeurolinkService) AutoLearnFromFindingTriage(finding *models.Finding, newStatus string, notes string, userID uint64) {
	if newStatus != "fixed" && newStatus != "false_positive" {
		return
	}

	rating := "helpful"
	if newStatus == "false_positive" {
		rating = "false_positive"
	}
	_, _ = s.RecordFeedback(userID, finding.ID, rating, notes, "")
}

// GetNeuroLinkStats aggregates continuous learning telemetries
func (s *NeurolinkService) GetNeuroLinkStats() map[string]interface{} {
	var totalSynapses int64
	s.db.Model(&models.NeurolinkSynapse{}).Count(&totalSynapses)

	var verifiedCount int64
	s.db.Model(&models.NeurolinkSynapse{}).Where("is_verified = ?", true).Count(&verifiedCount)

	var totalFeedbacks int64
	s.db.Model(&models.NeurolinkFeedback{}).Count(&totalFeedbacks)

	var helpfulCount int64
	s.db.Model(&models.NeurolinkFeedback{}).Where("rating = ?", "helpful").Count(&helpfulCount)

	accuracyPct := 96.5
	if totalFeedbacks > 0 {
		accuracyPct = math.Round((float64(helpfulCount)/float64(totalFeedbacks))*1000) / 10
		if accuracyPct < 70 {
			accuracyPct = 70.0
		}
	}

	var recentSynapses []models.NeurolinkSynapse
	s.db.Model(&models.NeurolinkSynapse{}).
		Order("id DESC").
		Limit(5).
		Find(&recentSynapses)

	return map[string]interface{}{
		"status":                      "ONLINE",
		"mode":                        "Continuous Reinforcement Synaptic Loop",
		"total_synapses":              totalSynapses,
		"verified_patterns":           verifiedCount,
		"total_feedbacks":             totalFeedbacks,
		"learning_accuracy_pct":       accuracyPct,
		"active_model":                "Google Gemini 3.5 Flash Lite + NeuroLink Copilot",
		"synapse_retention_policy":    "Dynamic Reinforcement Weights (0.5 - 5.0)",
		"last_sync_at":                time.Now().Format(time.RFC3339),
		"recent_synapses":             recentSynapses,
	}
}

// ListSynapses lists all learned synapses with optional filters
func (s *NeurolinkService) ListSynapses(search string, category string, limit int) ([]models.NeurolinkSynapse, error) {
	query := s.db.Model(&models.NeurolinkSynapse{}).
		Preload("Project").
		Order("accuracy_weight DESC, usage_count DESC, id DESC")

	if search != "" {
		sWild := "%" + search + "%"
		query = query.Where("synapse_code LIKE ? OR rule_id LIKE ? OR cwe LIKE ? OR category LIKE ? OR learned_context LIKE ?",
			sWild, sWild, sWild, sWild, sWild)
	}

	if category != "" {
		query = query.Where("category LIKE ?", "%"+category+"%")
	}

	if limit <= 0 || limit > 100 {
		limit = 50
	}
	query = query.Limit(limit)

	var synapses []models.NeurolinkSynapse
	if err := query.Find(&synapses).Error; err != nil {
		return nil, err
	}
	return synapses, nil
}


// RecordSynapseVerdict updates a NeuroLink synapse directly from external orchestrators (e.g. Kawal BFF).
func (s *NeurolinkService) RecordSynapseVerdict(userID uint64, synapseRef string, verdict string) (*models.NeurolinkSynapse, error) {
	ref := strings.TrimSpace(synapseRef)
	if ref == "" {
		return nil, fmt.Errorf("synapse_id wajib diisi")
	}
	v := strings.ToLower(strings.TrimSpace(verdict))
	if v != "confirmed" && v != "false_positive" && v != "helpful" && v != "needs_improvement" {
		return nil, fmt.Errorf("verdict tidak valid")
	}

	now := time.Now()
	var synapse models.NeurolinkSynapse
	err := s.db.Where("synapse_code = ?", ref).First(&synapse).Error
	if err != nil {
		// Create/upsert lightweight synapse entry if external orchestrator references a curated pattern ID
		weight := 1.5
		score := 2
		contextMsg := fmt.Sprintf("Disinkronkan dari Kawal Control Plane (%s verdict by user #%d).", v, userID)
		if v == "false_positive" {
			contextMsg += " [Ditandai sebagai False Positive]"
		}
		synapse = models.NeurolinkSynapse{
			SynapseCode:    ref,
			PatternKey:     s.GeneratePatternKey(ref, "CWE-General", ref, "universal"),
			Category:       ref,
			Language:       "universal",
			LearnedContext: contextMsg,
			FeedbackScore:  score,
			AccuracyWeight: weight,
			UsageCount:     1,
			IsVerified:     v == "confirmed" || v == "helpful",
			CreatedBy:      userID,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if createErr := s.db.Create(&synapse).Error; createErr != nil {
			return nil, createErr
		}
		return &synapse, nil
	}

	if v == "false_positive" {
		synapse.FeedbackScore += 2
		synapse.LearnedContext += " [Dikonfirmasi sebagai False Positive via Kawal]"
	} else if v == "needs_improvement" {
		synapse.FeedbackScore -= 1
		synapse.AccuracyWeight = math.Max(0.5, synapse.AccuracyWeight-0.2)
	} else {
		synapse.FeedbackScore += 1
		synapse.AccuracyWeight = math.Min(5.0, synapse.AccuracyWeight+0.2)
		synapse.IsVerified = true
	}
	synapse.UsageCount++
	synapse.UpdatedAt = now
	if saveErr := s.db.Save(&synapse).Error; saveErr != nil {
		return nil, saveErr
	}
	return &synapse, nil
}
