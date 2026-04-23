package domain

import (
	"time"
)

type Amount int64

type Order struct {
	ID            string
	CustomerID    string
	Status        Status
	Total         Amount
	StatusHistory OrderStatusHistory
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewOrder(id, customerID string, total Amount) *Order {
	now := time.Now()
	return &Order{
		ID:         id,
		CustomerID: customerID,
		Status:     StatusPending,
		Total:      total,
		StatusHistory: NewOrderStatusHistory(OrderStatusHistoryEntries{
			NewOrderStatusHistoryEntry(StatusPending, nil, ChangedBySystem),
		}),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (o *Order) Complete(by *string, byRole ChangedByRole) error {
	if o.Status.Eq(StatusCompleted) {
		return ErrAlreadyCompleted
	}
	if !o.Status.CanComplete() {
		return ErrOrderStatusNotComplete
	}
	o.StatusChanged(StatusCompleted, by, byRole)
	o.Status = StatusCompleted
	o.UpdatedAt = time.Now()
	return nil
}

// status permits a transfer. Mutates the receiver on success.
func (o *Order) Transfer(newCustomerID string, by *string, byRole ChangedByRole) error {
	if newCustomerID == "" {
		return ErrInvalidCustomerID
	}
	if newCustomerID == o.CustomerID {
		return ErrSameCustomer
	}
	if !o.Status.CanTransfer() {
		return ErrInvalidStatus
	}
	o.CustomerID = newCustomerID
	o.UpdatedAt = time.Now()
	return nil
}

func (o *Order) StatusChanged(newStatus Status, changedByID *string, changedByRole ChangedByRole) {
	if o.Status.Eq(newStatus) {
		return
	}
	o.StatusHistory.Entries = append(
		o.StatusHistory.Entries,
		NewOrderStatusHistoryEntry(newStatus, changedByID, changedByRole),
	)
	o.StatusHistory.UpdatedAt = time.Now()
}
