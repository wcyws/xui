package credentials_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

func TestMaskCredentialProjectsPasswordAndPrivateKey(t *testing.T) {
	updatedAt := time.Date(2026, time.August, 9, 7, 8, 9, 123456789, time.UTC)
	cases := []struct {
		name   string
		entity credentials.SSHCredential
		want   credentials.CredentialView
	}{
		{
			name: "password",
			entity: credentials.SSHCredential{
				ID:              "credential-password-id",
				Name:            "password-display-name",
				Kind:            credentials.CredentialKindPassword,
				Username:        "password-user",
				EncryptedSecret: []byte("password-secret-must-not-appear"),
				CreatedAt:       updatedAt.Add(-time.Hour),
				UpdatedAt:       updatedAt,
			},
			want: credentials.CredentialView{
				ID:        "credential-password-id",
				Name:      "password-display-name",
				Type:      credentials.CredentialKindPassword,
				UpdatedAt: updatedAt,
			},
		},
		{
			name: "private key",
			entity: credentials.SSHCredential{
				ID:              "credential-private-key-id",
				Name:            "private-key-display-name",
				Kind:            credentials.CredentialKindPrivateKey,
				Username:        "private-key-user",
				EncryptedSecret: []byte("private-key-secret-must-not-appear"),
				CreatedAt:       updatedAt.Add(-2 * time.Hour),
				UpdatedAt:       updatedAt.Add(time.Minute),
			},
			want: credentials.CredentialView{
				ID:        "credential-private-key-id",
				Name:      "private-key-display-name",
				Type:      credentials.CredentialKindPrivateKey,
				UpdatedAt: updatedAt.Add(time.Minute),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := cloneSSHCredentialForViewTest(tc.entity)
			got := credentials.MaskCredential(tc.entity)

			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("MaskCredential() = %#v, want %#v", got, tc.want)
			}
			if !reflect.DeepEqual(tc.entity, before) {
				t.Fatalf("MaskCredential mutated entity: before=%#v after=%#v", before, tc.entity)
			}
		})
	}
}

func TestMaskCredentialIsConsumedByCommonSuccessSerializer(t *testing.T) {
	updatedAt := time.Date(2026, time.August, 9, 8, 9, 10, 987654321, time.UTC)
	entity := credentials.SSHCredential{
		ID:              "serializer-credential-id",
		Name:            "serializer-display-name",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "serializer-user",
		EncryptedSecret: []byte("serializer-secret-must-not-appear"),
		CreatedAt:       updatedAt.Add(-24 * time.Hour),
		UpdatedAt:       updatedAt,
	}
	before := cloneSSHCredentialForViewTest(entity)
	view := credentials.MaskCredential(entity)

	rec := httptest.NewRecorder()
	common.WriteAPIResult(rec, result.Ok(view))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("content-type = %q, want application/json; charset=utf-8", got)
	}
	if !reflect.DeepEqual(entity, before) {
		t.Fatalf("serializer path mutated entity: before=%#v after=%#v", before, entity)
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, rec.Body.Bytes())
	}
	if got, want := sortedJSONKeys(envelope), []string{"data", "ok", "request_id"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("envelope keys = %v, want %v", got, want)
	}
	var ok bool
	if err := json.Unmarshal(envelope["ok"], &ok); err != nil {
		t.Fatalf("decode envelope ok: %v", err)
	}
	if !ok {
		t.Fatal("envelope ok = false, want true")
	}
	var requestID string
	if err := json.Unmarshal(envelope["request_id"], &requestID); err != nil {
		t.Fatalf("decode request_id: %v", err)
	}
	if requestID == "" {
		t.Fatal("envelope request_id is empty")
	}

	var data map[string]json.RawMessage
	if err := json.Unmarshal(envelope["data"], &data); err != nil {
		t.Fatalf("decode credential data: %v", err)
	}
	if got, want := sortedJSONKeys(data), []string{"id", "name", "type", "updated_at"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("credential data keys = %v, want %v", got, want)
	}
	var name, kind, timestamp string
	if err := json.Unmarshal(data["name"], &name); err != nil {
		t.Fatalf("decode name: %v", err)
	}
	if err := json.Unmarshal(data["type"], &kind); err != nil {
		t.Fatalf("decode type: %v", err)
	}
	if err := json.Unmarshal(data["updated_at"], &timestamp); err != nil {
		t.Fatalf("decode updated_at: %v", err)
	}
	if name != entity.Name || kind != string(entity.Kind) || timestamp != updatedAt.Format(time.RFC3339Nano) {
		t.Fatalf("credential data = name=%q type=%q updated_at=%q, want %q %q %q", name, kind, timestamp, entity.Name, entity.Kind, updatedAt.Format(time.RFC3339Nano))
	}

	body := rec.Body.String()
	for _, forbidden := range []string{
		`"username"`,
		`"encrypted_secret"`,
		`"secret"`,
		`"created_at"`,
		entity.Username,
		string(entity.EncryptedSecret),
		entity.CreatedAt.Format(time.RFC3339Nano),
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("serialized credential contains forbidden field/value %q: %s", forbidden, body)
		}
	}
	if bytes.Contains(rec.Body.Bytes(), entity.EncryptedSecret) {
		t.Fatalf("serialized credential contains encrypted secret bytes: %s", body)
	}
}

func cloneSSHCredentialForViewTest(entity credentials.SSHCredential) credentials.SSHCredential {
	entity.EncryptedSecret = append([]byte(nil), entity.EncryptedSecret...)
	return entity
}

func sortedJSONKeys(values map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
