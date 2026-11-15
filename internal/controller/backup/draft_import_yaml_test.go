package backup_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/drafts"
)

func draftYAMLComparable(t *testing.T, d drafts.Draft) any {
	t.Helper()
	body, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestReadDraftYAMLCompleteF05TypedAndRaw(t *testing.T) {
	// Independent ordinary JSON, not normal input/expected or compiler output.
	const literal = `{"node_id":"yaml-reader-source","draft_version":9007199254741537,"created_at":"2020-08-09T10:11:12Z","updated_at":"2021-09-10T11:12:13Z","last_applied_revision":"reader-source-history","document":{"schema_version":"xui-draft/v1","unknown_document":{"ignored":true},"inbounds":[{"id":"reader-z","tag":"reader-z","protocol":"vless","listen":"::1","port":2147483000,"profile_refs":[{"profile_id":"not-resolved-by-import"}],"default_outbound_id":"reader-out","traffic_policy_ref":"read-only-ref","protocol_config":{"n":888888888888888888888888888888888888888888,"fraction":0.987654321098765432109876543210987654321,"same":1,"same":2},"ui_only_fields":{"quoted_bool":"true","quoted_number":"001"},"transport":{"Kind":"xhttp","Raw":{"AcceptProxyProtocol":false,"Header":{"Type":"http","Request":{"Version":"1.1","Path":[],"Headers":{"x":["a","b"]}},"Response":{"Status":"200","Reason":"reader"}}},"XHTTP":{"Mode":"auto","XPaddingBytes":-2147483648,"SessionIDLength":"-2147483648-2147483647","ScMaxBufferedPosts":9223372036854775807,"ServerMaxHeaderBytes":2147483647,"NoSSEHeader":false},"WS":{"HeartbeatPeriod":4294967295},"GRPC":{"IdleTimeout":-2147483648},"Hysteria":{"Version":4294967295,"Masquerade":{"Type":"string","StatusCode":2147483647,"RewriteHost":false}}},"security":{"Kind":"tls","TLS":{"ServerName":"reader.invalid","ALPN":["h2"],"Certificates":[{"certificateFile":"reader.pem","keyFile":"reader.key","ocspStapling":18446744073709551615,"oneTimeLoading":true}]},"Reality":{"ShortIDs":["01"]}},"sockopt":{"mark":-2147483648,"tcpFastOpen":3.5,"happyEyeballs":{"tryDelayMs":18446744073709551615,"interleave":4294967295,"maxConcurrentTry":4294967295}},"final_mask":{"tcp":[{"type":"reader","settings":{"n":888888888888888888888888888888888888888888,"decimal":8.900}},{"type":"nil","settings":null}],"udp":[],"quicParams":{"initStreamReceiveWindow":18446744073709551615,"maxIdleTimeout":-9223372036854775808,"maxIncomingStreams":9223372036854775807,"brutalUp":"17mbps","udpHop":{"ports":{"range":[{"from":4294967295,"to":4294967295}]},"interval":{"from":-2147483648,"to":2147483647}}}},"xmux":{"hKeepAlivePeriod":9223372036854775807}}],"outbounds":[{"id":"reader-out","tag":"reader-out","protocol":"freedom","protocol_config":{"n":888888888888888888888888888888888888888888},"freedom":{"user_level":4294967295,"fragment":{"packets":"reader","length":{"from":-2147483648,"to":2147483647}},"final_rules":[{"action":"reader","port":[{"from":4294967295,"to":4294967295}]}]},"vless":{"id":"unused-upstream","level":4294967295,"download_settings":{"address":"reader-download.invalid","port":7443,"transport":{"Kind":"xhttp","XHTTP":{"ScMaxBufferedPosts":9223372036854775807,"ScMinPostsIntervalMs":"3-9"}},"security":{"Kind":"tls","TLS":{"Certificates":[{"ocspStapling":18446744073709551615}]}},"sockopt":{"mark":2147483647},"final_mask":{"tcp":[]},"xmux":{"hKeepAlivePeriod":-9223372036854775808}}},"hysteria2":{"version":2,"address":"reader-hy2.invalid","port":7444},"wireguard":{"private_key":"ordinary-test-only","addresses":["10.0.0.14/32"],"reserved":"AAH/","mtu":2147483647},"socks":{"address":"reader-socks.invalid","port":1080,"user_level":4294967295},"http":{"address":"reader-http.invalid","port":8080,"user_level":4294967295},"blackhole":{"response":{"type":"http"}},"mux":{"concurrency":32767,"xudpConcurrency":-32768},"xmux":{"hKeepAlivePeriod":-9223372036854775808}}],"core":{"core_type":"reader-uncompiled","target_version":"no-business-validation","api_address":"reader"},"raw_patch":{"present":false,"value":{"n":888888888888888888888888888888888888888888,"decimal":0.987654321098765432109876543210987654321,"huge":1e4000,"tiny":1e-4000,"fraction":8.900,"exp":1e+7,"quoted_number":"001","quoted_bool":"false","quoted_null":"null","quoted_date":"2024-08-09","unicode":"reader\u0085🌳\nline","empty_object":{},"empty_array":[]}}}}`
	var source drafts.Draft
	if err := json.Unmarshal([]byte(literal), &source); err != nil {
		t.Fatal(err)
	}
	service := backup.NewDraftExportService(exportTx{run: func(c context.Context, f func(*sql.Tx) error) error { return f(nil) }}, exportReader{read: func(context.Context, *sql.Tx, string) (drafts.Draft, error) { return source, nil }})
	for _, lists := range []struct{ in, out, present bool }{{false, false, false}, {true, false, false}, {false, true, true}, {true, true, true}} {
		input := source
		if lists.in {
			input.Document.Inbounds = nil
		}
		if lists.out {
			input.Document.Outbounds = nil
		}
		input.Document.RawPatch.Present = lists.present
		if lists.present {
			input.Document.RawPatch.Value = json.RawMessage("null")
		}
		original := source
		source = input
		body, err := service.ExportNodeDraftYAML(context.Background(), input.NodeID)
		source = original
		if err != nil {
			t.Fatal(err)
		}
		got, err := backup.ReadDraftYAML(bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(draftYAMLComparable(t, got), draftYAMLComparable(t, input)) {
			t.Fatal("complete F05 Draft changed typed/raw values or list/null/presence")
		}
	}
}

func TestReadDraftYAMLNativeContainersAndNumbers(t *testing.T) {
	const body = `node_id: native-reader
draft_version: +0x20000000000001
created_at: 2020-08-09T10:11:12Z
document:
  schema_version: xui-draft/v1
  inbounds: null
  outbounds: []
  core: {core_type: xray}
  raw_patch:
    present: false
    value:
      base: &base {octal: 0o17, binary: 0b101, hex: 0x1_f, old_octal: 077, keep: first}
      merged: {<<: [*base, {keep: second, extra: 7}], keep: explicit}
      list: [*base, *base]
      positive: +1_234
      fraction: .25
      trailing: 2.
      negative: -.75
      exponent: +01.230e+02
      quoted: ['true', 'null', '2024-08-09', '001']
      yes: yes
      empty: ~
      bool: TRUE
      literal: |
        first
        second
`
	got, err := backup.ReadDraftYAML(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 9007199254740993 || got.Document.Inbounds != nil || got.Document.Outbounds == nil || got.Document.RawPatch.Present {
		t.Fatal("native metadata/list/presence changed")
	}
	var value map[string]any
	decoder := json.NewDecoder(bytes.NewReader(got.Document.RawPatch.Value))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"positive": "1234", "fraction": "0.25", "trailing": "2.0", "negative": "-0.75", "exponent": "1.230e+02"} {
		if value[key] != json.Number(want) {
			t.Fatalf("%s=%v want exact %s", key, value[key], want)
		}
	}
	base := map[string]any{"octal": json.Number("15"), "binary": json.Number("5"), "hex": json.Number("31"), "old_octal": json.Number("63"), "keep": "first"}
	merged := map[string]any{"octal": json.Number("15"), "binary": json.Number("5"), "hex": json.Number("31"), "old_octal": json.Number("63"), "keep": "explicit", "extra": json.Number("7")}
	if !reflect.DeepEqual(value["base"], base) || !reflect.DeepEqual(value["merged"], merged) || !reflect.DeepEqual(value["list"], []any{base, base}) || value["yes"] != "yes" || value["empty"] != nil || value["bool"] != true || value["literal"] != "first\nsecond\n" || !reflect.DeepEqual(value["quoted"], []any{"true", "null", "2024-08-09", "001"}) {
		t.Fatal("mature merge/alias/scalar semantics changed")
	}
}

type draftYAMLReadFailure struct{ cause error }

func (r draftYAMLReadFailure) Read([]byte) (int, error) { return 0, r.cause }

func TestReadDraftYAMLRejectsUnreadableAndKeepsCause(t *testing.T) {
	for _, body := range []string{"", "# only comments\n", "---\n...\n", "node_id: [", "node_id: first\nnode_id: second", "{}\n---\n{}", "{}\n---", "[1]", "draft_version: wrong", "created_at: 2024-08-09", "document: {inbounds: false}", "document: {raw_patch: {value: .inf}}", "document: {raw_patch: {value: .nan}}", "document: {raw_patch: {value: &loop [*loop]}}", "document: {raw_patch: {value: &loop {next: *loop}}}", "document: {raw_patch: {value: {<<: 7}}}", "document: {raw_patch: {value: {? [a,b]: c}}}"} {
		t.Run(body, func(t *testing.T) {
			got, err := backup.ReadDraftYAML(strings.NewReader(body))
			if err == nil || !reflect.DeepEqual(got, drafts.Draft{}) {
				t.Fatalf("nonzero/no error for %q: %v", body, err)
			}
		})
	}
	cause := errors.New("original body I/O failure")
	if _, err := backup.ReadDraftYAML(draftYAMLReadFailure{cause}); !errors.Is(err, cause) {
		t.Fatal("reader cause lost")
	}
	_, err := backup.ReadDraftYAML(strings.NewReader("draft_version: wrong"))
	var typed *json.UnmarshalTypeError
	if !errors.As(err, &typed) {
		t.Fatal("original JSON typed cause lost")
	}
}
