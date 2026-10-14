package traffic

import (
	"context"
	"database/sql"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"log/slog"
	"time"
)

// ClientCycleService checks each current Client in a short same-DB transaction,
// then synchronizes all committed cycles outside those transactions.
type ClientCycleService struct {
	tx         ClientCycleTransactor
	clients    ClientCycleIdentityReader
	repository ClientCycleRepository
	sync       PolicyClientSynchronizer
	now        func() time.Time
}

func NewClientCycleService(tx ClientCycleTransactor, c ClientCycleIdentityReader, r ClientCycleRepository, s PolicyClientSynchronizer) *ClientCycleService {
	return &ClientCycleService{tx, c, r, s, time.Now}
}
func (s *ClientCycleService) GetClientCycle(ctx context.Context, id string) (ClientCycleView, error) {
	return s.repository.GetClientCycle(ctx, id)
}
func (s *ClientCycleService) CheckClientCycles(ctx context.Context) error {
	ids, err := s.repository.ListClientCycleCandidates(ctx)
	if err != nil {
		return err
	}
	committed := []ClientCycle{}
	var failures []error
	for _, id := range ids {
		if ctx.Err() != nil {
			failures = append(failures, ctx.Err())
			break
		}
		cycle, err := s.resetDue(ctx, id)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if cycle != nil {
			committed = append(committed, *cycle)
		}
	}
	for _, c := range committed {
		result, syncErr := s.sync.SyncClientEligibility(ctx, c.ClientID)
		c.Sync = &result
		recorded := time.Now().UTC()
		c.SyncRecordedAt = &recorded
		if syncErr != nil {
			c.SyncError = &PolicySyncError{"traffic.client_cycle_sync_failed", "client cycle synchronization failed"}
			failures = append(failures, syncErr)
		}
		finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		receiptErr := s.repository.RecordClientCycleReceipt(finish, c)
		phase, code := "sync", "traffic.client_cycle_sync_failed"
		if receiptErr != nil {
			phase, code = "receipt", "traffic.client_cycle_receipt_failed"
			failures = append(failures, receiptErr)
		}
		if receiptErr != nil || syncErr != nil {
			yes := true
			f := ClientCycleFailure{c.ClientID, c.PlanID, c.ResetAt, recorded, &yes, phase, code}
			if err := s.repository.RecordClientCycleFailure(finish, f); err != nil {
				failures = append(failures, err)
			}
		}
		cancel()
	}
	return errors.Join(failures...)
}
func (s *ClientCycleService) resetDue(ctx context.Context, id string) (*ClientCycle, error) {
	var c *ClientCycle
	var attempt *ClientCycleFailure
	bodyFailed := false
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		fail := func(err error) error { bodyFailed = true; return err }
		if err := s.repository.LockClientPolicyTx(ctx, tx, id); err != nil {
			return fail(err)
		}
		if _, err := s.clients.GetTx(ctx, tx, id); err != nil {
			if errors.Is(err, derrors.ErrNotFound) {
				return nil
			}
			return fail(err)
		}
		p, err := s.repository.GetClientPolicyTx(ctx, tx, id)
		if err != nil {
			return fail(err)
		}
		if p.ResetPolicy == nil {
			return nil
		}
		progress, err := s.repository.GetClientCycleProgressTx(ctx, tx, id)
		if err != nil {
			return fail(err)
		}
		if progress.PlanID != p.ResetPolicy.ID() {
			return fail(errors.New("client cycle plan/progress mismatch"))
		}
		now := s.now().UTC()
		due, ok := p.ResetPolicy.LatestDue(now)
		if !ok || progress.LastResetAt != nil && !due.After(*progress.LastResetAt) {
			return nil
		}
		attempt = &ClientCycleFailure{ClientID: id, PlanID: p.ResetPolicy.ID(), ResetAt: due, AttemptedAt: now, Phase: "reset", Code: "traffic.client_cycle_reset_failed"}
		next, err := p.ResetPolicy.Next(due)
		if err != nil {
			return fail(err)
		}
		c = &ClientCycle{ClientID: id, PlanID: p.ResetPolicy.ID(), ResetAt: due, CommittedAt: now}
		if err := s.repository.CommitClientCycleTx(ctx, tx, c, next); err != nil {
			return fail(err)
		}
		return nil
	})
	if err != nil {
		if attempt != nil {
			if bodyFailed {
				no := false
				attempt.ResetCommitted = &no
			}
			finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			storedErr := s.repository.RecordClientCycleFailure(finish, *attempt)
			cancel()
			err = errors.Join(err, storedErr)
		}
		return nil, derrors.New("traffic.client_cycle_reset_failed", "client cycle reset failed").WithWrap(err)
	}
	return c, nil
}

// Run starts with an asynchronous immediate check in the caller's goroutine.
// The returned call is the completion barrier before shared SSH/DB shutdown.
func (s *ClientCycleService) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		if err := s.CheckClientCycles(ctx); err != nil {
			slog.Error("CONTROLLER_CLIENT_CYCLE_CHECK", "cause", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
