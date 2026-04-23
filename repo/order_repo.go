package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"assessment/contracts"
	"assessment/domain"
)

type OrderRepo struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepo { return &OrderRepo{db: db} }

func (r *OrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	ex := executor(ctx, r.db)

	var o domain.Order
	err := ex.QueryRowContext(ctx,
		`SELECT id, customer_id, status, total_minor, created_at, updated_at
		 FROM orders WHERE id = ?`,
		id,
	).Scan(&o.ID, &o.CustomerID, &o.Status, &o.Total, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", domain.ErrOrderNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("scan order: %w", err)
	}

	history, err := r.loadStatusHistory(ctx, ex, id)
	if err != nil {
		return nil, fmt.Errorf("load status history: %w", err)
	}
	o.StatusHistory = history

	return &o, nil
}

// UpdateOrder persists the whole Order aggregate. Writes the row and any
// new StatusHistory entries. Joins an outer tx if one is in ctx - otherwise
// opens its own short tx so the order + its new history rows land atomically.
func (r *OrderRepo) UpdateOrder(ctx context.Context, order *domain.Order) error {
	if order == nil || order.ID == "" {
		return errors.New("repo: order missing id")
	}

	persist := func(ctx context.Context) error {
		ex := executor(ctx, r.db)

		res, err := ex.ExecContext(ctx,
			`UPDATE orders SET customer_id = ?, status = ?, total_minor = ?, updated_at = ?
			 WHERE id = ?`,
			order.CustomerID, string(order.Status), int64(order.Total), order.UpdatedAt, order.ID,
		)
		if err != nil {
			return fmt.Errorf("update order %s: %w", order.ID, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("rows affected: %w", err)
		}
		if n == 0 {
			return fmt.Errorf("%w: %s", domain.ErrOrderNotFound, order.ID)
		}

		return r.appendStatusHistory(ctx, executor(ctx, r.db), order)
	}

	if _, inTx := ctx.Value(txKey{}).(*sql.Tx); inTx {
		return persist(ctx)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	txCtx := withTx(ctx, tx)
	if err := persist(txCtx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *OrderRepo) loadStatusHistory(ctx context.Context, ex dbtx, orderID string) (domain.OrderStatusHistory, error) {
	// placeholder - real impl would query order_status_history table
	return domain.OrderStatusHistory{}, nil
}

func (r *OrderRepo) appendStatusHistory(ctx context.Context, ex dbtx, order *domain.Order) error {
	for _, entry := range order.StatusHistory.Entries {
		_, err := ex.ExecContext(ctx,
			`INSERT INTO order_status_history (order_id, status, changed_by_id, changed_by_role, created_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT DO NOTHING`,
			order.ID, string(entry.Status), entry.ChangedByID, string(entry.ChangedByRole), entry.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("insert status history: %w", err)
		}
	}
	return nil
}

// compile-time check
var _ contracts.OrderRepository = (*OrderRepo)(nil)

// AuditRepo persists AuditLog entries.
type AuditRepo struct {
	db *sql.DB
}

func NewAuditRepo(db *sql.DB) *AuditRepo { return &AuditRepo{db: db} }

func (r *AuditRepo) SaveAuditLog(ctx context.Context, log *domain.AuditLog) error {
	if log == nil {
		return errors.New("repo: nil audit log")
	}
	ex := executor(ctx, r.db)
	_, err := ex.ExecContext(ctx,
		`INSERT INTO audit_logs (id, resource_id, action, actor_id, actor_role, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		log.ID, log.ResourceID, log.Action, log.ActorID, string(log.ActorRole), log.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

// compile-time check
var _ contracts.AuditRepository = (*AuditRepo)(nil)
