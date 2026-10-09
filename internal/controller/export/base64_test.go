package export_test

import (
	"encoding/base64"
	"reflect"
	"strings"
	"testing"

	ex "github.com/wcyws/xui/internal/controller/export"
)

func TestBase64PreservesCompleteRawListRowsAndFailure(t *testing.T) {
	e := transportEndpoint(t, "raw", `"rawSettings":{}`)
	other := e
	other.Row.Label = "second %41+ 用户"
	endpoints := []ex.PreparedEndpoint{e, other}
	raw, err := ex.ExportRawLinks(endpoints)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := ex.ExportBase64(endpoints)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.Strict().DecodeString(encoded.Artifact.Content)
	if err != nil || string(decoded) != raw.Artifact.Content || !reflect.DeepEqual(encoded.Rows, raw.Rows) || encoded.Artifact.Filename != "xui-subscription-base64.txt" || encoded.Artifact.MediaType != raw.Artifact.MediaType || strings.ContainsAny(encoded.Artifact.Content, "\r\n") || !strings.HasSuffix(string(decoded), "\n") {
		t.Fatal(encoded, err)
	}
	for _, status := range []string{"blocked", "unsupported"} {
		other.Row.Status = status
		got, err := ex.ExportBase64([]ex.PreparedEndpoint{e, other})
		if err != nil || got.Artifact != nil || len(got.Rows) != 2 || got.Rows[1].Status != status || got.Rows[1].URI != nil {
			t.Fatal(got, err)
		}
	}
	// The second renderer's mandatory error discards the earlier successful row.
	other.Row.Status = "exportable"
	other.Selection.TLS.PinSHA256 = "invalid"
	got, err := ex.ExportBase64([]ex.PreparedEndpoint{e, other})
	if err == nil || !reflect.DeepEqual(got, ex.ExportResult{}) {
		t.Fatal(got, err)
	}
}
