package transfer_order

import (
	"context"
	"fmt"

	"assessment/contracts"
	"assessment/domain"
)

type Interactor struct {
	orderRepo contracts.OrderRepository
	auditRepo contracts.AuditRepository
	txManager contracts.TxManager
}

func New(
	orderRepo contracts.OrderRepository,
	auditRepo contracts.AuditRepository,
	txManager contracts.TxManager,
) *Interactor {
	return &Interactor{orderRepo: orderRepo, auditRepo: auditRepo, txManager: txManager}
}

func (uc *Interactor) Execute(ctx context.Context, orderID, newCustomerID string, actorID *string) error {
	return uc.txManager.RunInTx(ctx, func(txCtx context.Context) error {
		order, err := uc.orderRepo.GetByID(txCtx, orderID)
		if err != nil {
			return fmt.Errorf("get order %s: %w", orderID, err)
		}

		role := domain.ChangedBySystem
		if actorID != nil {
			role = domain.ChangedByUser
		}

		oldCustomerID := order.CustomerID
		if err := order.Transfer(newCustomerID, actorID, role); err != nil {
			return fmt.Errorf("transfer order %s: %w", orderID, err)
		}

		if err := uc.orderRepo.UpdateOrder(txCtx, order); err != nil {
			return fmt.Errorf("update order %s: %w", orderID, err)
		}

		auditLog := domain.NewAuditLog(orderID, "TRANSFERRED", actorID, role, map[string]any{
			"from_customer_id": oldCustomerID,
			"to_customer_id":   newCustomerID,
		})
		if err := uc.auditRepo.SaveAuditLog(txCtx, auditLog); err != nil {
			return fmt.Errorf("save audit log for order %s: %w", orderID, err)
		}

		return nil
	})
}
