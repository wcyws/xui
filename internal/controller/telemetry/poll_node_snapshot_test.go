//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	controllertelemetry "github.com/wcyws/xui/internal/controller/telemetry"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

type pollSnapshotRunner struct {
	calls           int
	ctx             context.Context
	nodeID, command string
	stdin           []byte
	result          sshtransport.CommandResult
	err             error
}

func (r *pollSnapshotRunner) Run(ctx context.Context, nodeID, command string, stdin []byte) (sshtransport.CommandResult, error) {
	r.calls++
	r.ctx, r.nodeID, r.command, r.stdin = ctx, nodeID, command, stdin
	return r.result, r.err
}

type pollSnapshotIngester struct {
	calls int
	ctx   context.Context
	value trafficcontract.TrafficContributionSnapshot
	err   error
}

func (r *pollSnapshotIngester) IngestClientContributions(ctx context.Context, value trafficcontract.TrafficContributionSnapshot) (controllertraffic.ContributionIngestResult, error) {
	r.calls++
	r.ctx, r.value = ctx, value
	return controllertraffic.ContributionIngestResult{}, r.err
}

func TestPollNodeOneRunThenParseAndStore(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "same context")
	raw := []byte(`{"type":"response","request_id":"agent-issued","ok":true,"data":{"schema_version":"snapshot.xui/v1","system":{"value":{},"duration_ns":11,"error":null},"xray":{"value":{},"duration_ns":12,"error":"xray unavailable"},"running_config":{"value":null,"duration_ns":13,"error":null},"traffic":{"value":{"node_id":"node-a","source":"persisted_node_counters","clients":[],"inbounds":[],"outbounds":[]},"duration_ns":14,"error":null},"certificates":{"value":[],"duration_ns":15,"error":"certificate unavailable"}}}`)
	runner := &pollSnapshotRunner{result: sshtransport.CommandResult{Stdout: raw}}
	ingester := &pollSnapshotIngester{}
	poller := controllertelemetry.NewNodeSnapshotPoller(runner, controllertelemetry.NewNodeSnapshotStore(ingester))
	got, err := poller.PollNode(ctx, "node-a")
	if err != nil {
		t.Fatalf("PollNode: %v", err)
	}
	if runner.calls != 1 || runner.ctx != ctx || runner.nodeID != "node-a" || runner.command != "xnode snapshot --json" || runner.stdin != nil {
		t.Fatalf("Run call = %+v", runner)
	}
	if ingester.calls != 1 || ingester.ctx != ctx || ingester.value.NodeID != "node-a" {
		t.Fatalf("Store call = %+v", ingester)
	}
	if got.RequestID != "agent-issued" || got.SchemaVersion != controllertelemetry.SnapshotSchemaVersion || !bytes.Equal(got.Raw, raw) || got.System.DurationNS != 11 || got.Traffic.DurationNS != 14 || got.Certificates.DurationNS != 15 || got.Xray.Error == nil || *got.Xray.Error != "xray unavailable" || got.Certificates.Error == nil || *got.Certificates.Error != "certificate unavailable" || !reflect.DeepEqual(got.Traffic.Value, ingester.value) {
		t.Fatalf("observation changed: %+v", got)
	}
}

func TestPollNodeFailuresReturnZeroWithoutBooking(t *testing.T) {
	good := []byte(`{"type":"response","request_id":"agent-issued","ok":true,"data":{"schema_version":"snapshot.xui/v1","system":{"value":{},"duration_ns":1,"error":null},"xray":{"value":{},"duration_ns":2,"error":null},"running_config":{"value":null,"duration_ns":3,"error":null},"traffic":{"value":{"node_id":"node-a","source":"persisted_node_counters","clients":[],"inbounds":[],"outbounds":[]},"duration_ns":4,"error":null},"certificates":{"value":[],"duration_ns":5,"error":null}}}`)
	wrongNode := []byte(strings.Replace(string(good), `"node_id":"node-a"`, `"node_id":"node-b"`, 1))
	failedTraffic := []byte(strings.Replace(string(good), `"duration_ns":4,"error":null`, `"duration_ns":4,"error":"traffic unavailable"`, 1))
	runCause := errors.New("transport failed")
	storeCause := errors.New("ledger failed")
	for _, tc := range []struct {
		name             string
		result           sshtransport.CommandResult
		runErr, storeErr error
		wantCause        error
		wantText         string
		wantStoreCalls   int
	}{
		{name: "run error precedes stdout and exit", result: sshtransport.CommandResult{Stdout: good, ExitCode: 9}, runErr: runCause, wantCause: runCause},
		{name: "exit code precedes stdout", result: sshtransport.CommandResult{Stdout: good, ExitCode: 9}, wantText: "code 9"},
		{name: "parse error", result: sshtransport.CommandResult{Stdout: []byte("{")}, wantText: "parse node snapshot"},
		{name: "traffic source failed", result: sshtransport.CommandResult{Stdout: failedTraffic}, wantText: "traffic section failed"},
		{name: "wrong target", result: sshtransport.CommandResult{Stdout: wrongNode}, wantText: "does not match target"},
		{name: "store error", result: sshtransport.CommandResult{Stdout: good}, storeErr: storeCause, wantCause: storeCause, wantStoreCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := &pollSnapshotRunner{result: tc.result, err: tc.runErr}
			ingester := &pollSnapshotIngester{err: tc.storeErr}
			got, err := controllertelemetry.NewNodeSnapshotPoller(runner, controllertelemetry.NewNodeSnapshotStore(ingester)).PollNode(context.Background(), "node-a")
			if err == nil || !reflect.DeepEqual(got, controllertelemetry.NodeObservation{}) || runner.calls != 1 || ingester.calls != tc.wantStoreCalls {
				t.Fatalf("PollNode = %+v, %v; run calls %d, store calls %d", got, err, runner.calls, ingester.calls)
			}
			if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
				t.Fatalf("lost cause: %v", err)
			}
			if tc.wantText != "" && !strings.Contains(err.Error(), tc.wantText) {
				t.Fatalf("error = %v, want %q", err, tc.wantText)
			}
			if tc.name == "parse error" {
				var syntaxErr *json.SyntaxError
				if !errors.As(err, &syntaxErr) {
					t.Fatalf("lost JSON parse cause: %v", err)
				}
			}
		})
	}
}
