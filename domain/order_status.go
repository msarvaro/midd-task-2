package domain

import "slices"

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusConfirmed Status = "CONFIRMED"
	StatusCompleted Status = "COMPLETED"
	StatusCancelled Status = "CANCELLED"
)

var StatusesAllowedToComplete = []Status{StatusConfirmed}

var StatusesAllowedToTransfer = []Status{StatusPending, StatusConfirmed}

func (s Status) String() string { return string(s) }

func (s Status) Eq(to Status) bool { return s == to }

func (s Status) Neq(to Status) bool { return s != to }

func (s Status) CanComplete() bool {
	return slices.Contains(StatusesAllowedToComplete, s)
}

func (s Status) CanTransfer() bool {
	return slices.Contains(StatusesAllowedToTransfer, s)
}
