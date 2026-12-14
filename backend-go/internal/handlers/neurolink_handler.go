package handlers

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"tameng-backend-go/internal/models"
	"tameng-backend-go/internal/services"

	"github.com/gin-gonic/gin"
)

type NeurolinkHandler struct {
	neurolinkService *services.NeurolinkService
}

func NewNeurolinkHandler(neurolinkService *services.NeurolinkService) *NeurolinkHandler {
	return &NeurolinkHandler{
		neurolinkService: neurolinkService,
	}
}

// Stats handles GET /api/neurolink/stats
func (h *NeurolinkHandler) Stats(c *gin.Context) {
	stats := h.neurolinkService.GetNeuroLinkStats()
	c.JSON(http.StatusOK, gin.H{
		"total_synapses":    stats["total_synapses"],
		"verified_patterns": stats["verified_patterns"],
		"feedback_count":    stats["total_feedbacks"],
		"neurolink":         stats,
	})
}

// ListSynapses handles GET /api/neurolink/synapses
func (h *NeurolinkHandler) ListSynapses(c *gin.Context) {
	search := c.Query("search")
	category := c.Query("category")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	synapses, err := h.neurolinkService.ListSynapses(search, category, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil jaringan sinapsis NeuroLink."})
		return
	}

	// Format synapses with Kawal-compatible summary fields alongside native Tameng metadata
	items := make([]gin.H, 0, len(synapses))
	for _, s := range synapses {
		engine := "tameng_ai"
		if s.RuleID != nil && *s.RuleID != "" {
			ruleLower := strings.ToLower(*s.RuleID)
			switch {
			case strings.Contains(ruleLower, "gitleaks"):
				engine = "gitleaks"
			case strings.Contains(ruleLower, "trufflehog"):
				engine = "trufflehog"
			case strings.Contains(ruleLower, "zap"):
				engine = "zap"
			case strings.Contains(ruleLower, "nuclei") || strings.Contains(ruleLower, "cve-2026"):
				engine = "nuclei"
			case strings.Contains(ruleLower, "trivy") || strings.Contains(ruleLower, "cve-"):
				engine = "trivy"
			default:
				engine = "semgrep"
			}
		}
		conf := math.Min(0.99, math.Max(0.5, s.AccuracyWeight/5.0))
		verdict := "needs_validation"
		if strings.Contains(strings.ToLower(s.LearnedContext), "false positive") {
			verdict = "false_positive"
		} else if s.IsVerified {
			verdict = "confirmed"
		}

		items = append(items, gin.H{
			"id":                s.SynapseCode,
			"numeric_id":        s.ID,
			"synapse_code":      s.SynapseCode,
			"pattern_key":       s.PatternKey,
			"rule_id":           s.RuleID,
			"cwe":               s.CWE,
			"category":          s.Category,
			"engine":            engine,
			"pattern":           s.Category,
			"confidence":        math.Round(conf*100) / 100,
			"verdict":           verdict,
			"hits":              s.UsageCount,
			"accuracy_weight":   s.AccuracyWeight,
			"feedback_score":    s.FeedbackScore,
			"is_verified":       s.IsVerified,
			"learned_context":   s.LearnedContext,
			"remediation_patch": s.RemediationPatch,
			"created_at":        s.CreatedAt,
			"updated_at":        s.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"synapses": items,
		"count":    len(items),
	})
}

// SubmitFeedback handles POST /api/neurolink/feedback
func (h *NeurolinkHandler) SubmitFeedback(c *gin.Context) {
	val, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Unauthenticated."})
		return
	}
	user := val.(*models.User)

	var req struct {
		FindingID   uint64 `json:"finding_id"`
		Rating      string `json:"rating"` // helpful, needs_improvement, false_positive
		SynapseID   string `json:"synapse_id"`
		Verdict     string `json:"verdict"` // confirmed, false_positive
		Notes       string `json:"notes"`
		CustomPatch string `json:"custom_patch"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Payload feedback tidak valid."})
		return
	}

	if req.FindingID > 0 && req.Rating != "" {
		synapse, err := h.neurolinkService.RecordFeedback(user.ID, req.FindingID, req.Rating, req.Notes, req.CustomPatch)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "Feedback berhasil diserap ke dalam memori sinaptik NeuroLink.",
			"synapse": synapse,
		})
		return
	}

	if strings.TrimSpace(req.SynapseID) != "" && strings.TrimSpace(req.Verdict) != "" {
		synapse, err := h.neurolinkService.RecordSynapseVerdict(user.ID, req.SynapseID, req.Verdict)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "Verdict sinapsis NeuroLink berhasil disinkronkan.",
			"synapse": synapse,
		})
		return
	}

	c.JSON(http.StatusUnprocessableEntity, gin.H{
		"message": "Harap sertakan finding_id + rating atau synapse_id + verdict.",
	})
}
