package transport

import "strings"

const (
	CodeInvalidXHTTPField       = "transport.xhttp_field_invalid"
	CodeInvalidXHTTPRange       = "transport.xhttp_range_invalid"
	CodeInvalidXHTTPCombination = "transport.xhttp_combination_invalid"
)

func validateXHTTPFields(settings XHTTPSettings, findings *[]Validation) {
	add := func(code, field string) {
		*findings = append(*findings, Validation{Code: code, Path: "config.xhttp." + field})
	}
	if settings.Headers != nil {
		for key := range *settings.Headers {
			if strings.EqualFold(key, "host") {
				add(CodeInvalidXHTTPField, "headers")
				break
			}
		}
	}
	for _, field := range []struct {
		name    string
		value   *string
		allowed []string
	}{
		{"xPaddingPlacement", settings.XPaddingPlacement, []string{"", "cookie", "header", "query", "queryInHeader"}},
		{"xPaddingMethod", settings.XPaddingMethod, []string{"", "repeat-x", "tokenish"}},
		{"sessionIDPlacement", settings.SessionIDPlacement, []string{"", "path", "cookie", "header", "query"}},
		{"seqPlacement", settings.SeqPlacement, []string{"", "path", "cookie", "header", "query"}},
		{"uplinkDataPlacement", settings.UplinkDataPlacement, []string{"", "auto", "body", "cookie", "header"}},
	} {
		if field.value == nil {
			continue
		}
		valid := false
		for _, allowed := range field.allowed {
			if *field.value == allowed {
				valid = true
				break
			}
		}
		if !valid {
			add(CodeInvalidXHTTPField, field.name)
		}
	}
	if settings.UplinkDataPlacement != nil && (*settings.UplinkDataPlacement == "cookie" || *settings.UplinkDataPlacement == "header") && settings.Mode != "packet-up" {
		add(CodeInvalidXHTTPCombination, "uplinkDataPlacement")
	}
	if settings.UplinkHTTPMethod != nil && strings.EqualFold(*settings.UplinkHTTPMethod, "GET") && settings.Mode != "packet-up" {
		add(CodeInvalidXHTTPCombination, "uplinkHTTPMethod")
	}
	for _, field := range []struct {
		name  string
		value *XHTTPRange
	}{
		{"xPaddingBytes", settings.XPaddingBytes},
		{"sessionIDLength", settings.SessionIDLength},
		{"uplinkChunkSize", settings.UplinkChunkSize},
		{"scMaxEachPostBytes", settings.ScMaxEachPostBytes},
		{"scMinPostsIntervalMs", settings.ScMinPostsIntervalMs},
		{"scStreamUpServerSecs", settings.ScStreamUpServerSecs},
	} {
		if field.value == nil {
			continue
		}
		from, to, err := field.value.bounds()
		if err != nil {
			add(CodeInvalidXHTTPRange, field.name)
			continue
		}
		if field.name == "xPaddingBytes" && (from != 0 || to != 0) && (from <= 0 || to <= 0) {
			add(CodeInvalidXHTTPField, field.name)
		}
	}
	if settings.ServerMaxHeaderBytes != nil && *settings.ServerMaxHeaderBytes < 0 {
		add(CodeInvalidXHTTPField, "serverMaxHeaderBytes")
	}
	if settings.SessionIDTable != nil && *settings.SessionIDTable != "" {
		table := *settings.SessionIDTable
		for i := range table {
			if table[i] >= 0x80 {
				add(CodeInvalidXHTTPField, "sessionIDTable")
				break
			}
		}
		size := len(table)
		switch table {
		case "ALPHABET", "alphabet":
			size = 26
		case "Alphabet":
			size = 52
		case "BASE36", "base36":
			size = 36
		case "Base62":
			size = 62
		case "HEX", "hex":
			size = 16
		case "number":
			size = 10
		}
		var from, to int32
		var err error
		if settings.SessionIDLength != nil {
			from, to, err = settings.SessionIDLength.bounds()
		}
		if err == nil {
			if from <= 0 {
				add(CodeInvalidXHTTPField, "sessionIDLength")
			} else if !xhttpSessionRoomEnough(size, from, to) {
				add(CodeInvalidXHTTPCombination, "sessionIDTable")
			}
		}
	}
}

// Compare sum(size^k, k=from..to) with 2^31. For size>=2, the
// threshold is reached by exponent 31, so at most 31 iterations are needed.
func xhttpSessionRoomEnough(size int, from, to int32) bool {
	const required uint64 = 1 << 31
	if size <= 1 {
		return int64(to)-int64(from)+1 >= int64(required)
	}
	if from >= 31 {
		return true
	}
	multiply := func(value uint64) uint64 {
		if uint64(size) >= (required+value-1)/value {
			return required
		}
		return value * uint64(size)
	}
	term := uint64(1)
	for k := int32(0); k < from; k++ {
		term = multiply(term)
	}
	sum := uint64(0)
	for k := from; k <= to && k <= 31; k++ {
		sum += term
		if sum >= required {
			return true
		}
		term = multiply(term)
	}
	return false
}
