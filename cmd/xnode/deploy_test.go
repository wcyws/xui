package main

import (
	"bytes"
	"testing"
)

func TestDeployRejectsMissingRequiredFlagsAndExtraOptions(t *testing.T) {
	oldOut, oldErr := stdout, stderr
	defer func() { stdout, stderr = oldOut, oldErr }()
	for _, args := range [][]string{
		{"deploy"}, {"deploy", "apply"},
		{"deploy", "apply", "--json", "--bundle", "relative.json"},
		{"deploy", "apply", "--bundle", "/bundle.json"},
		{"deploy", "apply", "--json", "--bundle", "/bundle.json", "--stage-only"},
	} {
		var out, diagnostic bytes.Buffer
		stdout, stderr = &out, &diagnostic
		if err := run(args); err == nil || out.Len() != 0 {
			t.Fatalf("args=%v error=%v stdout=%q", args, err, out.String())
		}
	}
}
