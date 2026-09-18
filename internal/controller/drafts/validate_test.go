package drafts_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
)

func TestValidateDraftUsesRealReadersAndLeavesPersistedStateUnchanged(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-validate-real-chain"
	fixture := seedPreviewFixture(t, nodeID)
	saved := fixture.saved
	draftReader := &recordingPreviewDraftReader{repository: fixture.drafts}
	clientReader := &recordingPreviewClientReader{repository: fixture.clients}
	runner := &recordingPreviewRunner{runner: fixture.transactor}

	report, err := controllerdrafts.NewValidationService(runner, draftReader, clientReader).ValidateDraft(ctx, nodeID)
	if err != nil {
		t.Fatalf("ValidateDraft() error = %v", err)
	}
	wantWarning := ir.Validation{
		Severity:   ir.SeverityWarning,
		Code:       "validation.unreachable_outbound",
		Message:    "outbound is not referenced by any inbound and is not an implicit default",
		ObjectID:   "preview-hy2-relay",
		ObjectType: "outbound",
		Path:       "outbounds[id=preview-hy2-relay]",
	}
	if !report.Valid || !reflect.DeepEqual(report.Findings, []ir.Validation{wantWarning}) {
		t.Fatalf("ValidateDraft() report = %#v, want valid report with %#v", report, wantWarning)
	}
	if runner.calls != 1 || !runner.committed {
		t.Fatalf("transaction calls/commit = (%d, %t), want one committed transaction", runner.calls, runner.committed)
	}
	if len(draftReader.txs) != 1 || len(clientReader.listTxs) != 1 || len(clientReader.getTxs) != 3 {
		t.Fatalf("transaction-bound calls = draft:%d list:%d get:%d, want 1/1/3", len(draftReader.txs), len(clientReader.listTxs), len(clientReader.getTxs))
	}
	for _, seen := range append(append(append([]*sql.Tx{}, draftReader.txs...), clientReader.listTxs...), clientReader.getTxs...) {
		if seen != runner.callbackTx {
			t.Fatalf("provider transaction pointer = %p, want callback transaction %p", seen, runner.callbackTx)
		}
	}

	readBack, err := fixture.drafts.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("post-validation Draft read error = %v", err)
	}
	if !reflect.DeepEqual(readBack, saved) {
		t.Fatalf("post-validation Draft = %#v, want unchanged %#v", readBack, saved)
	}
}

