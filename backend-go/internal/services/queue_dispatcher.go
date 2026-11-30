package services

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type JobRecord struct {
	ID          uint64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Queue       string  `gorm:"size:255;not null" json:"queue"`
	Payload     string  `gorm:"type:longtext;not null" json:"payload"`
	Attempts    uint8   `gorm:"not null" json:"attempts"`
	ReservedAt  *uint32 `json:"reserved_at"`
	AvailableAt uint32  `gorm:"not null" json:"available_at"`
	CreatedAt   uint32  `gorm:"not null" json:"created_at"`
}

func (JobRecord) TableName() string {
	return "jobs"
}

// DispatchRunScanJob records a native Go scan queue entry for audit/observability.
// The native Go scanner worker (internal/scanner/scanner_runner.go) picks up queued scan_jobs directly.
func DispatchRunScanJob(db *gorm.DB, scanJobID uint64, userID uint64) error {
	nowUnix := uint32(time.Now().Unix())
	jobUUID := uuid.New().String()

	payloadMap := map[string]interface{}{
		"uuid":        jobUUID,
		"worker":      "tameng-backend-go",
		"job":         "scanner.RunScanJob",
		"scan_job_id": scanJobID,
		"user_id":     userID,
		"created_at":  nowUnix,
	}

	payloadBytes, err := json.Marshal(payloadMap)
	if err != nil {
		return err
	}

	job := JobRecord{
		Queue:       "go-scanner",
		Payload:     string(payloadBytes),
		Attempts:    0,
		ReservedAt:  nil,
		AvailableAt: nowUnix,
		CreatedAt:   nowUnix,
	}

	return db.Create(&job).Error
}
