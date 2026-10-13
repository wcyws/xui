package systemops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/systemops"
)

type ProviderCleaner interface {
	PrepareProviderCleanup(context.Context, string, domain.CleanupSelection) (domain.CleanupPlan, error)
	RemoveProviderBloat(context.Context, string, domain.CleanupRequest) (contracttask.Task, error)
}

type ProviderCleanupHandler struct{ service ProviderCleaner }

func NewProviderCleanupHandler(service ProviderCleaner) *ProviderCleanupHandler {
	return &ProviderCleanupHandler{service: service}
}

func (h *ProviderCleanupHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleProviderCleanup(w, r)
}

func (h *ProviderCleanupHandler) HandleProviderCleanup(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	var selection domain.CleanupSelection
	var request domain.CleanupRequest
	var err error
	if r.Method == http.MethodGet {
		selection, err = decodeCleanupQuery(r)
	} else {
		if r.URL.RawQuery != "" {
			err = derrors.New(derrors.CodeInvalid, "cleanup POST does not accept query fields")
		}
		if err == nil {
			var raw json.RawMessage
			err = common.DecodeJSON(r, &raw)
			if err == nil {
				request, err = decodeCleanupRequest(raw)
			}
		}
	}
	if err == nil && (h == nil || h.service == nil || reflect.ValueOf(h.service).Kind() == reflect.Pointer && reflect.ValueOf(h.service).IsNil()) {
		err = derrors.New(derrors.CodeUnavailable, "provider cleanup is unavailable")
	}
	if r.Method == http.MethodGet {
		var plan domain.CleanupPlan
		if err == nil {
			plan, err = h.service.PrepareProviderCleanup(r.Context(), r.PathValue("id"), selection)
		}
		if err != nil {
			return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domain.CleanupPlan](err)))
		}
		return common.WriteAPIResultContext(w, r.Context(), result.Ok(plan))
	}
	var task contracttask.Task
	if err == nil {
		task, err = h.service.RemoveProviderBloat(r.Context(), r.PathValue("id"), request)
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err)))
	}
	return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(task))
}

func decodeCleanupQuery(r *http.Request) (domain.CleanupSelection, error) {
	invalid := derrors.New(derrors.CodeInvalid, "cleanup prepare requires only exact service and package query lists, without a body")
	if r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
		return domain.CleanupSelection{}, invalid
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return domain.CleanupSelection{}, invalid
	}
	selection := domain.CleanupSelection{Services: []string{}, Packages: []domain.CleanupPackageID{}}
	for key, values := range query {
		switch key {
		case "service":
			selection.Services = values
		case "package":
			for _, value := range values {
				name, arch, ok := strings.Cut(value, ":")
				if !ok {
					return selection, invalid
				}
				selection.Packages = append(selection.Packages, domain.CleanupPackageID{Name: name, Architecture: arch})
			}
		default:
			return selection, invalid
		}
	}
	if !selection.Valid() {
		return selection, invalid
	}
	return selection, nil
}

// Token-level objects reject duplicate keys instead of allowing the last
// occurrence to silently replace part of the user's confirmed selection.
func cleanupObject(raw json.RawMessage, keys ...string) (map[string]json.RawMessage, error) {
	invalid := derrors.New(derrors.CodeInvalid, "cleanup request has missing, duplicate or invalid fields")
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return nil, invalid
	}
	fields := make(map[string]json.RawMessage)
	for d.More() {
		token, err = d.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, invalid
		}
		allowed := false
		for _, expected := range keys {
			if key == expected {
				allowed = true
			}
		}
		if _, exists := fields[key]; !allowed || exists {
			return nil, invalid
		}
		var value json.RawMessage
		if err = d.Decode(&value); err != nil || bytes.Equal(value, []byte("null")) {
			return nil, invalid
		}
		fields[key] = value
	}
	token, err = d.Token()
	if err != nil || token != json.Delim('}') || len(fields) != len(keys) {
		return nil, invalid
	}
	return fields, nil
}

func decodeCleanupRequest(raw json.RawMessage) (domain.CleanupRequest, error) {
	invalid := derrors.New(derrors.CodeInvalid, "cleanup requires services, packages and a snapshot")
	fields, err := cleanupObject(raw, "services", "packages", "snapshot")
	if err != nil {
		return domain.CleanupRequest{}, err
	}
	var request domain.CleanupRequest
	if json.Unmarshal(fields["services"], &request.Services) != nil || json.Unmarshal(fields["snapshot"], &request.Snapshot) != nil {
		return request, invalid
	}
	var packages []json.RawMessage
	if json.Unmarshal(fields["packages"], &packages) != nil {
		return request, invalid
	}
	request.Packages = []domain.CleanupPackageID{}
	for _, raw := range packages {
		f, err := cleanupObject(raw, "name", "architecture")
		if err != nil {
			return request, err
		}
		var p domain.CleanupPackageID
		if json.Unmarshal(f["name"], &p.Name) != nil || json.Unmarshal(f["architecture"], &p.Architecture) != nil {
			return request, invalid
		}
		request.Packages = append(request.Packages, p)
	}
	if !request.Valid() {
		return request, invalid
	}
	return request, nil
}
