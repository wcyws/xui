package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	core "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/templates"
	"github.com/wcyws/xui/internal/controller/traffic"
	"modernc.org/sqlite"
)

func TestNodeCloneProductionRootCompleteDocumentPolicyAndSQLRollback(t *testing.T) {
	_, db, c, ids := inboundCopyFixture(t)
	ctx := context.Background()
	router := httpapi.BuildRouter(c.Services)
	original := ordinaryNodeReuseDocument()
	original.Outbounds[0].VLESS.ServiceUUID = "inactive-secret"
	original.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(`{"max":18446744073709551615,"null":null,"zero":0}`)}
	source := patchDraftThroughRouter(t, router, ids[0], original)
	var credential string
	if err := db.QueryRow(`SELECT credential_id FROM nodes WHERE id=?`, ids[0]).Scan(&credential); err != nil {
		t.Fatal(err)
	}
	pr := storetraffic.NewRepository(db)
	_, err := pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: ids[0], QuotaBytes: 0, Mode: trafficpolicy.NodeUsageModeOutboundOnly})
	if err != nil {
		t.Fatal(err)
	}
	input := templates.CloneNodeInput{Alias: "fresh clone", Host: "127.0.0.62", Port: 23062, Credential: credential, APIAddress: "127.0.0.1:17102"}
	result, err := c.Services.NodeCloner.CloneNode(ctx, ids[0], input)
	if err != nil {
		t.Fatal(err)
	}
	want := source.Document
	want.Core.APIAddress = input.APIAddress
	if result.Node.ID == ids[0] || result.Node.Alias != input.Alias || result.Node.CredentialID != credential || result.Node.SSHPort != input.Port || result.Draft.Version != 2 || result.Draft.LastAppliedRevision != "" || !reflect.DeepEqual(result.Draft.Document, want) || result.Source.DraftVersion != source.Version || result.Source.SavedAt != source.UpdatedAt || result.NodePolicy == nil || result.NodePolicy.QuotaBytes != 0 || result.NodePolicy.Mode != trafficpolicy.NodeUsageModeOutboundOnly {
		t.Fatal("record/document/envelope/source/A mismatch")
	}
	var bindings int
	db.QueryRow(`SELECT count(*) FROM node_client_bindings WHERE node_id=?`, result.Node.ID).Scan(&bindings)
	if bindings != 0 {
		t.Fatal("membership copied")
	}
	// New source with no saved row must remain missing, including through HTTP.
	_, err = c.Services.NodeCloner.CloneNode(ctx, ids[1], input)
	if !errors.Is(err, sql.ErrNoRows) || !errors.Is(err, derrors.ErrNotFound) {
		t.Fatal(err)
	}
	var missing int
	db.QueryRow(`SELECT count(*) FROM node_drafts WHERE node_id=?`, ids[1]).Scan(&missing)
	if missing != 0 {
		t.Fatal("source initialized")
	}
	var nodesBefore, draftsBefore, policiesBefore int
	db.QueryRow(`SELECT count(*) FROM nodes`).Scan(&nodesBefore)
	db.QueryRow(`SELECT count(*) FROM node_drafts`).Scan(&draftsBefore)
	db.QueryRow(`SELECT count(*) FROM node_quota_policies`).Scan(&policiesBefore)
	_, err = db.Exec(`CREATE TRIGGER clone_fail AFTER UPDATE ON node_drafts WHEN (SELECT alias FROM nodes WHERE id=NEW.node_id)='fresh clone' BEGIN SELECT RAISE(ABORT,'clone_sql_after_real_node_insert'); END`)
	if err != nil {
		t.Fatal(err)
	}
	failed, err := c.Services.NodeCloner.CloneNode(ctx, ids[0], input)
	var typed *derrors.DomainError
	var driver *sqlite.Error
	if err == nil || !strings.Contains(err.Error(), "clone_sql_after_real_node_insert") || !errors.As(err, &typed) || !errors.As(err, &driver) || !reflect.DeepEqual(failed, templates.CloneNodeResult{}) {
		t.Fatal("cause/zero result", err)
	}
	t.Logf("real new Node insertion followed by Draft SQL failure, cause retained: %v", err)
	body, _ := json.Marshal(map[string]any{"alias": input.Alias, "host": input.Host, "port": input.Port, "credential": credential, "api_address": input.APIAddress})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/nodes/"+ids[0]+"/clone", strings.NewReader(string(body))))
	if rec.Code != 500 || strings.Contains(rec.Body.String(), `"data"`) || strings.Contains(rec.Body.String(), "clone_sql_after") || !strings.Contains(rec.Body.String(), "request_id") {
		t.Fatal(rec.Code, rec.Body)
	}
	for _, pair := range []struct {
		table string
		want  int
	}{{"nodes", nodesBefore}, {"node_drafts", draftsBefore}, {"node_quota_policies", policiesBefore}} {
		var got int
		db.QueryRow(`SELECT count(*) FROM ` + pair.table).Scan(&got)
		if got != pair.want {
			t.Fatal("partial", pair.table)
		}
	}
	if _, err = db.Exec(`DROP TRIGGER clone_fail`); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Services.NodeCloner.CloneNode(ctx, ids[0], input); err != nil {
		t.Fatal(err)
	}
}

