package ir

import (
	"strconv"
	"strings"
)

// This file holds small unexported helpers shared across the IR pipeline. They
// are intentionally dependency-light (only the standard library) so the package
// stays free of fmt-driven allocations in the hot path and the import surface
// stays minimal.

// sprintf is a minimal formatter sufficient for the IR's path/error messages:
// it supports %s, %d, %q and the literal "%%". Centralizing it avoids importing
// fmt into every IR file and keeps the format verbs we use auditable.
func sprintf(format string, args ...any) string {
	var b strings.Builder
	b.Grow(len(format) + 8*len(args))
	ai := 0
	for i := 0; i < len(format); i++ {
		c := format[i]
		if c != '%' {
			b.WriteByte(c)
			continue
		}
		if i+1 >= len(format) {
			b.WriteByte('%')
			break
		}
		i++
		verb := format[i]
		switch verb {
		case '%':
			b.WriteByte('%')
		case 's':
			if ai < len(args) {
				b.WriteString(toString(args[ai]))
				ai++
			}
		case 'd':
			if ai < len(args) {
				b.WriteString(strconv.FormatInt(toInt64(args[ai]), 10))
				ai++
			}
		case 'q':
			if ai < len(args) {
				b.WriteString(strconv.Quote(toString(args[ai])))
				ai++
			}
		default:
			b.WriteByte('%')
			b.WriteByte(verb)
		}
	}
	return b.String()
}

// toString reduces an arbitrary argument to its string form for sprintf.
func toString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case []byte:
		return string(x)
	case bool:
		return strconv.FormatBool(x)
	case int:
		return strconv.FormatInt(int64(x), 10)
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint:
		return strconv.FormatUint(uint64(x), 10)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case uintptr:
		return strconv.FormatUint(uint64(x), 10)
	case error:
		if x == nil {
			return ""
		}
		return x.Error()
	case fmtStringer:
		return x.String()
	default:
		return ""
	}
}

// toInt64 reduces an arbitrary argument to int64 for sprintf("%d").
func toInt64(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int8:
		return int64(x)
	case int16:
		return int64(x)
	case int32:
		return int64(x)
	case int64:
		return x
	case uint:
		return int64(x)
	case uint8:
		return int64(x)
	case uint16:
		return int64(x)
	case uint32:
		return int64(x)
	case uint64:
		return int64(x)
	case uintptr:
		return int64(x)
	case bool:
		if x {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// fmtStringer is the subset of fmt.Stringer this package needs; it is
// unexported to avoid importing fmt. It is satisfied by any type with a
// String() string method.
type fmtStringer interface {
	String() string
}

// cloneInboundConfig returns a deep copy of src: its reference slices and
// ProtocolConfig bytes are cloned, and UIOnlyFields is dropped (callers that
// need it should copy it themselves). Used so the resolved/normalized outputs
// never alias the caller's buffers.
func cloneInboundConfig(src *InboundConfig) InboundConfig {
	cp := *src
	if len(src.ClientRefs) > 0 {
		cp.ClientRefs = make([]ClientRef, len(src.ClientRefs))
		copy(cp.ClientRefs, src.ClientRefs)
	} else {
		cp.ClientRefs = nil
	}
	if len(src.ProfileRefs) > 0 {
		cp.ProfileRefs = make([]ProfileRef, len(src.ProfileRefs))
		copy(cp.ProfileRefs, src.ProfileRefs)
	} else {
		cp.ProfileRefs = nil
	}
	cp.ProtocolConfig = cloneRawMessage(src.ProtocolConfig)
	cp.UIOnlyFields = nil
	return cp
}

// cloneOutboundConfig returns a deep copy of src (ProtocolConfig bytes cloned,
// UIOnlyFields dropped).
func cloneOutboundConfig(src *OutboundConfig) OutboundConfig {
	cp := *src
	cp.ProtocolConfig = cloneRawMessage(src.ProtocolConfig)
	cp.UIOnlyFields = nil
	return cp
}

// cloneGlobalClient returns a deep copy of src (Identity bytes cloned).
func cloneGlobalClient(src *GlobalClient) GlobalClient {
	cp := *src
	cp.Identity = cloneRawMessage(src.Identity)
	return cp
}

// cloneProfile returns a deep copy of src while preserving Config as opaque
// bytes. The IR never interprets or rewrites profile payloads.
func cloneProfile(src *Profile) Profile {
	cp := *src
	cp.Config = cloneRawMessage(src.Config)
	return cp
}
