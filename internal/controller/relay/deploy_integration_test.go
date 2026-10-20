package relay_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/deployment"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/relay"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/traffic"
)

type rejectedLanding struct {
	mu      sync.Mutex
	nodes   []string
	entered chan struct{}
	release chan struct{}
}

func (r *rejectedLanding) Run(ctx context.Context, node, _ string, _ []byte) (sshtransport.CommandResult, error) {
	r.mu.Lock()
	r.nodes = append(r.nodes, node)
	r.mu.Unlock()
	select {
	case r.entered <- struct{}{}:
	default:
	}
	select {
	case <-r.release:
	case <-ctx.Done():
	}
	return sshtransport.CommandResult{}, errors.New("test landing transport rejected")
}
func (r *rejectedLanding) Upload(context.Context, string, string, string) (sshtransport.TransferResult, error) {
	return sshtransport.TransferResult{}, errors.New("unexpected upload")
}
func (r *rejectedLanding) RunStream(context.Context, string, string, sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	return sshtransport.CommandResult{}, errors.New("unexpected Apply")
}

// Only transport is substituted: real saved Relay/compiler/revisions, SQLite,
// one Dispatcher and original TaskRunner must preserve the accepted sources
// and classify the dependent source without executing it. This is not an SSH
// or real applied-result proof.
func TestRelayLandingFailureBlocksSourceAndKeepsFrozenRevisions(t *testing.T) {
	f := newRelayFixture(t)
	ctx := context.Background()
	link, err := f.service.CreateRelayLink(ctx, relayInput())
	if err != nil {
		t.Fatal(err)
	}
	policies := storetraffic.NewRepository(f.db)
	for _, node := range []string{"source", "landing"} {
		if _, err := policies.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: node, QuotaBytes: 1000000, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := policies.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "ordinary-client", QuotaBytes: 1000000, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(f.db, f.tx)
	creator := tasks.NewTaskCreator(repo)
	registry := tasks.NewHandlerRegistry()
	runner := tasks.NewTaskRunner(repo, registry)
	dispatcher := tasks.NewDispatcher(runner)
	transport := &rejectedLanding{entered: make(chan struct{}, 1), release: make(chan struct{})}
	push := deployment.NewService(f.preview, drafts.NewRevisionService(f.docs), policies,
		traffic.NewClientEligibilityService(policies, storetraffic.NewContributionRepository(f.db)),
		f.docs, transport, creator, repo, dispatcher)
	deployer := relay.NewDeployer(f.service, f.clients, push, creator, runner, dispatcher)
	if err := registry.RegisterHandler(deployment.PushTaskKind, push.HandleTask); err != nil {
		t.Fatal(err)
	}
	if err := registry.RegisterHandler(deployment.RelayPushTaskKind, deployer.HandleTask); err != nil {
		t.Fatal(err)
	}
	dispatcher.Start(ctx)
	defer dispatcher.Shutdown()
	accepted, err := deployer.DeployRelayLink(ctx, link.Link.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(accepted) != 2 || *accepted[0].NodeID != "landing" || *accepted[1].NodeID != "source" {
		t.Fatal("wrong accepted task relation", accepted)
	}
	select {
	case <-transport.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("landing did not enter original executor")
	}
	// Change saved input after admission while the sole dispatcher is occupied.
	// Neither of the two immutable task revisions may follow that new save.
	port := 32405
	if _, err := f.service.UpdateRelayLink(ctx, link.Link.ID, relay.UpdateInput{LandingPort: &port}); err != nil {
		t.Fatal(err)
	}
	close(transport.release)
	for i, task := range accepted {
		deadline := time.Now().Add(5 * time.Second)
		for {
			task, err = repo.Get(ctx, task.ID)
			if err != nil {
				t.Fatal(err)
			}
			if task.Status == contracttask.StatusFailed {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("dependent Task did not settle", task)
			}
			time.Sleep(time.Millisecond)
		}
		var result deployment.PushResult
		if err := json.Unmarshal(task.Payload, &result); err != nil {
			t.Fatal(err)
		}
		if i == 0 && result.Outcome != "failed" || i == 1 && (result.Outcome != "not_executed" || result.ErrorCode != "relay.landing_not_applied") {
			t.Fatal("failure facts were lost", result)
		}
		revision, err := f.docs.GetRevision(ctx, result.RevisionID)
		if err != nil {
			t.Fatal(err)
		}
		if revision.Frozen.Draft.Version != 8 || result.Relay == nil || result.Relay.Version != 1 {
			t.Fatal("accepted input followed later saved Draft/link")
		}
		if f.document(t, *task.NodeID).LastAppliedRevision != "" {
			t.Fatal("failed deployment marked applied")
		}
	}
	transport.mu.Lock()
	defer transport.mu.Unlock()
	if len(transport.nodes) != 1 || transport.nodes[0] != "landing" {
		t.Fatal("source executed despite failed landing", transport.nodes)
	}
}
