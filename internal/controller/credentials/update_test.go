package credentials

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/nodes"
)

func TestCredentialUpdaterAppliesIndependentAndCombinedPatches(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "caller")
	createdAt := time.Date(2026, time.August, 9, 12, 0, 0, 0, time.UTC)
	current := SSHCredential{
		ID:              "update-current-id",
		Name:            "current-name",
		Kind:            CredentialKindPassword,
		Username:        "current-user",
		EncryptedSecret: []byte("current-ciphertext"),
		CreatedAt:       createdAt,
		UpdatedAt:       createdAt.Add(time.Minute),
	}
	committed := SSHCredential{
		ID:              current.ID,
		Name:            "committed-name",
		Kind:            CredentialKindPrivateKey,
		Username:        "committed-user",
		EncryptedSecret: []byte("committed-ciphertext"),
		CreatedAt:       createdAt,
		UpdatedAt:       createdAt.Add(2 * time.Minute),
	}
	plaintext := []byte("replacement-plaintext")

	tests := []struct {
		name          string
		patch         CredentialUpdatePatch
		wantName      string
		wantKind      CredentialKind
		wantUsername  string
		wantCipher    []byte
		wantEncode    bool
		wantCallOrder []string
	}{
		{
			name:          "empty patch preserves all fields",
			patch:         CredentialUpdatePatch{},
			wantName:      current.Name,
			wantKind:      current.Kind,
			wantUsername:  current.Username,
			wantCipher:    current.EncryptedSecret,
			wantCallOrder: []string{"get", "update"},
		},
		{
			name:          "single name patch",
			patch:         CredentialUpdatePatch{Name: updateString("replacement-name")},
			wantName:      "replacement-name",
			wantKind:      current.Kind,
			wantUsername:  current.Username,
			wantCipher:    current.EncryptedSecret,
			wantCallOrder: []string{"get", "update"},
		},
		{
			name: "type and username patch",
			patch: CredentialUpdatePatch{
				Type:     updateKind(CredentialKindPrivateKey),
				Username: updateString("replacement-user"),
			},
			wantName:      current.Name,
			wantKind:      CredentialKindPrivateKey,
			wantUsername:  "replacement-user",
			wantCipher:    current.EncryptedSecret,
			wantCallOrder: []string{"get", "update"},
		},
		{
			name: "all fields with secret",
			patch: CredentialUpdatePatch{
				Name:     updateString("replacement-name"),
				Type:     updateKind(CredentialKindPrivateKey),
				Username: updateString("replacement-user"),
				Secret:   updateBytes(plaintext),
			},
			wantName:      "replacement-name",
			wantKind:      CredentialKindPrivateKey,
			wantUsername:  "replacement-user",
			wantCipher:    []byte("encoded-ciphertext"),
			wantEncode:    true,
			wantCallOrder: []string{"get", "encode", "update"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			events := []string{}
			repository := &recordingCredentialUpdaterRepository{
				entity:  current,
				updated: committed,
				events:  &events,
			}
			encoder := &recordingUpdateEncoder{
				events: &events,
				output: []byte("encoded-ciphertext"),
			}
			updater := newCredentialUpdater(repository, encoder)

			got, err := updater.UpdateCredential(ctx, current.ID, tc.patch)
			if err != nil {
				t.Fatalf("UpdateCredential() error = %v", err)
			}
			if got != MaskCredential(committed) {
				t.Fatalf("UpdateCredential() = %#v, want exact committed projection %#v", got, MaskCredential(committed))
			}
			if !reflect.DeepEqual(events, tc.wantCallOrder) {
				t.Fatalf("call order = %#v, want %#v", events, tc.wantCallOrder)
			}
			if repository.getCalls != 1 || repository.updateCalls != 1 {
				t.Fatalf("repository get/update calls = %d/%d, want 1/1", repository.getCalls, repository.updateCalls)
			}
			if repository.getContext != ctx || repository.getID != current.ID {
				t.Fatalf("Get context/ID = %p/%q, want exact %p/%q", repository.getContext, repository.getID, ctx, current.ID)
			}
			if repository.updateContext != ctx {
				t.Fatalf("Update context = %p, want exact %p", repository.updateContext, ctx)
			}
			if repository.updateInput.ID != current.ID || !repository.updateInput.CreatedAt.Equal(current.CreatedAt) {
				t.Fatalf("Update identity/timestamp = %#v, want Get identity/timestamp %#v", repository.updateInput, current)
			}
			if repository.updateInput.Name != tc.wantName || repository.updateInput.Kind != tc.wantKind || repository.updateInput.Username != tc.wantUsername {
				t.Fatalf("Update mutable fields = %#v, want name=%q kind=%q username=%q", repository.updateInput, tc.wantName, tc.wantKind, tc.wantUsername)
			}
			if !bytes.Equal(repository.updateInput.EncryptedSecret, tc.wantCipher) {
				t.Fatalf("Update ciphertext = %q, want %q", repository.updateInput.EncryptedSecret, tc.wantCipher)
			}
			if len(current.EncryptedSecret) > 0 && &repository.updateInput.EncryptedSecret[0] == &current.EncryptedSecret[0] {
				t.Fatal("Update ciphertext shares Get entity backing array")
			}
			wantEncodeCalls := 0
			if tc.wantEncode {
				wantEncodeCalls = 1
				if !bytes.Equal(encoder.input, plaintext) {
					t.Fatalf("Encode input = %q, want copied plaintext %q", encoder.input, plaintext)
				}
			}
			if encoder.calls != wantEncodeCalls {
				t.Fatalf("Encode calls = %d, want %d", encoder.calls, wantEncodeCalls)
			}
			if tc.wantEncode && bytes.Equal(repository.updateInput.EncryptedSecret, plaintext) {
				t.Fatal("Update received plaintext instead of ciphertext")
			}
		})
	}
}

