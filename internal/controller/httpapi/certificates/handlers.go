package certificates

import (
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domain "github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

func NewHandler(service *domain.Service, action string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if action == "cfxhttp-preset" || action == "hostname-binding" {
			w.Header().Set("Cache-Control", "no-store")
		}
		if service == nil {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[any](derrors.New(derrors.CodeUnavailable, "certificate service unavailable")))
			return
		}
		var out any
		var err error
		switch action {
		case "hostname-binding":
			var in domain.HostnameBindingInput
			err = common.DecodeJSON(r, &in)
			if err == nil {
				out, err = service.BindHostnameToInbound(r.Context(), r.PathValue("id"), r.PathValue("inbound_id"), in)
			}
		case "cfxhttp-preset":
			var in domain.CFXHTTPPresetInput
			err = common.DecodeJSON(r, &in)
			if err == nil {
				out, err = service.BuildCFXHTTPPreset(r.Context(), r.PathValue("id"), in)
			}
		case "providers.create":
			var in domain.CreateProviderInput
			err = common.DecodeJSON(r, &in)
			if err == nil {
				out, err = service.CreateCloudflareProvider(r.Context(), in)
			}
		case "providers.list":
			out, err = service.ListCloudflareProviders(r.Context())
		case "hostnames.create":
			var in domain.CreateHostnameInput
			err = common.DecodeJSON(r, &in)
			if err == nil {
				out, err = service.CreateHostname(r.Context(), in)
			}
		case "hostnames.list":
			out, err = service.ListHostnames(r.Context(), domain.HostnameFilter{NodeID: r.URL.Query().Get("node_id"), ProviderID: r.URL.Query().Get("provider_id")})
		case "dns.list":
			out, err = service.GetDNSRecords(r.Context(), r.PathValue("id"))
		case "dns.upsert":
			var in domain.DNSUpsertInput
			err = common.DecodeJSON(r, &in)
			if err == nil {
				out, err = service.UpsertDNSRecord(r.Context(), r.PathValue("id"), in)
			}
		case "dns.proxy":
			var in domain.DNSProxyInput
			err = common.DecodeJSON(r, &in)
			if err == nil {
				out, err = service.SetCloudflareProxy(r.Context(), r.PathValue("id"), r.PathValue("record_id"), in)
			}
		case "profiles.create":
			var in domain.CreateProfileInput
			err = common.DecodeJSON(r, &in)
			if err == nil {
				out, err = service.CreateCertificateProfile(r.Context(), in)
			}
		case "profiles.list":
			out, err = service.ListCertificateProfiles(r.Context(), r.URL.Query().Get("node_id"))
		case "status":
			out, err = service.GetCertificateStatus(r.Context(), r.PathValue("id"))
		case "issue", "renew":
			var in struct {
				ProfileID string `json:"profile_id"`
			}
			err = common.DecodeJSON(r, &in)
			if err == nil {
				if action == "issue" {
					out, err = service.IssueCertificateNow(r.Context(), r.PathValue("id"), in.ProfileID)
				} else {
					out, err = service.RenewCertificateNow(r.Context(), r.PathValue("id"), in.ProfileID)
				}
			}
		}
		if err != nil {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[any](err))
			return
		}
		if action == "issue" || action == "renew" || action == "dns.upsert" || action == "dns.proxy" {
			w = acceptedWriter{w}
		}
		_ = common.WriteAPIResultContext(w, r.Context(), result.Ok(out))
	})
}

type acceptedWriter struct{ http.ResponseWriter }

func (w acceptedWriter) WriteHeader(code int) {
	if code == http.StatusOK {
		code = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(code)
}
