package certificates

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const DNSUpsertTaskKind = "cloudflare.dns.upsert"
const DNSProxyTaskKind = "cloudflare.dns.proxy"

type dnsAdmission struct {
	sdk    dnsSDK
	result DNSTaskResult
}

func (s *Service) dnsTarget(ctx context.Context, id string) (dnsAdmission, error) {
	h, err := s.cloudflare.GetHostname(ctx, id)
	if err != nil {
		return dnsAdmission{}, err
	}
	p, err := s.cloudflare.GetProvider(ctx, h.ProviderID)
	if err != nil {
		return dnsAdmission{}, err
	}
	token := s.codec.Decode(p.EncryptedToken)
	if token.IsErr() {
		return dnsAdmission{}, &dnsFailure{code: "cloudflare.provider_secret_unavailable", outcome: "failed", cause: token.Err()}
	}
	return dnsAdmission{sdk: newDNSSDK(string(token.Value())), result: DNSTaskResult{NodeID: h.NodeID, ProviderID: p.ID, HostnameID: h.ID, FQDN: h.FQDN, ZoneID: p.ZoneID, Outcome: "queued", Phase: "prepared"}}, nil
}
func (s *Service) GetDNSRecords(ctx context.Context, id string) (DNSRecords, error) {
	in, err := s.dnsTarget(ctx, id)
	if err != nil {
		return DNSRecords{}, err
	}
	out := in.result
	zone, err := in.sdk.zone(ctx, out.ZoneID, out.FQDN)
	if err != nil {
		return DNSRecords{}, err
	}
	records, err := in.sdk.list(ctx, out.ZoneID, out.FQDN)
	if err != nil {
		return DNSRecords{}, err
	}
	return DNSRecords{out.NodeID, out.ProviderID, out.HostnameID, out.FQDN, out.ZoneID, zone, records, time.Now().UTC()}, nil
}
func (s *Service) UpsertDNSRecord(ctx context.Context, id string, input DNSUpsertInput) (contracttask.Task, error) {
	ip, err := netip.ParseAddr(input.Content)
	if err != nil || (input.Type != "A" && input.Type != "AAAA") || (input.Type == "A" && !ip.Is4()) || (input.Type == "AAAA" && (!ip.Is6() || ip.Is4In6() || ip.Zone() != "")) || input.TTL == nil || *input.TTL < 1 || input.Proxied == nil {
		return contracttask.Task{}, invalid("explicit A/AAAA address, integer TTL and proxied are required")
	}
	in, err := s.dnsTarget(ctx, id)
	if err != nil {
		return contracttask.Task{}, err
	}
	// Copy pointer input: accepted values cannot change after admission.
	ttl := *input.TTL
	in.result.Requested = DNSRequested{RecordID: input.RecordID, Type: input.Type, Content: input.Content, TTL: &ttl, Proxied: *input.Proxied}
	in.result.Operation = "create"
	if input.RecordID != "" {
		in.result.Operation = "update"
	}
	return s.enqueueDNS(ctx, in, DNSUpsertTaskKind)
}
func (s *Service) SetCloudflareProxy(ctx context.Context, id, recordID string, input DNSProxyInput) (contracttask.Task, error) {
	if recordID == "" || input.Proxied == nil {
		return contracttask.Task{}, invalid("exact record ID and explicit proxied are required")
	}
	in, err := s.dnsTarget(ctx, id)
	if err != nil {
		return contracttask.Task{}, err
	}
	in.result.Operation = "proxy"
	in.result.Requested = DNSRequested{RecordID: recordID, Proxied: *input.Proxied}
	return s.enqueueDNS(ctx, in, DNSProxyTaskKind)
}
func (s *Service) enqueueDNS(ctx context.Context, in dnsAdmission, kind string) (contracttask.Task, error) {
	raw, err := json.Marshal(in.result)
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		task, err := s.creator.CreateTask(ctx, kind, &in.result.NodeID, raw)
		if err == nil {
			s.dnsPending.Store(task.ID, in)
		}
		return task, err
	})
}
func dnsExact(r *DNSRecord, out DNSTaskResult, id string) bool {
	return r != nil && r.ID == id && dnsName(r.Name) == dnsName(out.FQDN) && (r.Type == "A" || r.Type == "AAAA") && (out.Requested.Type == "" || r.Type == out.Requested.Type)
}
func sameIP(a, b string) bool {
	x, e := netip.ParseAddr(a)
	y, f := netip.ParseAddr(b)
	return e == nil && f == nil && x == y
}
func dnsWritten(r *DNSRecord, out DNSTaskResult) bool {
	if !dnsExact(r, out, r.ID) || (out.Requested.RecordID != "" && r.ID != out.Requested.RecordID) || r.Proxied != out.Requested.Proxied {
		return false
	}
	if out.Operation == "proxy" {
		return r.Type == out.Before.Type && sameIP(r.Content, out.Before.Content)
	}
	return sameIP(r.Content, out.Requested.Content) && (r.TTL == *out.Requested.TTL || (r.Proxied && r.TTL == 1))
}
func (s *Service) HandleDNSTask(ctx context.Context, task contracttask.Task) error {
	value, ok := s.dnsPending.LoadAndDelete(task.ID)
	if !ok {
		return errors.New("Cloudflare DNS admission unavailable")
	}
	in := value.(dnsAdmission)
	out := in.result
	jobCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out.Outcome = "running"
	out.Phase = "checking_zone"
	if err := s.persistDNS(ctx, task.ID, out); err != nil {
		return err
	}
	zone, err := in.sdk.zone(jobCtx, out.ZoneID, out.FQDN)
	if err != nil {
		return s.failDNS(ctx, task.ID, &out, err)
	}
	out.ZoneName = zone
	out.Phase = "checking_record"
	if err := s.persistDNS(ctx, task.ID, out); err != nil {
		return err
	}
	if out.Operation != "create" {
		before, err := in.sdk.get(jobCtx, out.ZoneID, out.Requested.RecordID)
		if err != nil {
			return s.failDNS(ctx, task.ID, &out, err)
		}
		out.Before = before
		if !dnsExact(before, out, out.Requested.RecordID) {
			return s.failDNS(ctx, task.ID, &out, dnsMismatch())
		}
	}
	out.Phase = "mutation"
	if err := s.persistDNS(ctx, task.ID, out); err != nil {
		return err
	}
	mutation, err := in.sdk.write(jobCtx, out)
	if err != nil {
		return s.failDNS(ctx, task.ID, &out, err)
	}
	out.Mutation = mutation
	if !dnsWritten(mutation, out) {
		return s.failDNS(ctx, task.ID, &out, &dnsFailure{code: "cloudflare.mutation_mismatch", outcome: "unknown"})
	}
	out.Phase = "readback"
	if err := s.persistDNS(ctx, task.ID, out); err != nil {
		return err
	}
	observed, err := in.sdk.get(jobCtx, out.ZoneID, mutation.ID)
	if err != nil {
		var failure *dnsFailure
		if errors.As(err, &failure) {
			failure.outcome = "unknown"
		}
		return s.failDNS(ctx, task.ID, &out, err)
	}
	out.Observed = observed
	now := time.Now().UTC()
	out.ReadAt = &now
	if !dnsExact(observed, out, mutation.ID) || observed.Type != mutation.Type || !sameIP(observed.Content, mutation.Content) || observed.TTL != mutation.TTL || observed.Proxied != mutation.Proxied || observed.Proxiable != mutation.Proxiable {
		return s.failDNS(ctx, task.ID, &out, &dnsFailure{code: "cloudflare.readback_mismatch", outcome: "unknown"})
	}
	out.Outcome = "success"
	out.Phase = "complete"
	return s.persistDNS(ctx, task.ID, out)
}
func (s *Service) failDNS(ctx context.Context, id string, out *DNSTaskResult, err error) error {
	var failure *dnsFailure
	if errors.As(err, &failure) {
		out.Outcome = failure.outcome
		out.ErrorCode = failure.code
		out.HTTPStatus = failure.status
		out.CFErrorCodes = failure.codes
	}
	return errors.Join(err, s.persistDNS(ctx, id, *out))
}
func (s *Service) persistDNS(ctx context.Context, id string, out DNSTaskResult) error {
	persist, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	raw, err := json.Marshal(out)
	if err != nil {
		return err
	}
	progress := 0
	if out.Outcome == "success" {
		progress = 100
	}
	if err = s.store.UpdatePayload(persist, id, raw, out.Phase, progress); err != nil {
		return &dnsFailure{code: "cloudflare.persistence_failed", cause: err}
	}
	return nil
}
func (s *Service) RecoverInterruptedDNS(ctx context.Context) error {
	for _, kind := range []string{DNSUpsertTaskKind, DNSProxyTaskKind} {
		rows, err := s.store.List(ctx, contracttask.TaskFilter{Kind: kind})
		if err != nil {
			return err
		}
		for _, task := range rows {
			if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
				continue
			}
			var out DNSTaskResult
			if err := json.Unmarshal(task.Payload, &out); err != nil {
				return err
			}
			out.Outcome = "unknown"
			out.Phase = "process_interrupted"
			out.ErrorCode = "cloudflare.process_interrupted"
			if err := s.persistDNS(ctx, task.ID, out); err != nil {
				return err
			}
			if _, err := s.store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, out.Phase, 0); err != nil {
				return err
			}
		}
	}
	return nil
}
