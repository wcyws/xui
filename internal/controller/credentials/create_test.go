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
)

func TestCredentialCreatorCreatesPasswordAndPrivateKeyViews(t *testing.T) {
	codec := requireCreateCodec(t)
	createdAt := time.Date(2026, time.August, 9, 14, 0, 0, 0, time.UTC)

	for _, kind := range []CredentialKind{CredentialKindPassword, CredentialKindPrivateKey} {
		t.Run(string(kind), func(t *testing.T) {
			created := SSHCredential{
				ID:              "stored-credential-id",
				Name:            "stored-view-name",
				Kind:            kind,
				Username:        "stored-username",
				EncryptedSecret: []byte("stored-ciphertext"),
				CreatedAt:       createdAt,
				UpdatedAt:       createdAt.Add(time.Minute),
			}
			repository := &recordingCreateRepository{created: created}
			creator := NewCredentialCreator(repository, codec)
			plaintext := []byte("plaintext-secret-" + string(kind))
			input := CreateCredentialInput{
				Name:     "display-name-" + string(kind),
				Type:     kind,
				Username: "root-user-" + string(kind),
				Secret:   plaintext,
			}

			got, err := creator.CreateCredential(context.Background(), input)
			if err != nil {
				t.Fatalf("CreateCredential() error = %v", err)
			}
			if got != MaskCredential(created) {
				t.Fatalf("CreateCredential() = %#v, want %#v", got, MaskCredential(created))
			}
			if repository.calls != 1 || repository.writes != 1 {
				t.Fatalf("repository calls/writes = %d/%d, want 1/1", repository.calls, repository.writes)
			}
			if repository.input.ID == "" || strings.TrimSpace(repository.input.ID) != repository.input.ID {
				t.Fatalf("generated repository ID = %q, want opaque non-blank ID", repository.input.ID)
			}
			if repository.input.Name != input.Name || repository.input.Kind != input.Type || repository.input.Username != input.Username {
				t.Fatalf("repository input = %#v, want request fields preserved", repository.input)
			}
			if bytes.Equal(repository.input.EncryptedSecret, plaintext) {
				t.Fatalf("repository received plaintext secret: %q", repository.input.EncryptedSecret)
			}
			decoded := codec.Decode(repository.input.EncryptedSecret)
			if decoded.IsErr() || !bytes.Equal(decoded.Value(), plaintext) {
				t.Fatalf("repository ciphertext does not decode to request secret: %v", decoded.Err())
			}

			serialized, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("json.Marshal(view) error = %v", err)
			}
			returned := fmt.Sprintf("%T %#v %s", got, got, serialized)
			for _, forbidden := range []string{
				repository.input.ID,
				input.Username,
				string(plaintext),
				string(repository.input.EncryptedSecret),
				createdAt.Format(time.RFC3339Nano),
				"SSHCredential",
			} {
				if strings.Contains(returned, forbidden) {
					t.Fatalf("returned view exposed forbidden %q: %s", forbidden, returned)
				}
			}
		})
	}
}

