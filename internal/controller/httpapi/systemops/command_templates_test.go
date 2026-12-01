package systemops

import (
	"strings"
	"testing"
)

func TestCommandTemplateStrictBody(t *testing.T) {
	valid := `{"template_version":"2","params":{"url":"https://example.test/a","username":" user ","password":" private \"value "}}`
	version, params, err := decodeTemplateBody([]byte(valid), "https-basic-status")
	if err != nil || version != "2" || params["username"] != " user " {
		t.Fatal("valid input", err)
	}
	old := strings.Replace(valid, `"template_version":"2"`, `"template_version":"1"`, 1)
	if _, _, err := decodeTemplateBody([]byte(old), "https-basic-status"); err == nil {
		t.Fatal("accepted an HTTPS v1 request")
	}
	for _, raw := range []string{
		`{"template_version":"2","params":{"unit":"a.service","lines":"1"}}`,
		`{"template_version":"1","template_version":"1","params":{"unit":"a.service","lines":"1"}}`,
		`{"template_version":"1","params":{"unit":"a.service","lines":1}}`,
		`{"template_version":"1","params":{"unit":"a.service","lines":null}}`,
		`{"template_version":"1","params":{"unit":"a.service","unit":"b.service","lines":"1"}}`,
		`{"template_version":"1","params":{"unit":"a.service","lines":"1","password":"private"}}`,
		`{"template_version":"1","params":{"unit":"a.service","lines":"1"}} {}`,
	} {
		if _, _, err := decodeTemplateBody([]byte(raw), "journal-unit"); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal("unsafe/accepted error", raw, err)
		}
	}
}