func TestCredentialUpdaterCopiesPresentSecretBeforeEncode(t *testing.T) {
	plain := []byte("copy-before-codec")
	current := SSHCredential{
		ID:              "copy-secret-id",
		Name:            "name",
		Kind:            CredentialKindPassword,
		Username:        "user",
		EncryptedSecret: []byte("old-ciphertext"),
		CreatedAt:       time.Date(2026, time.August, 9, 12, 0, 0, 0, time.UTC),
	}
	events := []string{}
	repository := &recordingCredentialUpdaterRepository{
		entity: current,
		updated: SSHCredential{
			ID:              current.ID,
			Name:            current.Name,
			Kind:            current.Kind,
			Username:        current.Username,
			EncryptedSecret: []byte("new-ciphertext"),
			CreatedAt:       current.CreatedAt,
			UpdatedAt:       current.CreatedAt.Add(time.Minute),
		},
		events: &events,
	}
	encoder := &recordingUpdateEncoder{
		events:      &events,
		output:      []byte("new-ciphertext"),
		mutateInput: true,
	}
	updater := newCredentialUpdater(repository, encoder)

	got, err := updater.UpdateCredential(context.Background(), current.ID, CredentialUpdatePatch{Secret: updateBytes(plain)})
	if err != nil {
		t.Fatalf("UpdateCredential() error = %v", err)
	}
	if got != MaskCredential(repository.updated) {
		t.Fatalf("UpdateCredential() = %#v, want %#v", got, MaskCredential(repository.updated))
	}
	if !bytes.Equal(plain, []byte("copy-before-codec")) {
		t.Fatalf("caller plaintext changed by codec boundary: %q", plain)
	}
	if encoder.calls != 1 || repository.updateCalls != 1 {
		t.Fatalf("Encode/Update calls = %d/%d, want 1/1", encoder.calls, repository.updateCalls)
	}
}