func TestCredentialCreatorOrdersStepsAndPreservesFailureCauses(t *testing.T) {
	tests := []struct {
		name         string
		generatedID  string
		generatorErr error
		encoder      *recordingCreateEncoder
		repo         *recordingCreateRepository
		wantOrder    []string
		wantCause    error
	}{
		{
			generatorErr: errors.New("generator sentinel"),
			name:         "generator failure",
			encoder:      &recordingCreateEncoder{output: []byte("ciphertext")},
			repo:         &recordingCreateRepository{},
			wantOrder: []string{
				"id",
			},
		},
		{
			name:        "codec failure",
			generatedID: "generated-id",
			encoder:     &recordingCreateEncoder{err: errors.New("codec sentinel")},
			repo:        &recordingCreateRepository{},
			wantOrder: []string{
				"id",
				"codec",
			},
		},
		{
			name:        "repository failure",
			generatedID: "generated-id",
			encoder:     &recordingCreateEncoder{output: []byte("ciphertext")},
			repo:        &recordingCreateRepository{err: errors.New("repository sentinel")},
			wantOrder: []string{
				"id",
				"codec",
				"repository",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			events := make([]string, 0, 3)
			generator := func() (string, error) {
				events = append(events, "id")
				return tc.generatedID, tc.generatorErr
			}
			encoder := tc.encoder
			encoder.events = &events
			tc.repo.events = &events
			creator := newCredentialCreator(tc.repo, encoder, generator)

			got, err := creator.CreateCredential(context.Background(), validCreateInput())
			if got != (CredentialView{}) {
				t.Fatalf("failure view = %#v, want zero view", got)
			}
			if err == nil {
				t.Fatal("failure error = nil, want error")
			}
			if tc.generatorErr != nil {
				tc.wantCause = tc.generatorErr
			} else if tc.encoder.err != nil {
				tc.wantCause = tc.encoder.err
			} else {
				tc.wantCause = tc.repo.err
			}
			if err != tc.wantCause {
				t.Fatalf("failure error = %p/%v, want exact cause %p/%v", err, err, tc.wantCause, tc.wantCause)
			}
			if !reflect.DeepEqual(events, tc.wantOrder) {
				t.Fatalf("call order = %#v, want %#v", events, tc.wantOrder)
			}
			wantRepositoryCalls := 0
			if tc.name == "repository failure" {
				wantRepositoryCalls = 1
			}
			if tc.repo.calls != wantRepositoryCalls {
				t.Fatalf("repository calls = %d, want %d", tc.repo.calls, wantRepositoryCalls)
			}
		})
	}

	sensitiveID := "generated-sensitive-id"
	sensitiveCause := fmt.Errorf("repository entity id=%s username=%s secret=%s ciphertext=%s", sensitiveID, "root-user", "plaintext-secret", "ciphertext")
	events := []string{}
	encoder := &recordingCreateEncoder{events: &events, output: []byte("ciphertext")}
	repository := &recordingCreateRepository{events: &events, err: sensitiveCause}
	creator := newCredentialCreator(repository, encoder, func() (string, error) {
		events = append(events, "id")
		return sensitiveID, nil
	})
	got, err := creator.CreateCredential(context.Background(), CreateCredentialInput{
		Name:     "display-name",
		Type:     CredentialKindPassword,
		Username: "root-user",
		Secret:   []byte("plaintext-secret"),
	})
	if got != (CredentialView{}) || err == nil {
		t.Fatalf("sensitive repository failure = %#v, %v; want zero view and error", got, err)
	}
	if !errors.Is(err, sensitiveCause) {
		t.Fatalf("error = %v, want errors.Is original cause", err)
	}
	for _, forbidden := range []string{sensitiveID, "root-user", "plaintext-secret", "ciphertext"} {
		if strings.Contains(err.Error(), forbidden) {
			t.Fatalf("dependency diagnostic exposed %q: %v", forbidden, err)
		}
	}
}

