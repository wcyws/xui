// Command reproduce generates the ZSB-R06 final Xray JSON example corpus from
// the real public API of the accepted compiler source commit f5b411fcaac6a
// (xraymodel.BuildNodeIR + compiler.CompileNode). Inspectable evidence only,
// never a production provider, consumer, or test matrix. Run inside an isolated
// checkout of that commit with this directory copied under
// zcode_docs/artifacts/ZSB-R06 (artifacts are written next to this file):
//
//	ZSB_R06_XRAY=/path/to/xray go run ./zcode_docs/artifacts/ZSB-R06
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	sourceCommit = "f5b411fcaac6a773c5fb7c35385f4c8d9bdacb20"
	clientID     = "compile-client"
	clientEmail  = "compile-client@example.test"
	vlessUUID    = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	hy2Auth      = "compile-hy2-auth"
	coreType     = "xray"
	targetVer    = "26.7.28"
	apiAddress   = "127.0.0.1:10085"
)

// logTimestamp matches both Core log prefixes, "2006/01/02 15:04:05.000000"
// and "[2006/01/02 15:04:05]", so recorded output stays run-to-run identical.
var logTimestamp = regexp.MustCompile(`^(?:\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}(?:\.\d+)?|\[\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}\])\s*`)

func fatalIf(err error, what string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "ZSB-R06 reproduce: %s: %v\n", what, err)
		os.Exit(1)
	}
}

// fixture mirrors compileNodeFixtureWithTLS(_, false) from compile_node_test.go
// at sourceCommit: same member set, non-default typed fields, synthetic values.
// The HY2 TLS arm is the fixture's empty test sample; allowInsecure stays false.
func fixture(hy2AuthValue string) (xraymodel.NodeBuildInput, []compiler.ClientStatIdentity) {
	draft := ir.NodeDraft{
		NodeID: "compile-node", SchemaVersion: ir.SchemaVersionV1,
		Inbounds: []ir.InboundConfig{
			{ID: "compile-vless", Tag: "compile-vless", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 11001,
				ClientRefs: []ir.ClientRef{{ClientID: clientID, Email: "display-vless"}}, DefaultOutboundID: "compile-direct",
				ProtocolConfig: json.RawMessage(`{"decryption":"none"}`)},
			{ID: "compile-hy2", Tag: "compile-hy2", Protocol: ir.ProtocolHysteria2, Listen: "127.0.0.1", Port: 11002,
				ClientRefs: []ir.ClientRef{{ClientID: clientID, Email: "display-hy2"}}, DefaultOutboundID: "compile-direct",
				ProtocolConfig: json.RawMessage(`{"version":2}`)},
		},
		Outbounds: []ir.OutboundConfig{{ID: "compile-direct", Tag: "compile-direct", Protocol: ir.ProtocolFreedom}},
	}
	vlessCarrier := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{InboundConfig: draft.Inbounds[0], Clients: []ir.GlobalClient{
			{ID: clientID, Name: "vless client", Identity: json.RawMessage(`{"uuid":"` + vlessUUID + `"}`)}}},
		Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		Security:  security.SecurityConfig{Kind: security.KindNone}}
	hy2Carrier := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{InboundConfig: draft.Inbounds[1], Clients: []ir.GlobalClient{
			{ID: clientID, Name: "hysteria client", Identity: json.RawMessage(`{"hy2_auth":"` + hy2AuthValue + `"}`)}}},
		Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60}},
		Security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}}}
	directCarrier := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: draft.Outbounds[0]},
		Freedom:          outbound.FreedomConfig{DomainStrategy: "UseIPv4"}}
	return xraymodel.NodeBuildInput{Draft: draft, Inbounds: []inbound.ResolvedInbound{vlessCarrier, hy2Carrier},
		Outbounds: []outbound.ResolvedOutbound{directCarrier},
	}, []compiler.ClientStatIdentity{{ClientID: clientID, XrayUserStatIdentity: clientEmail}}
}

