# REVIEW

## Issue 1: domain imports database/sql and log
- File: domain/order.go
- Line: 4-7, 35, 41, 43
- Severity: critical
- Problem: domain layer knows about sql.DB and log. Complete() takes *sql.DB and runs UPDATE itself. also log.Printf from domain.
- Impact: can't unit test without real DB, can't reuse domain outside SQL, breaks dependency rule. domain depending on infra = upside down.
- Fix: domain method mutates receiver and returns error. usecase calls orderRepo.UpdateOrder(ctx, order) to persist whole aggregate. logging at the edge, not in domain.

## Issue 2: errors package not imported
- File: domain/order.go
- Line: 37
- Severity: critical
- Problem: calls errors.New but `errors` is not in imports. doesn't compile.
- Impact: build fails. also string errors = no errors.Is, callers have to do string match.
- Fix: import errors, expose sentinels (ErrInvalidStatus, ErrAlreadyCompleted).

## Issue 3: total amount as float64
- File: domain/order.go
- Line: 31
- Severity: critical
- Problem: Total float64. 0.1 + 0.2 != 0.3, binary rounding.
- Impact: totals drift, reconciliation breaks, legal risk.
- Fix: int64 in minor units (kopecks/cents). format at UI edge only.

## Issue 4: status as plain string
- File: domain/order.go
- Line: 30
- Severity: warning
- Problem: `Status string`. no enum, typos compile fine.
- Impact: "confirmed" vs "CONFIRMED" vs "CONFIRMED " fail check silently.
- Fix: type Status string + constants.

## Issue 5: state mutated before persistence
- File: domain/order.go
- Line: 40-43
- Severity: warning
- Problem: o.Status = "COMPLETED" BEFORE db write. if write fails, in-memory order lies.
- Impact: caller holds *Order that says COMPLETED but DB says CONFIRMED.
- Fix: domain method validates FIRST, mutates AFTER validation passes. caller then calls UpdateOrder. if UpdateOrder fails, caller should drop the in-memory *Order.

## Issue 6: usecase uses concrete repo type
- File: complete_order/interactor.go:8,13, bulk_complete/interactor.go:11, transfer_order/interactor.go:7
- Severity: critical
- Problem: holds *repo.OrderRepo instead of interface.
- Impact: can't swap for in-memory fake in tests. changing DB tech = edit every usecase.
- Fix: contracts.OrderRepository interface. usecases depend on it.

## Issue 7: usecase reaches into repo.DB() and passes to domain
- File: complete_order/interactor.go
- Line: 16
- Severity: critical
- Problem: uc.repo.DB() returns *sql.DB, passed to order.Complete. end-run around two layers at once.
- Impact: test for usecase now needs real *sql.DB. 2 layers leaking for 1 call.
- Fix: kill repo.DB() entirely. order.Complete(actorID, role) takes no DB, just mutates + returns error. orderRepo.UpdateOrder(ctx, order) persists.

## Issue 8: data race on lastErr in bulk_complete
- File: bulk_complete/interactor.go
- Line: 17, 26, 29
- Severity: critical
- Problem: many goroutines write `lastErr error` with zero sync. error is interface = 2 words (type + data). concurrent writers produce TORN interface value.
- Impact: NOT just lost errors. real consequences:
  - segfault when caller does lastErr.Error(). type word from one error, data word from another, method call dereferences garbage.
  - GC sees inconsistent interface header, panics inside runtime.
  - go test -race goes red.
  - in prod: sporadic panics, no correlation to input. weeks of debugging.
- Fix: []error under sync.Mutex, return errors.Join(errs...). also bounded worker pool, ctx.Err() check at loop top.

## Issue 9: unbounded goroutines in bulk_complete
- File: bulk_complete/interactor.go
- Line: 14-17
- Severity: warning
- Problem: one goroutine per id. 10k orders = 10k concurrent DB calls.
- Impact: pool exhausted ("too many connections"), DB dies for all callers, RAM balloons.
- Fix: bounded pool via chan struct{} semaphore.

## Issue 10: bulk_complete ignores ctx cancellation
- File: bulk_complete/interactor.go
- Line: 14-17
- Severity: warning
- Problem: if ctx cancelled mid-batch, loop keeps dispatching.
- Impact: wasted goroutines, slower shutdown.
- Fix: if ctx.Err() != nil { break } at loop top.

## Issue 11: transfer_order not atomic (BIGGEST TX BUG)
- File: transfer_order/interactor.go
- Line: 23-28
- Severity: critical
- Problem: Update commits, THEN CreateAuditLog runs as separate tx. if audit insert fails (duplicate key, deadlock, network blip, crash between calls) - ownership change already committed, no audit row.
- Impact:
  - compliance hole. order changed hands, audit is silent. regulators can't reconstruct.
  - retrying usecase doesn't fix it. Retrieve returns already-transferred order, Update is no-op, audit row gets from=newCustomer which is a lie.
- Fix: RunInTx pattern. usecase calls txManager.RunInTx(ctx, func(txCtx) error { ...UpdateOrder(txCtx, order); auditRepo.SaveAuditLog(txCtx, log)... }). tx lives in ctx, every repo call inside joins it. one commit, one rollback boundary.

## Issue 12: transfer_order mutates domain from usecase
- File: transfer_order/interactor.go
- Line: 20
- Severity: warning
- Problem: order.CustomerID = newCustomerID. usecase reaches into struct directly.
- Impact: invariants (non-empty id, not same as current) live nowhere. every caller has to remember.
- Fix: domain.Order.Transfer(newID, actorID, role) method validates and mutates. invariants live in one place.

## Issue 13: bulk_complete returns only last error
- File: bulk_complete/interactor.go
- Line: 30
- Severity: warning
- Problem: even without race, only last-written error survives.
- Impact: 500 of 1000 failed, caller sees 1.
- Fix: errors.Join with per-order wrap: fmt.Errorf("order %s: %w", id, err).