func TestValidateDraftReturnsFirstStructuredFindingAndOriginalError(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*controllerdrafts.Document)
		want       ir.Validation
		wantDomain derrors.Code
	}{
		{
			name: "missing profile reference",
			mutate: func(document *controllerdrafts.Document) {
				document.Inbounds[0].ProfileRefs = []ir.ProfileRef{{ProfileID: "missing-profile"}}
			},
			want: ir.Validation{
				Severity:   ir.SeverityError,
				Code:       "xray.ir.validation_ref_missing",
				Message:    "referenced profile is missing",
				ObjectID:   "preview-vless",
				ObjectType: "inbound",
				Path:       "inbounds[0].profile_refs[0].profile_id",
			},
			wantDomain: "xray.ir.validation_ref_missing",
		},
		{
			name: "unset port",
			mutate: func(document *controllerdrafts.Document) {
				document.Inbounds[0].Port = 0
			},
			want: ir.Validation{
				Severity:   ir.SeverityError,
				Code:       "validation.unset_port",
				Message:    "neutral ir: graph validation failed",
				ObjectID:   "preview-vless",
				ObjectType: "inbound",
				Path:       "inbounds[id=preview-vless].port",
			},
			wantDomain: "xray.ir.validation_graph",
		},
		{
			name: "inbound combination",
			mutate: func(document *controllerdrafts.Document) {
				document.Inbounds[0].Security = security.SecurityConfig{Kind: security.Kind("unsupported")}
			},
			want: ir.Validation{
				Severity:   ir.SeverityError,
				Code:       "inbound.security_unsupported",
				Message:    "inbound combination is invalid",
				ObjectID:   "preview-vless",
				ObjectType: "inbound",
				Path:       "security.kind",
			},
			wantDomain: "xray.inbound.vless_invalid",
		},
		{
			name: "outbound required port",
			mutate: func(document *controllerdrafts.Document) {
				document.Outbounds[1].Hysteria2.Port = 0
			},
			want: ir.Validation{
				Severity:   ir.SeverityError,
				Code:       "outbound.hysteria2_port_invalid",
				Message:    "hysteria2 client port is invalid",
				ObjectID:   "preview-hy2-relay",
				ObjectType: "outbound",
				Path:       "hysteria2.port",
			},
			wantDomain: "xray.outbound.hysteria2_invalid",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			nodeID := "node-validate-finding-" + test.name
			fixture := seedPreviewFixture(t, nodeID)
			document := fixture.saved.Document
			test.mutate(&document)
			saved, err := fixture.drafts.Save(ctx, controllerdrafts.Draft{
				NodeID:   nodeID,
				Version:  fixture.saved.Version + 1,
				Document: document,
			})
			if err != nil {
				t.Fatalf("Draft Save() error = %v", err)
			}

			report, err := controllerdrafts.NewValidationService(fixture.transactor, fixture.drafts, fixture.clients).ValidateDraft(ctx, nodeID)
			if err == nil {
				t.Fatal("ValidateDraft() error = nil, want original BuildNodeIR error")
			}
			if report.Valid || !reflect.DeepEqual(report.Findings, []ir.Validation{test.want}) {
				t.Fatalf("ValidateDraft() report = %#v, want one finding %#v", report, test.want)
			}
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) || domainErr == nil || domainErr.Code != test.wantDomain {
				t.Fatalf("ValidateDraft() error = %v, want DomainError code %q", err, test.wantDomain)
			}
			readBack, err := fixture.drafts.GetOrCreate(ctx, nodeID)
			if err != nil {
				t.Fatalf("post-validation Draft read error = %v", err)
			}
			if !reflect.DeepEqual(readBack, saved) {
				t.Fatalf("post-failure Draft = %#v, want unchanged %#v", readBack, saved)
			}
		})
	}
}

func TestValidateDraftMissingDraftDoesNotCreate(t *testing.T) {
	ctx := context.Background()
	db := openPreviewDB(t)
	transactor := storecore.NewTransactor(db)
	nodeID := "node-validate-missing-draft"
	draftRepository := storedrafts.NewRepository(db, transactor)
	clientRepository := storeclients.NewRepository(db, transactor)

	report, err := controllerdrafts.NewValidationService(transactor, draftRepository, clientRepository).ValidateDraft(ctx, nodeID)
	if !reflect.DeepEqual(report, ir.ValidationReport{}) {
		t.Fatalf("missing Draft report = %#v, want zero report", report)
	}
	if err == nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing Draft error = %v, want sql.ErrNoRows cause", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&count); err != nil {
		t.Fatalf("missing Draft count: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing Draft row count = %d, want pure-read zero", count)
	}
}

func TestValidateDraftTransactionFailureReturnsZeroReportAndCause(t *testing.T) {
	ctx := context.Background()
	fixture := seedPreviewFixture(t, "node-validate-transaction-failure")
	cause := errors.New("validation transaction rollback sentinel")
	runner := &rollbackPreviewRunner{
		runner: fixture.transactor,
		cause:  cause,
		nodeID: fixture.saved.NodeID,
	}

	report, err := controllerdrafts.NewValidationService(
		runner,
		&recordingPreviewDraftReader{repository: fixture.drafts},
		&recordingPreviewClientReader{repository: fixture.clients},
	).ValidateDraft(ctx, fixture.saved.NodeID)
	if !reflect.DeepEqual(report, ir.ValidationReport{}) {
		t.Fatalf("transaction failure report = %#v, want zero report", report)
	}
	if err == nil || !errors.Is(err, cause) {
		t.Fatalf("transaction failure error = %v, want cause %v", err, cause)
	}
}
