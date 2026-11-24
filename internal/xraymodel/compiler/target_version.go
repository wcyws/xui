package compiler

import (
	"encoding/json"
	"fmt"
	derr "github.com/wcyws/xui/internal/contracts/errors"
	"sort"
	"strings"
)

const CodeTargetVersionUnsupported derr.Code = "xray.compiler.target_version_unsupported"

// mapTargetVersion checks the final canonical/raw tree before maps and trace.
// The legacy wire is kept for 26.7.28. Registered targets using the current
// wire reject the same removed fields before changing the final config.
func mapTargetVersion(config map[string]any, target string) error {
	if target == "26.7.28" {
		return nil
	}
	fail := func(path, reason string) error {
		return derr.New(CodeTargetVersionUnsupported, "configuration is unsupported by the selected Xray target").WithOp(compileNodeOperation).WithContext("target_version", target, "path", path, "reason", reason)
	}
	var walk func(any, string) error
	walk = func(value any, path string) error {
		switch v := value.(type) {
		case map[string]any:
			if quic, ok := v["quicParams"].(map[string]any); ok {
				if hop, present := quic["udpHop"]; present {
					if meaningfulHop(hop) {
						return fail(path+".quicParams.udpHop", "legacy UDP hop is not consumed by this target")
					}
					delete(quic, "udpHop")
				}
			}
			keys := make([]string, 0, len(v))
			for k := range v {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if err := walk(v[k], path+"."+k); err != nil {
					return err
				}
			}
		case []any:
			for i, child := range v {
				if err := walk(child, fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if outbounds, ok := config["outbounds"].([]any); ok {
		for i, value := range outbounds {
			v, ok := value.(map[string]any)
			if !ok {
				continue
			}
			path := fmt.Sprintf("outbounds[%d]", i)
			if proxy, present := v["proxySettings"]; present && proxy != nil {
				return fail(path+".proxySettings", "legacy outbound proxySettings was removed")
			}
			protocol, _ := v["protocol"].(string)
			if strings.EqualFold(protocol, "freedom") {
				stream, _ := v["streamSettings"].(map[string]any)
				sockopt, _ := stream["sockopt"].(map[string]any)
				if strategy, present := sockopt["addressPortStrategy"]; present && strategy != nil && strategy != "" && !strings.EqualFold(fmt.Sprint(strategy), "none") {
					return fail(path+".streamSettings.sockopt.addressPortStrategy", "freedom requires addressPortStrategy None")
				}
			}
		}
	}
	// Start at each root key to keep public paths without a synthetic prefix.
	keys := make([]string, 0, len(config))
	for k := range config {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := walk(config[k], k); err != nil {
			return err
		}
	}
	return nil
}
func meaningfulHop(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case map[string]any:
		for _, child := range v {
			if meaningfulHop(child) {
				return true
			}
		}
		return false
	case []any:
		for _, child := range v {
			if meaningfulHop(child) {
				return true
			}
		}
		return false
	case string:
		if v == "" {
			return false
		}
		for _, part := range strings.FieldsFunc(v, func(r rune) bool { return r == '-' || r == ',' }) {
			if part != "0" {
				return true
			}
		}
		return false
	case json.Number:
		return v.String() != "0"
	case float64:
		return v != 0
	case bool:
		return v
	default:
		return true
	}
}