func TestNodeCloneRejectsSingBoxNativeSource(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	source := draftCompileDocument()
	source.Core.CoreType = "sing-box"
	patchDraftThroughRouter(t, httpapi.BuildRouter(controller.Services), ids[0], source)
	before := cloneNodeDraftPolicyRows(t, db)
	_, err := controller.Services.NodeCloner.CloneNode(context.Background(), ids[0], templates.CloneNodeInput{APIAddress: "127.0.0.1:10085"})
	if !errors.Is(err, derrors.ErrInvalid) || !strings.Contains(err.Error(), "sing-box") {
		t.Fatalf("unexpected clone error: %v", err)
	}
	if !reflect.DeepEqual(before, cloneNodeDraftPolicyRows(t, db)) {
		t.Fatal("unsupported clone changed node, draft or policy rows")
	}
}

type cloneProofNodes struct {
	*storenodes.Repository
	tx            *sql.Tx
	gets, creates int
}

func (r *cloneProofNodes) GetTx(ctx context.Context, tx *sql.Tx, id string) (nodes.Node, error) {
	if tx != r.tx {
		panic("Node read outside caller tx")
	}
	r.gets++
	return r.Repository.GetTx(ctx, tx, id)
}
func (r *cloneProofNodes) CreateTx(ctx context.Context, tx *sql.Tx, n nodes.Node) (nodes.Node, error) {
	if tx != r.tx {
		panic("Node create outside caller tx")
	}
	r.creates++
	return r.Repository.CreateTx(ctx, tx, n)
}

type cloneProofDrafts struct {
	*storedrafts.Repository
	tx                       *sql.Tx
	gets, initializes, saves int
}

func (r *cloneProofDrafts) GetTx(ctx context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
	if tx != r.tx {
		panic("Draft read outside caller tx")
	}
	r.gets++
	return r.Repository.GetTx(ctx, tx, id)
}
func (r *cloneProofDrafts) GetOrCreateTx(ctx context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
	if tx != r.tx {
		panic("Draft init outside caller tx")
	}
	r.initializes++
	return r.Repository.GetOrCreateTx(ctx, tx, id)
}
func (r *cloneProofDrafts) SaveTx(ctx context.Context, tx *sql.Tx, d drafts.Draft) (drafts.Draft, error) {
	if tx != r.tx || d.Version != 2 {
		panic("Draft save outside caller tx/version2")
	}
	r.saves++
	return r.Repository.SaveTx(ctx, tx, d)
}

type cloneProofPolicies struct {
	*storetraffic.Repository
	tx         *sql.Tx
	gets, puts int
}

