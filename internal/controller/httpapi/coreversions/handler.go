package coreversions

import (
	"context"
	"encoding/json"
	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/coreversions"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"net/http"
	"net/url"
)

type Provider interface {
	Versions(context.Context, string) (domain.Versions, error)
	VersionsForBootstrap(context.Context, string) (domain.Versions, error)
	Official(context.Context, string) (domain.OfficialVersions, error)
	Installed(context.Context, string, string) (domain.InstalledFiles, error)
	Install(context.Context, string, string, string) (contracttask.Task, error)
}

func NewHandler(p Provider, action string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if action == "installed" {
			w.Header().Set("Cache-Control", "no-store")
		}
		if p == nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[any](derrors.New(derrors.CodeUnavailable, "Core versions unavailable")))
			return
		}
		switch action {
		case "installed":
			query, err := url.ParseQuery(r.URL.RawQuery)
			cores := query["core"]
			if err != nil || len(query) != 1 || len(cores) != 1 || (cores[0] != catalog.Xray && cores[0] != catalog.SingBox) {
				common.WriteAPIResultContext(w, r.Context(), result.Err[domain.InstalledFiles](derrors.New(derrors.CodeInvalid, "select exactly one Core type")))
				return
			}
			v, err := p.Installed(r.Context(), r.PathValue("id"), cores[0])
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[domain.InstalledFiles](err))
				return
			}
			common.WriteAPIResultContext(w, r.Context(), result.Ok(v))
		case "versions":
			coreType, err := readCoreType(r)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[domain.Versions](err))
				return
			}
			read := p.Versions
			if r.URL.Query().Get("bootstrap") == "true" {
				read = p.VersionsForBootstrap
			}
			v, err := read(r.Context(), coreType)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[domain.Versions](err))
				return
			}
			common.WriteAPIResultContext(w, r.Context(), result.Ok(v))
		case "official":
			coreType, err := readCoreType(r)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[domain.OfficialVersions](err))
				return
			}
			v, err := p.Official(r.Context(), coreType)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[domain.OfficialVersions](err))
				return
			}
			common.WriteAPIResultContext(w, r.Context(), result.Ok(v))
		case "install":
			var raw json.RawMessage
			if err := common.DecodeJSON(r, &raw); err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
				return
			}
			coreType, err := readCoreType(r)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
				return
			}
			v, err := domain.ParseVersion(raw, coreType)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
				return
			}
			t, err := p.Install(r.Context(), r.PathValue("id"), coreType, v)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
				return
			}
			common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok(t))
		}
	})
}

func readCoreType(r *http.Request) (string, error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return "", derrors.New(derrors.CodeInvalid, "invalid Core selector").WithWrap(err)
	}
	values, present := query["core"]
	if !present {
		return catalog.Xray, nil
	}
	if len(values) != 1 || values[0] == "" {
		return "", derrors.New(derrors.CodeInvalid, "invalid Core selector")
	}
	return values[0], nil
}

type acceptedWriter struct{ http.ResponseWriter }

func (w acceptedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(status)
}