func TestCredentialCreatorValidatesBeforeAnyDependencyOrDurableWork(t *testing.T) {
	tests := []struct {
		name  string
		input CreateCredentialInput
		ctx   context.Context
	}{
		{name: "nil context", input: validCreateInput(), ctx: nil},
		{name: "empty name", input: CreateCredentialInput{Type: CredentialKindPassword, Username: "root", Secret: []byte("secret")}, ctx: context.Background()},
		{name: "blank name", input: CreateCredentialInput{Name: " \t", Type: CredentialKindPassword, Username: "root", Secret: []byte("secret")}, ctx: context.Background()},
		{name: "leading name whitespace", input: CreateCredentialInput{Name: " name", Type: CredentialKindPassword, Username: "root", Secret: []byte("secret")}, ctx: context.Background()},
		{name: "trailing name whitespace", input: CreateCredentialInput{Name: "name ", Type: CredentialKindPassword, Username: "root", Secret: []byte("secret")}, ctx: context.Background()},
		{name: "invalid type", input: CreateCredentialInput{Name: "name", Type: CredentialKind("passwords"), Username: "root", Secret: []byte("secret")}, ctx: context.Background()},
		{name: "empty username", input: CreateCredentialInput{Name: "name", Type: CredentialKindPassword, Secret: []byte("secret")}, ctx: context.Background()},
		{name: "blank username", input: CreateCredentialInput{Name: "name", Type: CredentialKindPassword, Username: " \t", Secret: []byte("secret")}, ctx: context.Background()},
		{name: "leading username whitespace", input: CreateCredentialInput{Name: "name", Type: CredentialKindPassword, Username: " root", Secret: []byte("secret")}, ctx: context.Background()},
		{name: "trailing username whitespace", input: CreateCredentialInput{Name: "name", Type: CredentialKindPassword, Username: "root ", Secret: []byte("secret")}, ctx: context.Background()},
		{name: "empty secret", input: CreateCredentialInput{Name: "name", Type: CredentialKindPassword, Username: "root"}, ctx: context.Background()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			events := []string{}
			repository := &recordingCreateRepository{events: &events}
			encoder := &recordingCreateEncoder{events: &events, output: []byte("ciphertext")}
			generatorCalls := 0
			creator := newCredentialCreator(repository, encoder, func() (string, error) {
				generatorCalls++
				events = append(events, "id")
				return "generated-id", nil
			})

			got, err := creator.CreateCredential(tc.ctx, tc.input)
			if got != (CredentialView{}) || err == nil {
				t.Fatalf("invalid input result = %#v, %v; want zero view and error", got, err)
			}
			if generatorCalls != 0 || len(events) != 0 || repository.writes != 0 {
				t.Fatalf("invalid input touched dependencies: generator=%d events=%#v writes=%d", generatorCalls, events, repository.writes)
			}
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) || domainErr.Code != derrors.CodeInvalid {
				t.Fatalf("invalid input error = %v, want invalid DomainError", err)
			}
		})
	}
}

func TestCredentialCreatorRejectsNilLikeDependenciesBeforeGeneration(t *testing.T) {
	input := validCreateInput()

	var typedNilRepository *recordingCreateRepository
	creator := NewCredentialCreator(typedNilRepository, SecretCodec{})
	if got, err := creator.CreateCredential(context.Background(), input); got != (CredentialView{}) || err == nil {
		t.Fatalf("typed-nil repository result = %#v, %v; want unavailable failure", got, err)
	}

	var typedNilEncoder *recordingCreateEncoder
	generatorCalls := 0
	creator = newCredentialCreator(&recordingCreateRepository{}, typedNilEncoder, func() (string, error) {
		generatorCalls++
		return "generated-id", nil
	})
	if got, err := creator.CreateCredential(context.Background(), input); got != (CredentialView{}) || err == nil {
		t.Fatalf("typed-nil encoder result = %#v, %v; want unavailable failure", got, err)
	}
	if generatorCalls != 0 {
		t.Fatalf("typed-nil encoder generator calls = %d, want 0", generatorCalls)
	}
}

func validCreateInput() CreateCredentialInput {
	return CreateCredentialInput{
		Name:     "display-name",
		Type:     CredentialKindPassword,
		Username: "root-user",
		Secret:   []byte("plaintext-secret"),
	}
}

func requireCreateCodec(t *testing.T) SecretCodec {
	t.Helper()
	result := NewSecretCodec([]byte("0123456789abcdef0123456789abcdef"))
	if result.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", result.Err())
	}
	return result.Value()
}

type recordingCreateRepository struct {
	events  *[]string
	input   SSHCredential
	created SSHCredential
	err     error
	calls   int
	writes  int
}

func (r *recordingCreateRepository) Create(_ context.Context, input SSHCredential) (SSHCredential, error) {
	if r.events != nil {
		*r.events = append(*r.events, "repository")
	}
	r.calls++
	r.input = input
	if r.err != nil {
		return SSHCredential{}, r.err
	}
	r.writes++
	return r.created, nil
}

type recordingCreateEncoder struct {
	events *[]string
	output []byte
	err    error
}

func (e *recordingCreateEncoder) Encode(_ []byte) result.Result[[]byte] {
	if e.events != nil {
		*e.events = append(*e.events, "codec")
	}
	if e.err != nil {
		return result.Err[[]byte](e.err)
	}
	return result.Ok(append([]byte(nil), e.output...))
}