func (r *cloneProofPolicies) GetNodeQuotaTx(ctx context.Context, tx *sql.Tx, id string) (traffic.NodeQuotaPolicy, error) {
	if tx != r.tx {
		panic("A read outside caller tx")
	}
	r.gets++
	return r.Repository.GetNodeQuotaTx(ctx, tx, id)
}
func (r *cloneProofPolicies) PutNodeQuotaTx(ctx context.Context, tx *sql.Tx, p traffic.NodeQuotaPolicy) (traffic.NodeQuotaPolicy, error) {
	if tx != r.tx {
		panic("A save outside caller tx")
	}
	r.puts++
	return r.Repository.PutNodeQuotaTx(ctx, tx, p)
}
func TestNodeCloneOneCallerTransactionAndPostWriteFailure(t *testing.T) {
	_, db, c, ids := inboundCopyFixture(t)
	ctx := context.Background()
	patchDraftThroughRouter(t, httpapi.BuildRouter(c.Services), ids[0], draftCompileDocument())
	txr := core.NewTransactor(db)
	nr := &cloneProofNodes{Repository: storenodes.NewRepository(db, txr)}
	dr := &cloneProofDrafts{Repository: storedrafts.NewRepository(db, txr)}
	pr := &cloneProofPolicies{Repository: storetraffic.NewRepository(db)}
	_, err := pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: ids[0], QuotaBytes: 123, Mode: trafficpolicy.NodeUsageModeMaxInOut})
	if err != nil {
		t.Fatal(err)
	}
	before := cloneNodeDraftPolicyRows(t, db)
	var credential string
	if err := db.QueryRow(`SELECT credential_id FROM nodes WHERE id=?`, ids[0]).Scan(&credential); err != nil {
		t.Fatal(err)
	}
	cause := errors.New("caller failed after Node/Draft/A writes")
	calls := 0
	runner := inboundTemplateRunner(func(ctx context.Context, work func(*sql.Tx) error) error {
		calls++
		return txr.WithTx(ctx, func(tx *sql.Tx) error {
			nr.tx, dr.tx, pr.tx = tx, tx, tx
			if e := work(tx); e != nil {
				return e
			}
			return cause
		})
	})
	service := templates.NewNodeCloner(runner, nodes.NewNodeRecordCloner(nr), dr, pr)
	result, err := service.CloneNode(ctx, ids[0], templates.CloneNodeInput{Alias: "caller tx", Host: "127.0.0.63", Port: 22, Credential: credential, APIAddress: "127.0.0.1:17102"})
	if !errors.Is(err, cause) || !reflect.DeepEqual(result, templates.CloneNodeResult{}) || calls != 1 || nr.gets != 1 || nr.creates != 1 || dr.gets != 1 || dr.initializes != 1 || dr.saves != 1 || pr.gets != 1 || pr.puts != 1 {
		t.Fatal("same transaction/one save/cause", err, calls, nr, dr, pr)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM nodes WHERE alias='caller tx'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("Node partial")
	}
	if after := cloneNodeDraftPolicyRows(t, db); !reflect.DeepEqual(before, after) {
		t.Fatal("caller failure left partial Node/Draft/A rows", before, after)
	}
}

// Compare every column and every old row, including each table's row count.
func cloneNodeDraftPolicyRows(t *testing.T, db *sql.DB) map[string][][]any {
	t.Helper()
	all := make(map[string][][]any)
	for _, table := range []string{"nodes", "node_drafts", "node_quota_policies"} {
		rows, err := db.Query("SELECT * FROM " + table + " ORDER BY 1")
		if err != nil {
			t.Fatal(err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			values := make([]any, len(columns))
			pointers := make([]any, len(columns))
			for n := range values {
				pointers[n] = &values[n]
			}
			if err := rows.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			for n, value := range values {
				if blob, ok := value.([]byte); ok {
					values[n] = append([]byte(nil), blob...)
				}
			}
			all[table] = append(all[table], values)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return all
}
