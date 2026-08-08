package ir

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"sort"
	"strconv"
	"strings"
)

// ComputeIRFingerprint (C11-F05) returns a stable SHA-256 over the
// semantically-meaningful fields of a [NodeIR].
//
// Stability contract (the catalog's "相同语义应稳定"):
//
//   - The fingerprint does NOT depend on Go map iteration order: the only map
//     the IR exposes is [InboundConfig.UIOnlyFields], which is dropped by
//     Normalize and never enters the fingerprint. Any future map-typed field is
//     canonicalized (sorted by key) before hashing.
//   - It does NOT depend on the input slice order of unordered sets: inbounds
//     and outbounds are sorted by their stable key before hashing, so two
//     semantically-equivalent IRs built from differently-ordered inputs hash
//     the same. (Ordered slices such as a client list that carries meaning by
//     position would be hashed in order; the current client list is sorted by
//     client ID before hashing, so reordered-but-equal sets match.)
//   - It does NOT depend on incidental formatting differences: numbers are
//     rendered in canonical base-10, and opaque [json.RawMessage] payloads are
//     re-marshalled through a canonical JSON step that sorts object keys, so
//     {"a":1,"b":2} and {"b":2,"a":1} hash the same. Whitespace outside JSON
//     payloads is not part of the canonical form at all.
//   - A genuine semantic change DOES change the fingerprint: any difference in
//     node ID, schema version, inbound/outbound identity, protocol, port, tag,
//     default outbound, traffic-policy ref, client membership, or the canonical
//     form of a protocol payload changes the hash.
//
// The fingerprint is for Diff/cache use only, NOT a security check (per the
// catalog).
func ComputeIRFingerprint(node NodeIR) string {
	h := sha256.New()
	cw := newCanonicalWriter(h)

	// Node-level fields, in a fixed order.
	cw.writeString("schema_version", node.SchemaVersion)
	cw.writeString("node_id", node.NodeID)

	// Inbounds: sorted by stable key, each canonicalized.
	inbounds := make([]ResolvedInbound, len(node.Inbounds))
	copy(inbounds, node.Inbounds)
	sort.SliceStable(inbounds, func(i, j int) bool {
		return resolvedInboundKey(inbounds[i]) < resolvedInboundKey(inbounds[j])
	})
	cw.writeInt("inbounds_len", int64(len(inbounds)))
	for i := range inbounds {
		ib := &inbounds[i]
		cw.writeInt("inbound_idx", int64(i))
		cw.writeString("inbound_id", ib.ID)
		cw.writeString("inbound_tag", ib.Tag)
		cw.writeString("inbound_protocol", string(ib.Protocol))
		cw.writeString("inbound_listen", ib.Listen)
		cw.writeInt("inbound_port", int64(ib.Port))
		cw.writeString("inbound_default_outbound_id", ib.DefaultOutboundID)
		cw.writeString("inbound_resolved_outbound_id", ib.ResolvedOutboundID)
		cw.writeString("inbound_traffic_policy_ref", ib.TrafficPolicyRef)
		// Client membership: sort by ID so set order does not matter.
		clients := make([]GlobalClient, len(ib.Clients))
		copy(clients, ib.Clients)
		sort.SliceStable(clients, func(a, b int) bool {
			return clients[a].ID < clients[b].ID
		})
		cw.writeInt("inbound_clients_len", int64(len(clients)))
		for ci := range clients {
			cw.writeInt("client_idx", int64(ci))
			cw.writeString("client_id", clients[ci].ID)
			// Identity is opaque JSON; canonicalize it so key order / spacing
			// does not affect the fingerprint.
			cw.writeCanonicalJSON("client_identity", clients[ci].Identity)
		}
		// Profile references and resolved profiles are both included so the
		// fingerprint changes when either the declared binding or its effective
		// opaque profile payload changes.
		profileRefs := make([]ProfileRef, len(ib.ProfileRefs))
		copy(profileRefs, ib.ProfileRefs)
		sort.SliceStable(profileRefs, func(a, b int) bool {
			return profileRefs[a].ProfileID < profileRefs[b].ProfileID
		})
		cw.writeInt("inbound_profile_refs_len", int64(len(profileRefs)))
		for pi := range profileRefs {
			cw.writeInt("profile_ref_idx", int64(pi))
			cw.writeString("profile_ref_id", profileRefs[pi].ProfileID)
		}
		profiles := make([]Profile, len(ib.ResolvedProfiles))
		copy(profiles, ib.ResolvedProfiles)
		sort.SliceStable(profiles, func(a, b int) bool {
			return profiles[a].ID < profiles[b].ID
		})
		cw.writeInt("inbound_profiles_len", int64(len(profiles)))
		for pi := range profiles {
			cw.writeInt("profile_idx", int64(pi))
			cw.writeString("profile_id", profiles[pi].ID)
			cw.writeCanonicalJSON("profile_config", profiles[pi].Config)
		}
		// ProtocolConfig is opaque JSON; canonicalize.
		cw.writeCanonicalJSON("inbound_protocol_config", ib.ProtocolConfig)
	}

	// Outbounds: sorted by stable key, each canonicalized.
	outbounds := make([]ResolvedOutbound, len(node.Outbounds))
	copy(outbounds, node.Outbounds)
	sort.SliceStable(outbounds, func(i, j int) bool {
		return resolvedOutboundKey(outbounds[i]) < resolvedOutboundKey(outbounds[j])
	})
	cw.writeInt("outbounds_len", int64(len(outbounds)))
	for i := range outbounds {
		ob := &outbounds[i]
		cw.writeInt("outbound_idx", int64(i))
		cw.writeString("outbound_id", ob.ID)
		cw.writeString("outbound_tag", ob.Tag)
		cw.writeString("outbound_protocol", string(ob.Protocol))
		cw.writeString("outbound_send_through", ob.SendThrough)
		cw.writeString("outbound_dependency_id", ob.DependencyOutboundID)
		cw.writeCanonicalJSON("outbound_protocol_config", ob.ProtocolConfig)
	}

	return hex.EncodeToString(h.Sum(nil))
}

