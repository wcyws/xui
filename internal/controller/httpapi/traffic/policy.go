package traffic

import (
	"context"
	"encoding/json"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/traffic"
	"net/http"
	"time"
)

type PolicyService interface {
	GetNodePolicy(context.Context, string) (domain.NodePolicyView, error)
	GetClientPolicy(context.Context, string) (domain.ClientPolicyView, error)
	SetNodePolicy(context.Context, string, domain.NodeQuotaPatch) (domain.NodePolicySaveResult, error)
	SetClientPolicy(context.Context, string, domain.ClientPolicyPatch) (domain.ClientPolicySaveResult, error)
}
type policyInput struct {
	QuotaBytes  *int64                   `json:"quota_bytes"`
	Mode        *policy.NodeUsageMode    `json:"node_usage_mode"`
	Enabled     *bool                    `json:"enabled"`
	ResetPolicy *policy.FixedResetPolicy `json:"reset_policy"`
	ExpiresAt   *time.Time               `json:"expires_at"`
	fields      map[string]json.RawMessage
}

func (p *policyInput) UnmarshalJSON(raw []byte) error {
	type plain policyInput
	if err := json.Unmarshal(raw, (*plain)(p)); err != nil {
		return err
	}
	var err error
	p.fields, err = policy.StrictObject(raw, "quota_bytes", "node_usage_mode", "reset_policy", "enabled", "expires_at")
	return err
}
func (p policyInput) validate(node bool) error {
	if len(p.fields) == 0 {
		return derrors.Invalid("empty policy patch", "traffic.policy")
	}
	for key, v := range p.fields {
		allowed := key == "quota_bytes" || key == "reset_policy" || node && (key == "node_usage_mode" || key == "reset_policy") || !node && (key == "enabled" || key == "expires_at")
		if !allowed || string(v) == "null" && key != "expires_at" && key != "reset_policy" {
			return derrors.Invalid("invalid policy field", "traffic.policy")
		}
	}
	return nil
}
func NewPolicyHandler(s PolicyService, node bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError := func(err error) { common.WriteAPIResultContext(w, r.Context(), result.Err[any](err)) }
		if s == nil {
			writeError(derrors.Unavailable("traffic policy provider unavailable", "traffic.policy"))
			return
		}
		id := r.PathValue("id")
		if r.Method == http.MethodGet {
			if node {
				p, err := s.GetNodePolicy(r.Context(), id)
				if err != nil {
					writeError(err)
				} else {
					common.WriteAPIResultContext(w, r.Context(), result.Ok(p))
				}
				return
			}
			p, err := s.GetClientPolicy(r.Context(), id)
			if err != nil {
				writeError(err)
			} else {
				common.WriteAPIResultContext(w, r.Context(), result.Ok(p))
			}
			return
		}
		var input policyInput
		if err := common.DecodeJSON(r, &input); err != nil {
			writeError(err)
			return
		}
		if err := input.validate(node); err != nil {
			writeError(err)
			return
		}
		if node {
			out, err := s.SetNodePolicy(r.Context(), id, domain.NodeQuotaPatch{QuotaBytes: input.QuotaBytes, Mode: input.Mode, ResetPolicy: input.ResetPolicy, ResetPolicyPresent: input.fields["reset_policy"] != nil})
			if !out.Saved && err != nil {
				writeError(err)
				return
			}
			common.WriteAPIResultContext(w, r.Context(), result.Ok(out))
			return
		}
		_, present := input.fields["expires_at"]
		out, err := s.SetClientPolicy(r.Context(), id, domain.ClientPolicyPatch{QuotaBytes: input.QuotaBytes, Enabled: input.Enabled, ExpiresAt: input.ExpiresAt, ExpiryPresent: present, ResetPolicy: input.ResetPolicy, ResetPolicyPresent: input.fields["reset_policy"] != nil})
		if !out.Saved && err != nil {
			writeError(err)
			return
		}
		common.WriteAPIResultContext(w, r.Context(), result.Ok(out))
	})
}