func TestCredentialUpdaterValidatesBeforeDependencies(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		patch CredentialUpdatePatch
		phase string
	}{
		{name: "nil context", patch: CredentialUpdatePatch{}, phase: "context"},
		{name: "empty name", patch: CredentialUpdatePatch{Name: updateString("")}, phase: "name"},
		{name: "invalid type", patch: CredentialUpdatePatch{Type: updateKind(CredentialKind("unsupported"))}, phase: "type"},
		{name: "blank username", patch: CredentialUpdatePatch{Username: updateString(" user")}, phase: "username"},
		{name: "empty secret", patch: CredentialUpdatePatch{Secret: updateBytes(nil)}, phase: "secret"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			events := []string{}
			repository := &recordingCredentialUpdaterRepository{events: &events}
			encoder := &recordingUpdateEncoder{events: &events, output: []byte("ciphertext")}
			updater := newCredentialUpdater(repository, encoder)
			callContext := ctx
			if tc.phase == "context" {
				callContext = nil
			}

			got, err := updater.UpdateCredential(callContext, "validation-id", tc.patch)
			if !reflect.DeepEqual(got, CredentialView{}) || err == nil {
				t.Fatalf("invalid input result = %#v, %v; want zero view and error", got, err)
			}
			assertCredentialUpdateDomainError(t, err, derrors.CodeInvalid, tc.phase)
			if len(events) != 0 || repository.getCalls != 0 || repository.updateCalls != 0 || encoder.calls != 0 {
				t.Fatalf("invalid input touched dependencies: events=%#v get=%d update=%d encode=%d", events, repository.getCalls, repository.updateCalls, encoder.calls)
			}
		})
	}
}

func TestCredentialUpdaterPreservesCausesAndStopsBeforeUpdate(t *testing.T) {
	const credentialID = "failure-sensitive-id"
	const plaintext = "failure-plaintext"
	current := SSHCredential{
		ID:              credentialID,
		Name:            "failure-name",
		Kind:            CredentialKindPassword,
		Username:        "failure-user",
		EncryptedSecret: []byte("failure-ciphertext"),
		CreatedAt:       time.Date(2026, time.August, 9, 12, 0, 0, 0, time.UTC),
		UpdatedAt:       time.Date(2026, time.August, 9, 12, 1, 0, 0, time.UTC),
	}

	tests := []struct {
		name          string
		getErr        error
		encodeErr     error
		updateErr     error
		patch         CredentialUpdatePatch
		wantCallOrder []string
		wantGet       int
		wantEncode    int
		wantUpdate    int
	}{
		{
			name:          "not found from Get",
			getErr:        fmt.Errorf("lookup id=%s: %w", credentialID, derrors.ErrNotFound),
			patch:         CredentialUpdatePatch{},
			wantCallOrder: []string{"get"},
			wantGet:       1,
		},
		{
			name:          "Get dependency failure",
			getErr:        errors.New("getter dependency sentinel"),
			patch:         CredentialUpdatePatch{},
			wantCallOrder: []string{"get"},
			wantGet:       1,
		},
		{
			name:          "Encode failure",
			encodeErr:     fmt.Errorf("codec rejected secret=%s", plaintext),
			patch:         CredentialUpdatePatch{Secret: updateBytes([]byte(plaintext))},
			wantCallOrder: []string{"get", "encode"},
			wantGet:       1,
			wantEncode:    1,
		},
		{
			name:          "Update failure",
			updateErr:     fmt.Errorf("write id=%s username=%s ciphertext=%s created=%s secret=%s", credentialID, current.Username, current.EncryptedSecret, current.CreatedAt.Format(time.RFC3339Nano), plaintext),
			patch:         CredentialUpdatePatch{Secret: updateBytes([]byte(plaintext))},
			wantCallOrder: []string{"get", "encode", "update"},
			wantGet:       1,
			wantEncode:    1,
			wantUpdate:    1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			events := []string{}
			repository := &recordingCredentialUpdaterRepository{
				entity:    current,
				getErr:    tc.getErr,
				updateErr: tc.updateErr,
				events:    &events,
			}
			encoder := &recordingUpdateEncoder{
				events: &events,
				output: []byte("encoded-ciphertext"),
				err:    tc.encodeErr,
			}
			updater := newCredentialUpdater(repository, encoder)

			got, err := updater.UpdateCredential(context.Background(), credentialID, tc.patch)
			if !reflect.DeepEqual(got, CredentialView{}) || err == nil {
				t.Fatalf("failure result = %#v, %v; want zero view and error", got, err)
			}
			if !reflect.DeepEqual(events, tc.wantCallOrder) {
				t.Fatalf("call order = %#v, want %#v", events, tc.wantCallOrder)
			}
			if repository.getCalls != tc.wantGet || encoder.calls != tc.wantEncode || repository.updateCalls != tc.wantUpdate {
				t.Fatalf("calls get/encode/update = %d/%d/%d, want %d/%d/%d", repository.getCalls, encoder.calls, repository.updateCalls, tc.wantGet, tc.wantEncode, tc.wantUpdate)
			}
			var wantCause error
			switch {
			case tc.getErr != nil:
				wantCause = tc.getErr
			case tc.encodeErr != nil:
				wantCause = tc.encodeErr
			default:
				wantCause = tc.updateErr
			}
			if !errors.Is(err, wantCause) {
				t.Fatalf("error = %v, want errors.Is original cause %v", err, wantCause)
			}
			for _, forbidden := range []string{
				credentialID,
				current.Username,
				string(current.EncryptedSecret),
				plaintext,
				current.CreatedAt.Format(time.RFC3339Nano),
			} {
				if strings.Contains(err.Error(), forbidden) {
					t.Fatalf("service diagnostic exposed %q: %v", forbidden, err)
				}
			}
		})
	}
}