// resolvedInboundKey is the stable key used to sort inbounds before hashing so
// that slice order is irrelevant to the fingerprint. It mirrors the Normalize
// order (tag, id, port) but is local to the fingerprint so it can evolve
// independently if the canonical form needs to.
func resolvedInboundKey(ib ResolvedInbound) string {
	// A composite key is sufficient because it only needs a total order; the
	// actual field values are hashed separately above.
	return ib.Tag + "\x00" + ib.ID + "\x00" + itoa(ib.Port)
}

// resolvedOutboundKey is the stable key used to sort outbounds before hashing.
func resolvedOutboundKey(ob ResolvedOutbound) string {
	return ob.Tag + "\x00" + ob.ID
}

// itoa is a tiny non-negative int formatter; used only for sort keys where a
// panic-free, fmt-free path is convenient.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// canonicalWriter feeds length-prefixed, key-tagged fields into a hash in a
// fixed, unambiguous way. Every field is written as a key, a length, and the
// value bytes; this framing prevents collisions where one field's bytes could
// be reinterpreted as another's (e.g. "ab"+"c" vs "a"+"bc").
type canonicalWriter struct {
	h hashWriter
}

// hashWriter is the subset of hash.Hash this writer needs.
type hashWriter interface {
	Write([]byte) (int, error)
}

func newCanonicalWriter(h hashWriter) *canonicalWriter {
	return &canonicalWriter{h: h}
}

func (w *canonicalWriter) writeString(key, value string) {
	w.h.Write([]byte(key))
	w.writeLen(int64(len(key)))
	w.h.Write([]byte(value))
	w.writeLen(int64(len(value)))
}

func (w *canonicalWriter) writeInt(key string, value int64) {
	w.writeString(key, itoa64(value))
}

func (w *canonicalWriter) writeCanonicalJSON(key string, raw []byte) {
	canon := canonicalizeJSON(raw)
	w.h.Write([]byte(key))
	w.writeLen(int64(len(key)))
	w.h.Write(canon)
	w.writeLen(int64(len(canon)))
}

// writeLen writes a fixed-width, big-endian length prefix. Fixed width keeps the
// framing unambiguous and allocation-free; 16 bits is plenty for field
// key/value lengths in the IR.
func (w *canonicalWriter) writeLen(n int64) {
	var buf [2]byte
	buf[0] = byte((n >> 8) & 0xff)
	buf[1] = byte(n & 0xff)
	w.h.Write(buf[:])
}

// itoa64 formats a signed int64 without using fmt or strconv (strconv is
// already imported elsewhere; this keeps the writer self-contained).
func itoa64(n int64) string { return itoa(int(n)) }

// canonicalJSONNumber converts a valid JSON number into one base-10 spelling
// without passing through float64. It removes insignificant leading/trailing
// zeros, applies the exponent to the decimal point, and normalizes all zero
// spellings (including negative zero) to "0".
func canonicalJSONNumber(raw string) string {
	if raw == "" {
		return raw
	}
	original := raw
	negative := raw[0] == '-'
	if negative {
		raw = raw[1:]
	}

	exponent := 0
	mantissa := raw
	if exponentIndex := strings.IndexAny(raw, "eE"); exponentIndex >= 0 {
		mantissa = raw[:exponentIndex]
		parsed, err := strconv.Atoi(raw[exponentIndex+1:])
		if err != nil {
			// json.Decoder only supplies valid JSON numbers. Keep a defensive
			// lossless fallback for direct/internal callers with an oversized or
			// malformed exponent rather than routing it through float64.
			return original
		}
		exponent = parsed
	}

	decimalPosition := len(mantissa)
	digits := mantissa
	if dot := strings.IndexByte(mantissa, '.'); dot >= 0 {
		decimalPosition = dot
		digits = mantissa[:dot] + mantissa[dot+1:]
	}

	leadingZeros := 0
	for leadingZeros < len(digits) && digits[leadingZeros] == '0' {
		leadingZeros++
	}
	if leadingZeros == len(digits) {
		return "0"
	}
	digits = digits[leadingZeros:]
	decimalPosition = decimalPosition - leadingZeros + exponent
	digits = strings.TrimRight(digits, "0")

	var canonical string
	switch {
	case decimalPosition <= 0:
		canonical = "0." + strings.Repeat("0", -decimalPosition) + digits
	case decimalPosition >= len(digits):
		canonical = digits + strings.Repeat("0", decimalPosition-len(digits))
	default:
		canonical = digits[:decimalPosition] + "." + digits[decimalPosition:]
	}
	if negative {
		return "-" + canonical
	}
	return canonical
}

