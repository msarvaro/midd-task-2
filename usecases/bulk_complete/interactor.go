package bulk_complete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"assessment/contracts"
	"assessment/domain"
)

const defaultWorkers = 5

type Interactor struct {
	repo    contracts.OrderRepository
	workers int
}

func New(repo contracts.OrderRepository, workers int) *Interactor {
	if workers <= 0 {
		workers = defaultWorkers
	}
	return &Interactor{repo: repo, workers: workers}
}

func (uc *Interactor) Execute(ctx context.Context, orderIDs []string, actorID *string) error {
	if len(orderIDs) == 0 {
		return nil
	}

	sem := make(chan struct{}, uc.workers)
	var wg sync.WaitGroup

	var mu sync.Mutex
	errs := make([]error, 0)

	for _, id := range orderIDs {
		if ctx.Err() != nil {
			break
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(orderID string) {
			defer func() {
				wg.Done()
				<-sem
			}()

			if err := uc.completeOne(ctx, orderID, actorID); err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("order %s: %w", orderID, err))
				mu.Unlock()
			}
		}(id)
	}

	wg.Wait()
	return errors.Join(errs...)
}

func (uc *Interactor) completeOne(ctx context.Context, id string, actorID *string) error {
	order, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}

	role := domain.ChangedBySystem
	if actorID != nil {
		role = domain.ChangedByUser
	}
	if err := order.Complete(actorID, role); err != nil {
		return fmt.Errorf("complete: %w", err)
	}

	if err := uc.repo.UpdateOrder(ctx, order); err != nil {
		return fmt.Errorf("update: %w", err)
	}
	return nil
}
