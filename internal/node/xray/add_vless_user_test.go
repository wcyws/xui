package xray

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray/handler/command"
	"github.com/wcyws/xui/internal/node/xray/handler/vless"
	"google.golang.org/protobuf/proto"
)

func TestUserProviderAddVLESSUserSendsOfficialWire(t *testing.T) {
	service := &removeVLESSUserTestServer{}
	provider := NewUserProvider(startRemoveVLESSUserTestServer(t, service))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	user := VLESSUser{
		UUID:      "11111111-1111-4111-8111-111111111111",
		CoreEmail: "stat-identity@example.test",
		Flow:      "xtls-rprx-vision",
	}

	if err := provider.AddVLESSUser(ctx, "vless-in", user); err != nil {
		t.Fatalf("AddVLESSUser() error = %v", err)
	}
	request := service.request
	if request == nil || request.GetTag() != "vless-in" {
		t.Fatalf("AlterInbound request = %v, want vless-in", request)
	}
	if got := request.GetOperation().GetType(); got != "xray.app.proxyman.command.AddUserOperation" {
		t.Fatalf("operation type = %q", got)
	}
	operation := new(command.AddUserOperation)
	if err := proto.Unmarshal(request.GetOperation().GetValue(), operation); err != nil {
		t.Fatalf("decode AddUserOperation: %v", err)
	}
	coreUser := operation.GetUser()
	if coreUser == nil || coreUser.GetLevel() != 0 || coreUser.GetEmail() != user.CoreEmail {
		t.Fatalf("Core user = %v, want level=0 and original CoreEmail", coreUser)
	}
	if got := coreUser.GetAccount().GetType(); got != "xray.proxy.vless.Account" {
		t.Fatalf("account type = %q", got)
	}
	account := new(vless.Account)
	if err := proto.Unmarshal(coreUser.GetAccount().GetValue(), account); err != nil {
		t.Fatalf("decode VLESS Account: %v", err)
	}
	if account.GetId() != user.UUID || account.GetFlow() != user.Flow {
		t.Fatalf("account id/flow = %q/%q, want %q/%q", account.GetId(), account.GetFlow(), user.UUID, user.Flow)
	}
}

func TestUserProviderAddVLESSUserRejectsEmptyCoreEmail(t *testing.T) {
	service := &removeVLESSUserTestServer{}
	provider := NewUserProvider(startRemoveVLESSUserTestServer(t, service))
	err := provider.AddVLESSUser(context.Background(), "vless-in", VLESSUser{UUID: "11111111-1111-4111-8111-111111111111"})
	if err == nil || !strings.Contains(err.Error(), "CoreEmail is empty") {
		t.Fatalf("AddVLESSUser() error = %v, want missing CoreEmail", err)
	}
	if service.request != nil {
		t.Fatalf("AlterInbound request = %v, want no RPC", service.request)
	}
}
