// Explicit test-resource cleanup, not a product DNS-delete feature. Run only
// after PM has authorized the fixed hostname's real window and exact own IDs.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	cf "github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/dns"
	"github.com/cloudflare/cloudflare-go/v6/option"
)

func main() {
	tokenFile := flag.String("token-file", "", "restricted token file")
	idsFile := flag.String("own-ids-file", "", "own-record-ids.json from this exact run")
	zone := flag.String("zone", "243ef87eab295c54686e4682ac2e1639", "authorized zone")
	flag.Parse()
	raw, err := os.ReadFile(*idsFile)
	if err != nil {
		fail("own IDs unavailable")
	}
	var ids []string
	if json.Unmarshal(raw, &ids) != nil || len(ids) > 3 || len(ids) == 0 {
		fail("require one to three exact own IDs")
	}
	token, err := os.ReadFile(*tokenFile)
	if err != nil {
		fail("token file unavailable")
	}
	svc := dns.NewRecordService(option.WithEnvironmentProduction(), option.WithAPIToken(strings.TrimSuffix(string(token), "\n")), option.WithMaxRetries(0))
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	// Check all exact targets before the first cleanup write. Provenance is the
	// run's saved creation receipt; cloud identity must still match that target.
	for _, id := range ids {
		r, e := svc.Get(ctx, id, dns.RecordGetParams{ZoneID: cf.F(*zone)})
		if e != nil || r == nil || r.ID != id || r.Name != "worker-dns-2192.frt.cc.cd" || (r.Type != "A" && r.Type != "AAAA") {
			fail("cleanup target mismatch; zero remaining writes")
		}
	}
	for _, id := range ids {
		r, e := svc.Delete(ctx, id, dns.RecordDeleteParams{ZoneID: cf.F(*zone)})
		if e != nil || r == nil || r.ID != id {
			fail("cleanup result unknown/failed; preserve already recorded receipts, do not replay")
		}
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"deleted_own_id": id})
	}
}
func fail(message string) { fmt.Fprintln(os.Stderr, message); os.Exit(1) }
