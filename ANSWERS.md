# ANSWERS

## Q1 - bulk_complete: specific bug from race on lastErr

not just lost errors. `error` is an interface that have type pointer and data pointer, writing an interface variable is not atomic 

2 goroutines can tear the value - type word from error A, data word from error B

in production, these things happen:

1. segfault on lastErr.Error(). type word says *NetworkError (method derefs conn at offset 16), data word points at *ValidationError that has no conn field, method call dereferences garbage that leads to nil pointer dereference
2. GC panic and garbage collector walks interface header, trusts type word, scans data word as if it were that type, identifies wrong layout that lead to scenario when GC follows random bytes as "pointer", runtime panic occurs
3. lastErr != nil flips randomly, if one goroutine writes nil type word between another's 2-word write, you get fake nils or fake non nils

go test -race catches that, should add to CI

---

## Q2 - transfer_order: Update ok, CreateAuditLog fails

### DB state
 orders.customer_id = NEW customer (committed), audit_logs has no row for this transfer. Info about who the old customer was, who did the transfer, or when are gone

### why
Update and CreateAuditLog are 2 separate round-trips with their own auto-commit, after Update returns, DB is already committed. CreateAuditLog is a fresh tx, can't be reverted

### fix 

the usecase does not compose atomicity itself, it delegates to a TxManager:

```go
return uc.txManager.RunInTx(ctx, func(txCtx context.Context) error {
    order, err := uc.orderRepo.GetByID(txCtx, orderID)
    if err != nil { return err }
    if err := order.Transfer(newCustomerID, actorID, role); err != nil { return err }
    if err := uc.orderRepo.UpdateOrder(txCtx, order); err != nil { return err }
    return uc.auditRepo.SaveAuditLog(txCtx, auditLog)
})
```

how it works:
1. RunInTx opens one *sql.Tx, puts it in ctx under a private key.
2. every repo method inside the fn does `executor(ctx, r.db)` - if a tx is in ctx, use it, else use the raw db, so UpdateOrder and SaveAuditLog both run on the same transaction
3. if return value is nil then changes are commited, if error somewhere then everything rolled back



---

## Q3 - why is `Complete(ctx context.Context, db *sql.DB) error` wrong? correct signature?

### why wrong

domain is the lowest layer that must not import any infra stuff, 3 consequences of this action:

1. importing database/sql into domain package - everyone who uses domain transitively drags in the SQL driver: JSON handler, gRPC handler, message consumer, in-memory tests and etc.
2. running SQL inside the business method is bad, db.ExecContext lives in the body, that rule - "only CONFIRMED can complete" is tangled with "UPDATE statement on orders table", changing DB code is equal to changing domain which is not correct, should be separated (abstraction principle)
3. testing becomes way harder and unreliable, because they need real db or heavy sql mock instead of being pure fuction tests


### correct signature

```go
func (o *Order) Complete(by *string, byRole ChangedByRole) error
```

- no ctx, no db. pure domain.
- `by` = who did it (nil for system), can be uuid or any other user id. `byRole` = user / admin / system, used to append a StatusHistory entry.
- returns sentinel error (ErrInvalidStatus, ErrAlreadyCompleted) - callers branch with errors.Is
- usecase does the IO: orderRepo.UpdateOrder(ctx, order) persists Order + StatusHistory together

---

## Q4 - `source, _ := uc.repo.Retrieve(ctx, req.FromAccountID)` - what else does this hide?

ignoring err swallows every failure mode Retrieve can signal:

1. authorization / ownership mismatch, if Retrieve checks row level access, the error is the only signal. silencing it means request proceeds assuming it owns data that actually belongs to someone else
2. ctx cancellation / deadline, ctx.Err() travels out via this error, suppress it and the usecase does a full transfer with a source never actually read. next DB call in the usecase hits a different problem far from the cause.
3. transient infra failures. pool exhaustion, "bad connection", net reset, DB restart. code proceeds with zero-value source (Balance=0, OwnerID="") or scan errors of db level next step corrupts data or panics on nil deep down.
4. debuggability gone. bug surfaces far from cause. "money disappeared" instead of "failed to read account X because Y". post-mortems take days, also obesrvbility is killed by this, harder to see full picture of the system because precious data is lost
5. retry / idempotency breaks. caller can safely retry a failed transfer if they see the error. silenced = caller sees success, no transfer happened, user retries manually = double transfer.
6. rate limits / circuit breakers. Retrieve may return ErrRateLimited / ErrCircuitOpen from downstream. ignoring = usecase keeps pressing a degraded dep, tightens the saturation that tripped the breaker.

correct form:
```go
source, err := uc.repo.Retrieve(ctx, req.FromAccountID)
if err != nil {
    return fmt.Errorf("retrieve source %s: %w", req.FromAccountID, err)
}
```