func compileVariant(node xraymodel.NodeIR, ids []compiler.ClientStatIdentity, patched bool, rawPatch any) compiler.CompiledNode {
	got, err := compiler.CompileNode(compiler.CompileInput{Node: node, ClientStatIdentities: ids, CoreType: coreType,
		TargetVersion: targetVer, APIAddress: apiAddress, RawPatchPresent: patched, RawPatch: rawPatch})
	fatalIf(err, "compiler.CompileNode")
	return got
}

// resolvePointer resolves one RFC 6901 JSON pointer against a decoded tree.
func resolvePointer(root any, pointer string) (any, error) {
	if pointer == "" {
		return root, nil
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, fmt.Errorf("pointer %q is not rooted", pointer)
	}
	current := root
	for _, token := range strings.Split(pointer[1:], "/") {
		token = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		switch node := current.(type) {
		case map[string]any:
			value, exists := node[token]
			if !exists {
				return nil, fmt.Errorf("token %q is missing", token)
			}
			current = value
		case []any:
			index, err := strconv.Atoi(token)
			if err != nil || index < 0 || index >= len(node) {
				return nil, fmt.Errorf("index token %q is out of range", token)
			}
			current = node[index]
		default:
			return nil, fmt.Errorf("token %q cannot descend into %T", token, current)
		}
	}
	return current, nil
}

func mapAt(root any, pointer string) (map[string]any, bool) {
	value, err := resolvePointer(root, pointer)
	object, ok := value.(map[string]any)
	return object, err == nil && ok
}

func decodeFinal(raw []byte) any {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var root any
	fatalIf(decoder.Decode(&root), "decode final JSON")
	return root
}

// stripLogTimestamps removes Core log timestamps so receipts stay stable.
func stripLogTimestamps(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	for i, line := range lines {
		lines[i] = logTimestamp.ReplaceAllString(strings.TrimSpace(line), "")
	}
	return strings.Join(lines, "\n")
}

// inboundClient returns the single final client object of the inbound at pointer.
func inboundClient(root any, pointer string) map[string]any {
	object, _ := mapAt(root, pointer)
	settings, _ := object["settings"].(map[string]any)
	clients, _ := settings["clients"].([]any)
	if len(clients) != 1 {
		return nil
	}
	client, _ := clients[0].(map[string]any)
	return client
}

func writeArtifact(path string, value any) {
	raw, isBytes := value.([]byte)
	if !isBytes {
		var err error
		if raw, err = json.MarshalIndent(value, "", "  "); err != nil {
			fatalIf(err, "marshal "+path)
		}
	}
	fatalIf(os.WriteFile(path, append(append([]byte(nil), raw...), '\n'), 0o644), "write "+path)
}

