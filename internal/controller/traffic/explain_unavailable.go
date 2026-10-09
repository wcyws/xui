package traffic

// UnavailabilityInput contains only caller-read safe facts. Nil is unknown.
type UnavailabilityInput struct {
	BindingPresent, BindingEnabled, BindingSelected bool
	ClientEligible                                  *bool
	ClientReason                                    string
	NodeQuotaBytes                                  *int64
	NodeAllowed, InboundAllowed, ClientAllowed      *bool
}
type UnavailabilityReason struct {
	Code    string `json:"code"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

func ExplainUnavailable(in UnavailabilityInput) []UnavailabilityReason {
	reasons := make([]UnavailabilityReason, 0)
	add := func(code, message string) {
		reasons = append(reasons, UnavailabilityReason{Code: code, Message: message})
	}
	switch {
	case !in.BindingPresent:
		add("binding_missing", "Current Binding is absent")
	case !in.BindingEnabled:
		add("binding_disabled", "Current Binding is disabled")
	case !in.BindingSelected:
		add("binding_inbound_unassigned", "Inbound is absent from the current Binding")
	}
	if in.ClientEligible == nil {
		add("client_policy_missing", "Center Client B policy is unknown")
	} else if !*in.ClientEligible {
		add("center_client_"+in.ClientReason, "Center Client B is unavailable")
	}
	if in.NodeQuotaBytes == nil {
		add("node_policy_missing", "Center Node A policy is unknown")
	} else if *in.NodeQuotaBytes == 0 {
		add("center_node_quota_zero", "Center Node A quota is zero")
	}
	if in.NodeAllowed != nil && !*in.NodeAllowed {
		add("runtime_node_blocked", "Observed Node A blocks traffic")
	}
	if in.InboundAllowed != nil && !*in.InboundAllowed {
		add("runtime_inbound_blocked", "Observed inbound is blocked")
	}
	if in.ClientAllowed != nil && !*in.ClientAllowed {
		add("runtime_client_blocked", "Observed Client is blocked")
	}
	return reasons
}
