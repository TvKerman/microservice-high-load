package utils

import (
	"log"
	"time"
)

type AuditEntry struct {
	Action    string    `json:"action"`
	UserID    int       `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

var auditCh = make(chan AuditEntry, 10000)

func InitAuditLogger() {
	go func() {
		for entry := range auditCh {
			log.Printf("[AUDIT] action=%s user_id=%d time=%s",
				entry.Action, entry.UserID, entry.Timestamp.Format(time.RFC3339))
		}
	}()
}

func LogUserActionAsync(action string, userID int) {
	select {
	case auditCh <- AuditEntry{
		Action:    action,
		UserID:    userID,
		Timestamp: time.Now(),
	}:
	default:
		log.Printf("[AUDIT] channel full, dropped action=%s user_id=%d", action, userID)
	}
}