// verifyVariant reparses every returned trace pointer into the final JSON,
// checks protocol projection and ports, and confirms the returned identity
// maps equal the actual selected member set while excluding the internal API
// object and raw-only objects.
func verifyVariant(name string, got compiler.CompiledNode) map[string]any {
	root := decodeFinal(got.JSON)
	problems := []string{}
	expect := func(cond bool, format string, args ...any) {
		if !cond {
			problems = append(problems, fmt.Sprintf(format, args...))
		}
	}
	resolved := 0
	for kind, objects := range got.Trace {
		for id, paths := range objects {
			for _, pointer := range paths {
				if value, err := resolvePointer(root, pointer); err == nil && value != nil {
					resolved++
				} else {
					expect(false, "%s: trace %s/%s pointer %q: %v", name, kind, id, pointer, err)
				}
			}
		}
	}
	for inboundID, want := range map[string][3]string{ // id -> protocol, port, credential
		"compile-vless": {"vless", "11001", vlessUUID}, "compile-hy2": {"hysteria", "11002", hy2Auth},
	} {
		paths := got.Trace["inbound"][inboundID]
		if len(paths) != 1 {
			expect(false, "%s: inbound %s pointers = %v", name, inboundID, paths)
			continue
		}
		object, ok := mapAt(root, paths[0])
		credField := "auth"
		if inboundID == "compile-vless" {
			credField = "id"
		}
		if !ok {
			expect(false, "%s: inbound %s object at %s", name, inboundID, paths[0])
			continue
		}
		port, _ := object["port"].(json.Number)
		expect(object["tag"] == inboundID && object["protocol"] == want[0] && port.String() == want[1],
			"%s: inbound %s final identity = %v", name, inboundID, object)
		if client := inboundClient(root, paths[0]); client != nil {
			expect(client["email"] == clientEmail && client[credField] == want[2],
				"%s: inbound %s client = %#v", name, inboundID, client)
		} else {
			expect(false, "%s: inbound %s clients invalid", name, inboundID)
		}
	}
	expect(len(got.Trace["client"][clientID]) == 2, "%s: client trace = %v", name, got.Trace["client"])
	expect(reflect.DeepEqual(got.ClientIdentities, []compiler.ClientIdentity{{ClientID: clientID, CoreEmail: clientEmail}}),
		"%s: ClientIdentities = %#v", name, got.ClientIdentities)
	for _, binding := range got.InboundBindings {
		expect(binding.Tag != "xui-api", "%s: internal API inbound leaked into InboundBindings", name)
		expect(reflect.DeepEqual(binding.ClientIDs, []string{clientID}),
			"%s: binding %s members = %v", name, binding.InboundID, binding.ClientIDs)
		if paths := got.Trace["inbound"][binding.InboundID]; len(paths) == 1 {
			if object, ok := mapAt(root, paths[0]); ok {
				expect(object["tag"] == binding.Tag && object["protocol"] == binding.Protocol,
					"%s: binding %s mismatch at %s", name, binding.InboundID, paths[0])
				if client := inboundClient(root, paths[0]); client != nil {
					expect(client["email"] == clientEmail,
						"%s: binding %s member email = %v", name, binding.InboundID, client["email"])
				}
			}
		}
	}
	expect(reflect.DeepEqual(got.OutboundIdentities, []compiler.OutboundIdentity{
		{OutboundID: "compile-direct", Tag: "compile-direct", Protocol: "freedom"},
	}), "%s: OutboundIdentities = %#v", name, got.OutboundIdentities)
	if paths := got.Trace["outbound"]["compile-direct"]; len(paths) == 1 {
		object, _ := mapAt(root, paths[0])
		expect(object != nil && object["tag"] == "compile-direct" && object["protocol"] == "freedom",
			"%s: outbound object at %s", name, paths[0])
	}
	rootMap, _ := root.(map[string]any)
	apiFragment, _ := rootMap["api"].(map[string]any)
	expect(apiFragment != nil && apiFragment["tag"] == "xui-api", "%s: api fragment = %#v", name, rootMap["api"])
	inbounds, _ := rootMap["inbounds"].([]any)
	firstInbound, _ := inbounds[0].(map[string]any)
	expect(len(inbounds) > 0 && firstInbound["tag"] == "xui-api",
		"%s: first final inbound is not the reserved API inbound: %#v", name, inbounds)
	routing, _ := rootMap["routing"].(map[string]any)
	rules, _ := routing["rules"].([]any)
	firstRule, _ := rules[0].(map[string]any)
	firstTags, _ := firstRule["inboundTag"].([]any)
	expect(len(rules) > 0 && len(firstTags) == 1 && firstTags[0] == "xui-api" && firstRule["outboundTag"] == "xui-api",
		"%s: first routing rule = %#v", name, firstRule)
	return map[string]any{"pass": len(problems) == 0, "resolvedTracePointers": resolved, "problems": problems}
}

