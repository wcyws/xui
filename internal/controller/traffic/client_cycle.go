package traffic

import (
	"context"
	"database/sql"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/clients"
	"time"
)

type ClientCycleTransactor interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}
type ClientCycleIdentityReader interface {
	PolicyClientReader
	GetTx(context.Context, *sql.Tx, string) (clients.GlobalClient, error)
}
type ClientCycle struct {
	ClientID       string                       `json:"client_id"`
	PlanID         string                       `json:"plan_id"`
	ResetAt        time.Time                    `json:"reset_at"`
	CommittedAt    time.Time                    `json:"committed_at"`
	UsagePresent   bool                         `json:"usage_present"`
	Sync           *ClientEligibilitySyncResult `json:"sync"`
	SyncRecordedAt *time.Time                   `json:"sync_recorded_at"`
	SyncError      *PolicySyncError             `json:"sync_error"`
}
type ClientCycleFailure struct {
	ClientID       string    `json:"client_id"`
	PlanID         string    `json:"plan_id"`
	ResetAt        time.Time `json:"reset_at"`
	AttemptedAt    time.Time `json:"attempted_at"`
	ResetCommitted *bool     `json:"reset_committed"`
	Phase          string    `json:"phase"`
	Code           string    `json:"code"`
}
type ClientCycleView struct {
	ClientID        string                   `json:"client_id"`
	ResetPolicy     *policy.FixedResetPolicy `json:"reset_policy"`
	PlanID          *string                  `json:"plan_id"`
	RecentPlanID    *string                  `json:"recent_plan_id"`
	NextResetAt     *time.Time               `json:"next_reset_at"`
	LastResetAt     *time.Time               `json:"last_reset_at"`
	LastCommittedAt *time.Time               `json:"last_committed_at"`
	LastCycle       *ClientCycle             `json:"last_cycle"`
	LastFailure     *ClientCycleFailure      `json:"last_failure"`
	ReadAt          time.Time                `json:"read_at"`
}
type ClientCycleProgress struct {
	PlanID          string
	NextResetAt     time.Time
	LastResetAt     *time.Time
	LastCommittedAt *time.Time
}
type ClientCycleRepository interface {
	ListClientCycleCandidates(context.Context) ([]string, error)
	LockClientPolicyTx(context.Context, *sql.Tx, string) error
	GetClientPolicyTx(context.Context, *sql.Tx, string) (GlobalClientPolicy, error)
	GetClientCycleProgressTx(context.Context, *sql.Tx, string) (ClientCycleProgress, error)
	CommitClientCycleTx(context.Context, *sql.Tx, *ClientCycle, time.Time) error
	RecordClientCycleReceipt(context.Context, ClientCycle) error
	RecordClientCycleFailure(context.Context, ClientCycleFailure) error
	GetClientCycle(context.Context, string) (ClientCycleView, error)
}
