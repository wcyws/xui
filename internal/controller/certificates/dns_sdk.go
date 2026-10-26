package certificates

import (
	"context"
	"errors"
	"github.com/tidwall/gjson"
	"net/http"
	"strings"

	cf "github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/dns"
	"github.com/cloudflare/cloudflare-go/v6/option"
	"github.com/cloudflare/cloudflare-go/v6/zones"
)

// Direct official v6.10.0 services avoid the top-level client's environment
// credentials. All requests use the saved provider and zero SDK retries.
type dnsSDK struct {
	records *dns.RecordService
	zones   *zones.ZoneService
}

func newDNSSDK(token string) dnsSDK {
	opts := []option.RequestOption{option.WithEnvironmentProduction(), option.WithAPIToken(token), option.WithMaxRetries(0)}
	return dnsSDK{dns.NewRecordService(opts...), zones.NewZoneService(opts...)}
}

type dnsFailure struct {
	code    string
	outcome string
	status  *int
	codes   []int64
	cause   error
}

func (e *dnsFailure) Error() string { return e.code }
func (e *dnsFailure) Unwrap() error { return e.cause }
func dnsError(err error, response *http.Response) error {
	e := &dnsFailure{code: "cloudflare.response_unavailable", outcome: "unknown", cause: err}
	if response != nil {
		status := response.StatusCode
		e.status = &status
	}
	var api *cf.Error
	if errors.As(err, &api) {
		status := api.StatusCode
		e.status = &status
		for _, item := range api.Errors {
			e.codes = append(e.codes, item.Code)
		}
		if status >= 400 && status < 500 && status != 408 {
			e.outcome = "failed"
			e.code = "cloudflare.rejected"
		}
	}
	return e
}
func dnsMismatch() error         { return &dnsFailure{code: "cloudflare.target_mismatch", outcome: "failed"} }
func dnsName(name string) string { return strings.ToLower(strings.TrimSuffix(name, ".")) }
func (c dnsSDK) zone(ctx context.Context, id, fqdn string) (string, error) {
	var response *http.Response
	z, err := c.zones.Get(ctx, zones.ZoneGetParams{ZoneID: cf.F(id)}, option.WithResponseInto(&response))
	if err != nil {
		return "", dnsError(err, response)
	}
	if z == nil || z.ID != id || z.Name == "" || z.JSON.ID.IsNull() || z.JSON.Name.IsNull() {
		return "", dnsError(errors.New("zone response invalid"), response)
	}
	name, target := dnsName(z.Name), dnsName(fqdn)
	if target != name && !strings.HasSuffix(target, "."+name) {
		return "", dnsMismatch()
	}
	return z.Name, nil
}

type jsonField interface {
	IsNull() bool
	IsInvalid() bool
}

func recordView(r *dns.RecordResponse) (*DNSRecord, error) {
	if r == nil {
		return nil, errors.New("record response missing")
	}
	for _, f := range []jsonField{r.JSON.ID, r.JSON.Name, r.JSON.Type, r.JSON.Content, r.JSON.TTL, r.JSON.Proxied, r.JSON.Proxiable} {
		if f.IsNull() || f.IsInvalid() {
			return nil, errors.New("record response incomplete")
		}
	}
	if r.ID == "" || r.Name == "" || r.Type == "" || r.TTL < 1 || r.TTL != dns.TTL(int64(r.TTL)) {
		return nil, errors.New("record response invalid")
	}
	return &DNSRecord{r.ID, r.Name, string(r.Type), r.Content, int64(r.TTL), r.Proxied, r.Proxiable}, nil
}
func (c dnsSDK) list(ctx context.Context, zone, fqdn string) ([]DNSRecord, error) {
	var response *http.Response
	// The pinned SDK GetNextPage clones with context.Background. Preserve
	// the caller's process/request context through its existing middleware seam.
	page, err := c.records.List(ctx, dns.RecordListParams{ZoneID: cf.F(zone), Name: cf.F(dns.RecordListParamsName{Exact: cf.F(fqdn)})}, option.WithResponseInto(&response), option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		return next(req.WithContext(ctx))
	}))
	out := make([]DNSRecord, 0)
	for page != nil && err == nil {
		if page.JSON.Result.IsNull() || page.JSON.Result.IsInvalid() || gjson.Get(page.JSON.RawJSON(), "success").Type != gjson.True {
			return nil, dnsError(errors.New("record list response incomplete"), response)
		}
		for _, raw := range page.Result {
			r, viewErr := recordView(&raw)
			if viewErr != nil {
				return nil, dnsError(viewErr, response)
			}
			if dnsName(r.Name) != dnsName(fqdn) {
				return nil, dnsMismatch()
			}
			out = append(out, *r)
		}
		page, err = page.GetNextPage()
	}
	if err != nil {
		return nil, dnsError(err, response)
	}
	return out, nil
}
func (c dnsSDK) get(ctx context.Context, zone, id string) (*DNSRecord, error) {
	var response *http.Response
	raw, err := c.records.Get(ctx, id, dns.RecordGetParams{ZoneID: cf.F(zone)}, option.WithResponseInto(&response))
	if err != nil {
		return nil, dnsError(err, response)
	}
	r, err := recordView(raw)
	if err != nil {
		return nil, dnsError(err, response)
	}
	return r, nil
}
func (c dnsSDK) write(ctx context.Context, out DNSTaskResult) (*DNSRecord, error) {
	in := out.Requested
	var raw *dns.RecordResponse
	var err error
	var response *http.Response
	if out.Operation == "create" {
		params := dns.RecordNewParams{ZoneID: cf.F(out.ZoneID)}
		if in.Type == "A" {
			params.Body = dns.ARecordParam{Name: cf.F(out.FQDN), Type: cf.F(dns.ARecordTypeA), Content: cf.F(in.Content), TTL: cf.F(dns.TTL(*in.TTL)), Proxied: cf.F(in.Proxied)}
		} else {
			params.Body = dns.AAAARecordParam{Name: cf.F(out.FQDN), Type: cf.F(dns.AAAARecordTypeAAAA), Content: cf.F(in.Content), TTL: cf.F(dns.TTL(*in.TTL)), Proxied: cf.F(in.Proxied)}
		}
		raw, err = c.records.New(ctx, params, option.WithResponseInto(&response))
	} else {
		body := dns.RecordEditParamsBody{Proxied: cf.F(in.Proxied)}
		if out.Operation == "update" {
			body.Content = cf.F(in.Content)
			body.TTL = cf.F(dns.TTL(*in.TTL))
		}
		raw, err = c.records.Edit(ctx, in.RecordID, dns.RecordEditParams{ZoneID: cf.F(out.ZoneID), Body: body}, option.WithResponseInto(&response))
	}
	if err != nil {
		return nil, dnsError(err, response)
	}
	r, err := recordView(raw)
	if err != nil {
		return nil, dnsError(err, response)
	}
	return r, nil
}