func main() {
	xrayBinary := os.Getenv("ZSB_R06_XRAY")
	if xrayBinary == "" {
		fmt.Fprintln(os.Stderr, "ZSB-R06 reproduce: ZSB_R06_XRAY is not set; point it at the pinned Xray v26.7.28 binary")
		os.Exit(1)
	}
	_, thisFile, _, ok := runtime.Caller(0)
	outDir := "."
	if ok {
		outDir = filepath.Dir(thisFile)
	}
	// 1. Capture the explicit input, then run the real public API chain.
	buildInput, identities := fixture(hy2Auth)
	writeArtifact(filepath.Join(outDir, "input.json"), map[string]any{"sourceCommit": sourceCommit,
		"nodeBuildInput": buildInput, "clientStatIdentities": identities, "coreType": coreType,
		"targetVersion": targetVer, "apiAddress": apiAddress})
	node, err := xraymodel.BuildNodeIR(buildInput)
	fatalIf(err, "xraymodel.BuildNodeIR")
	// 2-4. Unpatched and legally patched compiles through CompileNode.
	unpatched := compileVariant(node, identities, false, nil)
	writeArtifact(filepath.Join(outDir, "unpatched.json"), unpatched.JSON)
	patch := map[string]any{"log": map[string]any{"loglevel": "warning"}}
	patched := compileVariant(node, identities, true, patch)
	writeArtifact(filepath.Join(outDir, "patched.json"), patched.JSON)
	// 5. Returned identity maps and trace, per variant.
	mapsAndTrace := func(got compiler.CompiledNode) map[string]any {
		return map[string]any{"clientIdentities": got.ClientIdentities, "inboundBindings": got.InboundBindings,
			"outboundIdentities": got.OutboundIdentities, "trace": got.Trace}
	}
	writeArtifact(filepath.Join(outDir, "mappings-and-trace.json"), map[string]any{
		"unpatched": mapsAndTrace(unpatched), "patched": mapsAndTrace(patched)})
	// 6. Determinism: rebuild everything in-process and compare.
	freshInput, freshIDs := fixture(hy2Auth)
	freshNode, err := xraymodel.BuildNodeIR(freshInput)
	fatalIf(err, "determinism BuildNodeIR")
	sameMaps := func(a, b compiler.CompiledNode) bool {
		return reflect.DeepEqual(a.ClientIdentities, b.ClientIdentities) &&
			reflect.DeepEqual(a.InboundBindings, b.InboundBindings) &&
			reflect.DeepEqual(a.OutboundIdentities, b.OutboundIdentities)
	}
	freshUnpatched := compileVariant(freshNode, freshIDs, false, nil)
	freshPatched := compileVariant(freshNode, freshIDs, true, patch)
	determinismPass := bytes.Equal(unpatched.JSON, freshUnpatched.JSON) && bytes.Equal(patched.JSON, freshPatched.JSON) &&
		sameMaps(unpatched, freshUnpatched) && sameMaps(patched, freshPatched) &&
		reflect.DeepEqual(unpatched.Trace, freshUnpatched.Trace) && reflect.DeepEqual(patched.Trace, freshPatched.Trace)
	// 7. Reparse every trace pointer and mapping against the final JSON.
	unpatchedChecks := verifyVariant("unpatched", unpatched)
	patchedChecks := verifyVariant("patched", patched)
	// 8. Negative control: present-but-nil raw patch must fail with zero artifact.
	nilGot, nilErr := compiler.CompileNode(compiler.CompileInput{Node: node, ClientStatIdentities: identities,
		CoreType: coreType, TargetVersion: targetVer, APIAddress: apiAddress, RawPatchPresent: true, RawPatch: nil})
	nilCode, hasNilCode := derr.CodeOf(nilErr)
	nilPatchRejected := nilErr != nil && reflect.DeepEqual(nilGot, compiler.CompiledNode{})
	// 9. Negative control: a rotated HY2 auth must reach the final JSON.
	rotatedAuth := "compile-hy2-rotated-auth"
	rotatedInput, rotatedIDs := fixture(rotatedAuth)
	rotatedNode, err := xraymodel.BuildNodeIR(rotatedInput)
	fatalIf(err, "rotated BuildNodeIR")
	rotated := compileVariant(rotatedNode, rotatedIDs, false, nil)
	rotatedAuthProjected := false
	if paths := rotated.Trace["inbound"]["compile-hy2"]; len(paths) == 1 {
		client := inboundClient(decodeFinal(rotated.JSON), paths[0])
		rotatedAuthProjected = client != nil && client["auth"] == rotatedAuth
	}
	oldAuthGone := !strings.Contains(string(rotated.JSON), hy2Auth)
	// 10. Official pinned Core config test on both generated final JSON files.
	contents, err := os.ReadFile(xrayBinary)
	fatalIf(err, "read ZSB_R06_XRAY binary")
	digest := sha256.Sum256(contents)
	versionOutput, err := exec.Command(xrayBinary, "version").CombinedOutput()
	fatalIf(err, "read xray version")
	versionText := strings.TrimSpace(string(versionOutput))
	versionPinned := strings.Contains(versionText, "26.7.28") && strings.Contains(versionText, "5ca6f4b")
	xrayRuns, statuses := []any{}, map[string]int{}
	for _, name := range []string{"unpatched.json", "patched.json"} {
		path := filepath.Join(outDir, name)
		output, runErr := exec.Command(xrayBinary, "run", "-test", "-c", path).CombinedOutput()
		status := 0
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			status = exitErr.ExitCode()
		} else {
			fatalIf(runErr, "run xray run -test on "+name)
		}
		statuses[name] = status
		xrayRuns = append(xrayRuns, map[string]any{"config": name, "command": fmt.Sprintf("%s run -test -c %s", xrayBinary, path),
			"exitStatus": status, "output": stripLogTimestamps(string(output))})
	}
	// 11. Receipts; only the timestamp may vary between runs.
	receipts := map[string]any{"runTimestamp": time.Now().UTC().Format(time.RFC3339), "sourceCommit": sourceCommit,
		"goVersion":   runtime.Version(),
		"buildNodeIR": map[string]any{"valid": node.Validation.Valid, "findings": node.Validation.Findings, "warnings": node.Warnings},
		"determinism": map[string]any{"pass": determinismPass,
			"description": "second in-process run: identical canonical JSON, identity maps, and trace"},
		"unpatchedChecks": unpatchedChecks, "patchedChecks": patchedChecks,
		"negativeControlNilPatch": map[string]any{"rawPatchPresent": true, "rawPatch": nil, "errorReturned": nilErr != nil,
			"zeroArtifact": reflect.DeepEqual(nilGot, compiler.CompiledNode{}), "errorString": fmt.Sprintf("%v", nilErr),
			"errorCode": string(nilCode), "errorCodePresent": hasNilCode},
		"negativeControlRotatedHy2Auth": map[string]any{"newAuth": rotatedAuth,
			"newAuthProjected": rotatedAuthProjected, "oldAuthGone": oldAuthGone},
		"xray": map[string]any{"binary": xrayBinary, "sha256": hex.EncodeToString(digest[:]), "version": versionText,
			"versionMatchesPin": versionPinned, "runs": xrayRuns}}
	checks := map[string]bool{"buildNodeIRValidationValid": node.Validation.Valid, "determinismPass": determinismPass,
		"unpatchedChecksPass": unpatchedChecks["pass"].(bool), "patchedChecksPass": patchedChecks["pass"].(bool),
		"nilPatchRejected": nilPatchRejected, "nilPatchErrorCodeKnown": hasNilCode, "rotatedAuthProjected": rotatedAuthProjected,
		"oldAuthGone": oldAuthGone, "xrayVersionPinned": versionPinned, "xrayAcceptedUnpatched": statuses["unpatched.json"] == 0,
		"xrayAcceptedPatched": statuses["patched.json"] == 0}
	failed := []string{}
	for name, pass := range checks {
		if !pass {
			failed = append(failed, name)
		}
	}
	receipts["checks"], receipts["allChecksPassed"] = checks, len(failed) == 0
	writeArtifact(filepath.Join(outDir, "receipts.json"), receipts)
	if len(failed) > 0 {
		fmt.Fprintf(os.Stderr, "ZSB-R06 reproduce: failed checks: %s\n", strings.Join(failed, ", "))
		os.Exit(1)
	}
	fmt.Printf("ZSB-R06 reproduce: all checks passed; artifacts written to %s\n", outDir)
}
