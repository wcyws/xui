// Independent official SDK read only; no XUI domain/Task implementation imported.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	cf "github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/dns"
	"github.com/cloudflare/cloudflare-go/v6/option"
	"github.com/cloudflare/cloudflare-go/v6/zones"
)

func main() {
	file := flag.String("token-file", "", "restricted token file")
	zone := flag.String("zone", "", "exact zone ID")
	hostname := flag.String("hostname", "", "fixed hostname paired with actor")
	actor := flag.String("actor", "", "W12-2194 or PM12-2192")
	record := flag.String("record-id", "", "optional exact record ID")
	flag.Parse()
	paired := map[string]string{"W12-2194": "worker-dns-2192.frt.cc.cd", "PM12-2192": "pm-dns-2192.frt.cc.cd"}
	if paired[*actor] == "" || paired[*actor] != *hostname || *zone != "243ef87eab295c54686e4682ac2e1639" {
		fmt.Fprintln(os.Stderr, "require the fixed actor/hostname/zone")
		os.Exit(1)
	}
	token, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "token file unavailable")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	opts := []option.RequestOption{option.WithEnvironmentProduction(), option.WithAPIToken(strings.TrimSuffix(string(token), "\n")), option.WithMaxRetries(0)}
	z, err := zones.NewZoneService(opts...).Get(ctx, zones.ZoneGetParams{ZoneID: cf.F(*zone)})
	if err != nil || z == nil {
		fmt.Fprintln(os.Stderr, "official zone GET failed")
		os.Exit(1)
	}
	svc := dns.NewRecordService(opts...)
	rows := []*dns.RecordResponse{}
	if *record != "" {
		r, e := svc.Get(ctx, *record, dns.RecordGetParams{ZoneID: cf.F(*zone)})
		err = e
		if e == nil {
			rows = append(rows, r)
		}
	} else {
		pager := svc.ListAutoPaging(ctx, dns.RecordListParams{ZoneID: cf.F(*zone), Name: cf.F(dns.RecordListParamsName{Exact: cf.F(*hostname)})}, option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			return next(r.WithContext(ctx))
		}))
		for pager.Next() {
			r := pager.Current()
			rows = append(rows, &r)
		}
		err = pager.Err()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "official record GET failed")
		os.Exit(1)
	}
	projected := []map[string]any{}
	for _, r := range rows {
		if r == nil || r.ID == "" || r.Name != *hostname || r.JSON.TTL.IsNull() || r.JSON.Proxied.IsNull() {
			fmt.Fprintln(os.Stderr, "official record response mismatch")
			os.Exit(1)
		}
		projected = append(projected, map[string]any{"id": r.ID, "name": r.Name, "type": r.Type, "content": r.Content, "ttl": r.TTL, "proxied": r.Proxied, "proxiable": r.Proxiable})
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"zone_id": z.ID, "zone_name": z.Name, "hostname": *hostname, "records": projected, "read_at": time.Now().UTC()})
}