func TestCredentialUpdaterReturnsSafeViewFromCommittedEntity(t *testing.T) {
	const (
		credentialID = "safe-view-id"
		username     = "safe-view-user"
		plaintext    = "safe-view-plaintext"
	)
	createdAt := time.Date(2026, time.August, 9, 12, 0, 0, 0, time.UTC)
	committed := SSHCredential{
		ID:              credentialID,
		Name:            "safe-view-name",
		Kind:            CredentialKindPrivateKey,
		Username:        username,
		EncryptedSecret: []byte("safe-view-ciphertext"),
		CreatedAt:       createdAt,
		UpdatedAt:       createdAt.Add(time.Minute),
	}
	repository := &recordingCredentialUpdaterRepository{
		entity:  committed,
		updated: committed,
	}
	updater := NewCredentialUpdater(repository, SecretCodec{})

	got, err := updater.UpdateCredential(context.Background(), credentialID, CredentialUpdatePatch{})
	if err != nil {
		t.Fatalf("UpdateCredential() error = %v", err)
	}
	serialized, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal(view) error = %v", err)
	}
	returned := fmt.Sprintf("%#v %s", got, serialized)
	for _, forbidden := range []string{
		username,
		plaintext,
		string(committed.EncryptedSecret),
		createdAt.Format(time.RFC3339Nano),
		"SSHCredential",
	} {
		if strings.Contains(returned, forbidden) {
			t.Fatalf("returned view exposed forbidden %q: %s", forbidden, returned)
		}
	}
}

type recordingCredentialUpdaterRepository struct {
	entity        SSHCredential
	updated       SSHCredential
	getErr        error
	updateErr     error
	events        *[]string
	getCalls      int
	updateCalls   int
	getContext    context.Context
	getID         string
	updateContext context.Context
	updateInput   SSHCredential
}

func (r *recordingCredentialUpdaterRepository) Get(ctx context.Context, id string) (SSHCredential, error) {
	r.getCalls++
	r.getContext = ctx
	r.getID = id
	if r.events != nil {
		*r.events = append(*r.events, "get")
	}
	if r.getErr != nil {
		return SSHCredential{}, r.getErr
	}
	return r.entity, nil
}

func (r *recordingCredentialUpdaterRepository) Update(ctx context.Context, input SSHCredential) (SSHCredential, error) {
	r.updateCalls++
	r.updateContext = ctx
	r.updateInput = input
	if r.events != nil {
		*r.events = append(*r.events, "update")
	}
	if r.updateErr != nil {
		return SSHCredential{}, r.updateErr
	}
	if r.updated.ID == "" {
		return input, nil
	}
	return r.updated, nil
}

type recordingUpdateEncoder struct {
	events      *[]string
	output      []byte
	err         error
	mutateInput bool
	calls       int
	input       []byte
}

