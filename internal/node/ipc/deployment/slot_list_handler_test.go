package deployment_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"path/filepath"
	"testing"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/ipc/common"
	"github.com/wcyws/xui/internal/node/ipc/deployment"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

func TestNewSlotListHandlerReturnsExactPairAndCallsProviderOnce(t *testing.T) {
	want := stateslots.SlotPair{
		A: stateslots.CoreSlot{
			Slot:       stateslots.SlotA,
			Core:       stateslots.CoreXray,
			Version:    "1.8.0",
			BinaryPath: "/var/lib/xui/slots/A/xray",
			ConfigPath: "/var/lib/xui/slots/A/config.json",
			RevisionID: "rev-a",
			State:      stateslots.SlotStateActive,
		},
		B: stateslots.CoreSlot{
			Slot:       stateslots.SlotB,
			Core:       stateslots.CoreXray,
			Version:    "1.7.0",
			BinaryPath: "/var/lib/xui/slots/B/xray",
			ConfigPath: "/var/lib/xui/slots/B/config.json",
			RevisionID: "rev-b",
			State:      stateslots.SlotStateStandby,
		},
	}
	want.Active = &want.A
	var calls int

	handler := deployment.NewSlotListHandler(slotListProviderFunc(func() (stateslots.SlotPair, error) {
		calls++
		return want, nil
	}))

	got, err := handler(context.Background(), []byte(`{"schema_version":"command.xui/v1","request_id":"req-1","command":"slot.list","payload":{}}`))
	if err != nil {
		t.Fatalf("handler error = %v, want nil", err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal(want) error = %v", err)
	}
	if !bytes.Equal(got, wantJSON) {
		t.Fatalf("handler response = %s, want exact SlotPair JSON %s", got, wantJSON)
	}
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
}

func TestNewSlotListHandlerRejectsMalformedRequestWithoutCallingProvider(t *testing.T) {
	const payload = `{"schema_version":"command.xui/v1"`
	var calls int
	handler := deployment.NewSlotListHandler(slotListProviderFunc(func() (stateslots.SlotPair, error) {
		calls++
		return stateslots.SlotPair{}, nil
	}))

	response, err := handler(context.Background(), []byte(payload))
	if response != nil {
		t.Fatalf("malformed request response = %q, want nil", response)
	}
	if err == nil {
		t.Fatal("malformed request error = nil, want structured error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("malformed request error type = %T, want *errors.DomainError", err)
	}
	if domainErr.Code != deployment.CodeSlotListRequestInvalid {
		t.Fatalf("malformed request code = %q, want %q", domainErr.Code, deployment.CodeSlotListRequestInvalid)
	}
	if domainErr.Op != "ipc.HandleSlotList" {
		t.Fatalf("malformed request op = %q, want ipc.HandleSlotList", domainErr.Op)
	}
	if contextValue(domainErr.Context, "event") != deployment.EventCommandSlotList {
		t.Fatalf("malformed request event = %q, want %q", contextValue(domainErr.Context, "event"), deployment.EventCommandSlotList)
	}
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("malformed request cause = %T, want *json.SyntaxError", domainErr.Err)
	}
	if calls != 0 {
		t.Fatalf("provider calls = %d, want 0", calls)
	}
}

func TestNewSlotListHandlerPreservesProviderErrorIdentity(t *testing.T) {
	wantPair := stateslots.SlotPair{
		A: stateslots.CoreSlot{Slot: stateslots.SlotA, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
		B: stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
	}
	wantErr := errors.New("slot provider failed")
	handler := deployment.NewSlotListHandler(slotListProviderFunc(func() (stateslots.SlotPair, error) {
		return wantPair, wantErr
	}))

	response, err := handler(context.Background(), []byte(`{"schema_version":"command.xui/v1","request_id":"req-error","command":"slot.list","payload":{}}`))
	if err != wantErr {
		t.Fatalf("handler error = %v, want identical provider error %v", err, wantErr)
	}
	wantJSON, err := json.Marshal(wantPair)
	if err != nil {
		t.Fatalf("json.Marshal(wantPair) error = %v", err)
	}
	if !bytes.Equal(response, wantJSON) {
		t.Fatalf("handler response = %s, want exact SlotPair JSON %s", response, wantJSON)
	}
}

func TestCommandRegistryHandleCommandDispatchesSlotListAndPreservesProviderError(t *testing.T) {
	wantPair := stateslots.SlotPair{
		A: stateslots.CoreSlot{Slot: stateslots.SlotA, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
		B: stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
	}
	wantErr := derrors.NotFound(
		"node slot pair is missing",
		"slots.SlotRepo.GetPair",
		"event", "NODE_SLOT_REPO_PAIR",
		"missing", "A,B",
	)
	var calls int
	provider := slotListProviderFunc(func() (stateslots.SlotPair, error) {
		calls++
		return wantPair, wantErr
	})
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(deployment.CommandSlotList, deployment.NewSlotListHandler(provider)); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-wire","command":"slot.list","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.OK || got.Error == nil {
		t.Fatalf("wire response = %+v, want provider failure", got)
	}
	if got.RequestID != "req-wire" {
		t.Fatalf("wire request_id = %q, want req-wire", got.RequestID)
	}
	if got.Error.Code != wantErr.Code || got.Error.Message != wantErr.Message {
		t.Fatalf("wire error = %+v, want provider code/message", got.Error)
	}
	if contextValue(got.Error.Context, "event") != "NODE_SLOT_REPO_PAIR" || contextValue(got.Error.Context, "missing") != "A,B" {
		t.Fatalf("wire error context = %+v, want provider context", got.Error.Context)
	}
	if bytes.Contains(response, []byte(`"data"`)) {
		t.Fatalf("provider failure response contains data: %s", response)
	}
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
}

func TestCommandRegistryHandleCommandDispatchesRealSlotService(t *testing.T) {
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}

	service := nodeslots.NewSlotService(stateslots.NewSlotRepo(db))
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(deployment.CommandSlotList, deployment.NewSlotListHandler(service)); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-wire-ok","command":"slot.list","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if !got.OK || got.Error != nil {
		t.Fatalf("wire response = %+v, want success", got)
	}
	var gotPair stateslots.SlotPair
	if err := json.Unmarshal(got.Data, &gotPair); err != nil {
		t.Fatalf("json.Unmarshal(data) error = %v; data = %q", err, got.Data)
	}
	want := stateslots.SlotPair{
		A: stateslots.CoreSlot{Slot: stateslots.SlotA, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
		B: stateslots.CoreSlot{Slot: stateslots.SlotB, Core: stateslots.CoreXray, State: stateslots.SlotStateEmpty},
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal(want) error = %v", err)
	}
	gotJSON, err := json.Marshal(gotPair)
	if err != nil {
		t.Fatalf("json.Marshal(gotPair) error = %v", err)
	}
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Fatalf("wire data = %s, want exact SlotPair JSON %s", gotJSON, wantJSON)
	}
}

type slotListProviderFunc func() (stateslots.SlotPair, error)

func (f slotListProviderFunc) GetSlots() (stateslots.SlotPair, error) {
	return f()
}

func executeCommand(t *testing.T, registry *common.CommandRegistry, request []byte) []byte {
	t.Helper()
	server, client := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- registry.HandleCommand(server)
	}()

	if _, err := client.Write(append(request, '\n')); err != nil {
		t.Fatalf("client.Write() error = %v", err)
	}
	response, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("io.ReadAll() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("client.Close() error = %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("HandleCommand() error = %v", err)
	}
	return response
}

func decodeResponse(t *testing.T, raw []byte, response *command.CommandResponse) {
	t.Helper()
	if err := json.Unmarshal(bytes.TrimSuffix(raw, []byte{'\n'}), response); err != nil {
		t.Fatalf("json.Unmarshal(response) error = %v; raw = %q", err, raw)
	}
}

func contextValue(context []derrors.KeyValue, key string) string {
	for _, pair := range context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}