// canonicalizeJSON re-marshals raw JSON so that object keys are sorted and
// whitespace is normalized, making {"b":2,"a":1} and {"a":1, "b":2} identical.
// Decoder.UseNumber preserves the JSON number token before the decimal
// canonicalizer runs, so distinct integers above 2^53 remain distinct.
// Empty/nil JSON canonicalizes to an empty byte slice. Invalid JSON is hashed
// byte-for-byte because the payload is opaque and cannot be canonicalized.
func canonicalizeJSON(raw []byte) []byte {
	if len(raw) == 0 {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var v any
	if err := decoder.Decode(&v); err != nil {
		return cloneRawMessage(raw)
	}
	// Match json.Unmarshal's whole-input behavior: a second JSON value or
	// trailing non-whitespace means the payload is not canonicalizable here.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		// Not valid JSON: hash the raw bytes verbatim. This still gives a stable
		// hash for the same input, and only non-JSON payloads are affected.
		return cloneRawMessage(raw)
	}
	canon, err := marshalCanonical(v)
	if err != nil {
		return cloneRawMessage(raw)
	}
	return canon
}

// marshalCanonical produces JSON with sorted object keys and no incidental
// whitespace, recursively. It is the canonical-JSON step the fingerprint relies
// on for opaque payloads.
func marshalCanonical(v any) ([]byte, error) {
	var b encodeBuf
	if err := appendCanonical(&b, v); err != nil {
		return nil, err
	}
	return b.bytes(), nil
}

// encodeBuf is a trivial byte buffer.
type encodeBuf struct{ data []byte }

func (b *encodeBuf) bytes() []byte { return b.data }

func (b *encodeBuf) write(p []byte)   { b.data = append(b.data, p...) }
func (b *encodeBuf) writeByte(c byte) { b.data = append(b.data, c) }

// appendCanonical appends the canonical JSON encoding of v to b.
func appendCanonical(b *encodeBuf, v any) error {
	switch x := v.(type) {
	case nil:
		b.write([]byte("null"))
	case bool:
		if x {
			b.write([]byte("true"))
		} else {
			b.write([]byte("false"))
		}
	case json.Number:
		b.write([]byte(canonicalJSONNumber(x.String())))
	case float64:
		// json.Unmarshal into any yields float64 for numbers; canonicalize via
		// encoding/json's number encoding to match Go's standard form.
		b.write(jsonFloatBytes(x))
	case json.RawMessage:
		var inner any
		if err := json.Unmarshal(x, &inner); err != nil {
			return err
		}
		return appendCanonical(b, inner)
	case string:
		appendJSONString(b, x)
	case []any:
		b.writeByte('[')
		for i := range x {
			if i > 0 {
				b.writeByte(',')
			}
			if err := appendCanonical(b, x[i]); err != nil {
				return err
			}
		}
		b.writeByte(']')
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.writeByte('{')
		for i, k := range keys {
			if i > 0 {
				b.writeByte(',')
			}
			appendJSONString(b, k)
			b.writeByte(':')
			if err := appendCanonical(b, x[k]); err != nil {
				return err
			}
		}
		b.writeByte('}')
	default:
		// Fall back to standard encoding for anything unexpected; the result is
		// still stable for identical inputs.
		enc, err := json.Marshal(x)
		if err != nil {
			return err
		}
		b.write(enc)
	}
	return nil
}

// appendJSONString appends a JSON-quoted string to b using minimal escaping,
// matching encoding/json's behavior for the characters the IR payloads use.
func appendJSONString(b *encodeBuf, s string) {
	b.writeByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.write([]byte(`\"`))
		case '\\':
			b.write([]byte(`\\`))
		case '\n':
			b.write([]byte(`\n`))
		case '\r':
			b.write([]byte(`\r`))
		case '\t':
			b.write([]byte(`\t`))
		default:
			if c < 0x20 {
				b.write([]byte("\\u00"))
				hexNibble(b, c>>4)
				hexNibble(b, c&0x0f)
			} else {
				b.writeByte(c)
			}
		}
	}
	b.writeByte('"')
}

// hexNibble appends one hex nibble of v (low byte) to b.
func hexNibble(b *encodeBuf, v byte) {
	const hex = "0123456789abcdef"
	b.writeByte(hex[v&0x0f])
}

// jsonFloatBytes returns a canonical byte form for a float64 number using
// encoding/json's encoder so it matches Go's standard number rendering.
func jsonFloatBytes(f float64) []byte {
	// Reuse the standard encoder for exact parity with Go's JSON number form.
	enc, err := json.Marshal(f)
	if err != nil {
		return []byte("null")
	}
	return enc
}