func (e *recordingUpdateEncoder) Encode(input []byte) result.Result[[]byte] {
	e.calls++
	if e.events != nil {
		*e.events = append(*e.events, "encode")
	}
	if e.mutateInput && len(input) > 0 {
		input[0] = 'X'
	}
	e.input = append([]byte(nil), input...)
	if e.err != nil {
		return result.Err[[]byte](e.err)
	}
	return result.Ok(append([]byte(nil), e.output...))
}

func updateString(value string) *string {
	return &value
}

func updateKind(value CredentialKind) *CredentialKind {
	return &value
}

func updateBytes(value []byte) *[]byte {
	return &value
}

func assertCredentialUpdateDomainError(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != operationCredentialUpdate {
		t.Fatalf("error op = %q, want %q", domainErr.Op, operationCredentialUpdate)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: EventCredentialUpdate},
		{Key: "phase", Value: wantPhase},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
	}
}

func TestCredentialUpdaterCommittedChangesOnly(t *testing.T) {
	for _, tc := range []struct {
		name   string
		patch  CredentialUpdatePatch
		fail   string
		notify bool
	}{
		{name: "name only", patch: CredentialUpdatePatch{Name: updateString("renamed")}},
		{name: "same auth fields", patch: CredentialUpdatePatch{Type: updateKind(CredentialKindPassword), Username: updateString("user")}},
		{name: "username", patch: CredentialUpdatePatch{Username: updateString("new-user")}, notify: true},
		{name: "type", patch: CredentialUpdatePatch{Type: updateKind(CredentialKindPrivateKey)}, notify: true},
		{name: "explicit secret including same text", patch: CredentialUpdatePatch{Secret: updateBytes([]byte("secret"))}, notify: true},
		{name: "get failure", patch: CredentialUpdatePatch{Secret: updateBytes([]byte("secret"))}, fail: "get"},
		{name: "encode failure", patch: CredentialUpdatePatch{Secret: updateBytes([]byte("secret"))}, fail: "encode"},
		{name: "save failure", patch: CredentialUpdatePatch{Secret: updateBytes([]byte("secret"))}, fail: "update"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			order := []string{}
			repo := &recordingCredentialUpdaterRepository{entity: SSHCredential{ID: "exact-id", Name: "name", Kind: CredentialKindPassword, Username: "user", EncryptedSecret: []byte("cipher")}, events: &order}
			encoder := &recordingUpdateEncoder{output: []byte("encoded"), events: &order}
			cause := errors.New("callee failed")
			switch tc.fail {
			case "get":
				repo.getErr = cause
			case "update":
				repo.updateErr = cause
			case "encode":
				encoder.err = cause
			}
			lists := 0
			source := NewChangeEvents(changeListerFunc(func(got context.Context, _ nodes.NodeFilter) ([]nodes.Node, error) {
				lists++
				order = append(order, "list")
				if got != ctx || repo.updateCalls != 1 {
					t.Fatal("notification before save or different context")
				}
				return []nodes.Node{{ID: "node", CredentialID: "exact-id"}}, nil
			}))
			source.Bind(func(_ context.Context, ids []string) error {
				order = append(order, "close")
				if !reflect.DeepEqual(ids, []string{"node"}) {
					t.Fatal("identity")
				}
				return cause
			})
			updater := newCredentialUpdater(repo, encoder)
			updater.changes = source
			view, err := updater.UpdateCredential(ctx, "exact-id", tc.patch)
			if tc.fail != "" {
				if !errors.Is(err, cause) || view != (CredentialView{}) {
					t.Fatal("save failure changed")
				}
			} else if err != nil || view.ID != "exact-id" {
				t.Fatal("committed view lost after close failure")
			}
			if (lists == 1) != tc.notify {
				t.Fatal("unexpected notification")
			}
			if tc.notify && (len(order) < 3 || order[len(order)-3] != "update" || order[len(order)-2] != "list" || order[len(order)-1] != "close") {
				t.Fatal("commit/list/close ordering")
			}
		})
	}
}
