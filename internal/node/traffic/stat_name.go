package traffic

import (
	"log/slog"
	"strings"
)

// Scope identifies the Xray object scope encoded in a traffic stat name.
type Scope string

const (
	ScopeUser     Scope = "user"
	ScopeInbound  Scope = "inbound"
	ScopeOutbound Scope = "outbound"
)

// Direction identifies the traffic direction encoded in a stat name.
type Direction string

const (
	DirectionUplink   Direction = "uplink"
	DirectionDownlink Direction = "downlink"
)

// ParsedXrayStatName is the stable value extracted from a recognized Xray
// traffic stat name.
type ParsedXrayStatName struct {
	Scope     Scope
	Direction Direction
	ID        string
}

type statNamePrefix struct {
	value string
	scope Scope
}

var statNamePrefixes = [...]statNamePrefix{
	{value: "user>>>", scope: ScopeUser},
	{value: "inbound>>>", scope: ScopeInbound},
	{value: "outbound>>>", scope: ScopeOutbound},
}

type statNameSuffix struct {
	value     string
	direction Direction
}

var statNameSuffixes = [...]statNameSuffix{
	{value: ">>>traffic>>>uplink", direction: DirectionUplink},
	{value: ">>>traffic>>>downlink", direction: DirectionDownlink},
}

const parseXrayStatNameOp = "node.traffic.ParseXrayStatName"

// ParseXrayStatName parses a recognized Xray traffic counter name. The
// identifier is the text between a known scope prefix and direction suffix,
// so delimiters inside the identifier are preserved.
func ParseXrayStatName(name string) (ParsedXrayStatName, bool) {
	for _, prefix := range statNamePrefixes {
		if !strings.HasPrefix(name, prefix.value) {
			continue
		}

		for _, suffix := range statNameSuffixes {
			if !strings.HasSuffix(name, suffix.value) {
				continue
			}

			idStart := len(prefix.value)
			idEnd := len(name) - len(suffix.value)
			if idEnd < idStart {
				debugUnrecognizedStatName(name, "malformed")
				return ParsedXrayStatName{}, false
			}

			id := name[idStart:idEnd]
			if id == "" {
				debugUnrecognizedStatName(name, "empty id")
				return ParsedXrayStatName{}, false
			}

			return ParsedXrayStatName{
				Scope:     prefix.scope,
				Direction: suffix.direction,
				ID:        id,
			}, true
		}

		debugUnrecognizedStatName(name, "unknown suffix")
		return ParsedXrayStatName{}, false
	}

	debugUnrecognizedStatName(name, "unknown prefix")
	return ParsedXrayStatName{}, false
}

func debugUnrecognizedStatName(name, reason string) {
	slog.Debug(
		"unrecognized Xray traffic stat name",
		"op", parseXrayStatNameOp,
		"name", name,
		"reason", reason,
	)
}
