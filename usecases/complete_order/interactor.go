package complete_order

import (
	"fmt"

	"context"

	"assessment/contracts"
	"assessment/domain"
)

type Interactor struct {
	orderRepo contracts.OrderRepository
}

func New(orderRepo contracts.OrderRepository) *Interactor {
	return &Interactor{orderRepo: orderRepo}
}

func (uc *Interactor) Execute(ctx context.Context, orderID string, actorID *string) error {
	order, err := uc.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("get order %s: %w", orderID, err)
	}

	role := domain.ChangedBySystem
	if actorID != nil {
		role = domain.ChangedByUser
	}
	if err := order.Complete(actorID, role); err != nil {
		return fmt.Errorf("complete order %s: %w", orderID, err)
	}

	if err := uc.orderRepo.UpdateOrder(ctx, order); err != nil {
		return fmt.Errorf("update order %s: %w", orderID, err)
	}
	return nil
}
