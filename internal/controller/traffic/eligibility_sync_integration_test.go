package traffic_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	contract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	"github.com/wcyws/xui/internal/controller/store/core"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	traffic "github.com/wcyws/xui/internal/controller/traffic"
)

// This test covers the transaction/coordinator boundary. SSH is the external
// transport boundary; actual Agent execution is proved by the production test.
func TestEligibilityIngestDuplicateRepairsAllCurrentBindings(t *testing.T) {
	ctx := context.Background()
	db := openClientEligibilityDB(t)
	seedClientNodeTestClient(t, db, "client-main")
	bindings := storeclients.NewRepository(db, core.NewTransactor(db))
	for _, id := range []string{"node-a", "node-b"} {
		seedClientNodeTestNode(t, db, id)
		if _, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: id, ClientID: "client-main", Enabled: false, InboundIDs: []string{}}); err != nil {
			t.Fatal(err)
		}
	}
	policy := storetraffic.NewRepository(db)
	if _, err := policy.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "client-main", Enabled: true, QuotaBytes: 10}); err != nil {
		t.Fatal(err)
	}
	ledger := storetraffic.NewContributionRepository(db)
	runner := &eligibilityRemote{fail: true}
	sync := traffic.NewEligibilitySynchronizer(traffic.NewClientEligibilityService(policy, ledger), traffic.NewClientNodeReader(bindings, ledger), runner)
	coordinator := traffic.NewContributionCoordinator(ledger, sync)
	snapshot := contract.TrafficContributionSnapshot{NodeID: "node-a", Source: "persisted_node_counters", Clients: []contract.DirectionalTrafficObservation{{ScopeID: "client-main", UplinkTotal: 10, UpdatedAt: time.Now().UTC()}}}
	first, err := coordinator.IngestClientContributions(ctx, snapshot)
	if !errors.Is(err, errEligibilityRemote) || !first.Ingested || len(first.Contribution.Updates) != 1 || len(first.ClientResults) != 1 || len(first.ClientResults[0].Nodes) != 2 {
		t.Fatalf("committed failure/remaining targets: %#v %v", first, err)
	}
	if first.ClientResults[0].Nodes[0].Received == nil || !first.ClientResults[0].Nodes[0].Received.Saved || first.ClientResults[0].Nodes[0].Received.Execution != "partial" || first.ClientResults[0].Nodes[1].Received.Execution != "complete" {
		t.Fatalf("failed stdout data was lost: %#v", first.ClientResults)
	}
	before, err := ledger.GetClientLedger(ctx, "client-main")
	if err != nil {
		t.Fatal(err)
	}
	runner.fail = false
	next, err := coordinator.IngestClientContributions(ctx, snapshot)
	if err != nil || !next.Ingested || len(next.Contribution.Updates) != 0 || len(next.ClientResults[0].Nodes) != 2 {
		t.Fatalf("duplicate repair: %#v %v", next, err)
	}
	after, err := ledger.GetClientLedger(ctx, "client-main")
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("duplicate changed ledger", err)
	}
	snapshot.Clients[0].UplinkTotal = 9
	old, err := coordinator.IngestClientContributions(ctx, snapshot)
	if err != nil || len(old.Contribution.Updates) != 0 || len(old.ClientResults[0].Nodes) != 2 {
		t.Fatalf("late repair: %#v %v", old, err)
	}
}

var errEligibilityRemote = errors.New("remote execution failed")

type eligibilityRemote struct{ fail bool }

func (r *eligibilityRemote) Run(ctx context.Context, nodeID, cmd string, stdin []byte) (sshtransport.CommandResult, error) {
	if cmd != "xnode traffic eligibility apply --json" {
		return sshtransport.CommandResult{}, errors.New("wrong command")
	}
	request, err := trafficpolicy.DecodeEligibilityRequest(stdin)
	if err != nil {
		return sshtransport.CommandResult{}, err
	}
	data := trafficpolicy.EligibilityResponse{NodeID: nodeID, ClientID: request.ClientID, PolicyID: request.PolicyID, Saved: true, Applicability: "applicable", Execution: "complete", Enforcement: &trafficpolicy.EligibilityEnforcement{NodeID: nodeID, RevisionID: "revision", CoreType: "xray", CoreBootID: "boot", Complete: true, Actions: []trafficpolicy.EligibilityAction{}, Recorded: []trafficpolicy.EligibilityRecord{}}}
	ok := true
	exit := 0
	var cause error
	var safe *command.CommandError
	if r.fail && nodeID == "node-a" {
		ok = false
		exit = 1
		cause = errEligibilityRemote
		data.Execution = "partial"
		data.FailurePhase = "enforcement"
		data.Enforcement.Complete = false
		safe = &command.CommandError{Code: "node.eligibility_apply_failed", Message: "Eligibility apply failed"}
	}
	raw, _ := json.Marshal(data)
	wire, _ := json.Marshal(command.CommandResponse{Type: command.ResponseType, RequestID: "remote-cli-request", OK: ok, Data: raw, Error: safe})
	return sshtransport.CommandResult{Stdout: append(wire, '\n'), ExitCode: exit}, cause
}
