package domain

import "time"

type AuditLog struct {
	ID         string
	ResourceID string
	Action     string
	ActorID    *string
	ActorRole  ChangedByRole
	Details    map[string]any
	CreatedAt  time.Time
}

func NewAuditLog(resourceID, action string, actorID *string, actorRole ChangedByRole, details map[string]any) *AuditLog {
	return &AuditLog{
		ResourceID: resourceID,
		Action:     action,
		ActorID:    actorID,
		ActorRole:  actorRole,
		Details:    details,
		CreatedAt:  time.Now(),
	}
}
