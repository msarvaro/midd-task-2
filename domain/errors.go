package domain

import "errors"

type ChangedByRole string

const (
	ChangedByUser   ChangedByRole = "user"
	ChangedByAdmin  ChangedByRole = "admin"
	ChangedBySystem ChangedByRole = "system"
)

func (r ChangedByRole) String() string { return string(r) }

var (
	ErrOrderNotFound           = errors.New("order not found")
	ErrInvalidStatus           = errors.New("order: invalid status transition")
	ErrAlreadyCompleted        = errors.New("order: already completed")
	ErrOrderStatusNotComplete  = errors.New("order: status is not eligible to be completed")
	ErrInvalidCustomerID       = errors.New("order: invalid customer id")
	ErrSameCustomer            = errors.New("order: new customer equals current customer")
	ErrOrderAlreadyTransferred = errors.New("order: already transferred to this customer")
)
