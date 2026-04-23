package domain

import "time"

type OrderStatusHistory struct {
	Entries   OrderStatusHistoryEntries
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewOrderStatusHistory(entries OrderStatusHistoryEntries) OrderStatusHistory {
	now := time.Now()
	return OrderStatusHistory{
		Entries:   entries,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

type OrderStatusHistoryEntry struct {
	Status        Status
	ChangedByID   *string
	ChangedByRole ChangedByRole
	CreatedAt     time.Time
}

func NewOrderStatusHistoryEntry(newStatus Status, changedByID *string, changedByRole ChangedByRole) OrderStatusHistoryEntry {
	return OrderStatusHistoryEntry{
		Status:        newStatus,
		ChangedByID:   changedByID,
		ChangedByRole: changedByRole,
		CreatedAt:     time.Now(),
	}
}

type OrderStatusHistoryEntries []OrderStatusHistoryEntry
