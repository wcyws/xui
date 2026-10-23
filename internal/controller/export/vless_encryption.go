// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// Adapted from XTLS/Xray-core at 5ca6f4b7d4dc20a881d4330e498892697627ec0c
// (also verified at 52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120):
// infra/conf/vless.go: VLessInboundConfig.Build;
// proxy/vless/inbound/inbound.go: New;
// proxy/vless/encryption/server.go: ServerInstance.Init;
// proxy/vless/encryption/common.go: ParsePadding;
// main/commands/all/{vlessenc,curve25519,mlkem768}.go:
// executeVLESSEnc, genCurve25519, genMLKEM768.
// Only configuration parsing and standard-library public-key derivation are
// used here. The client profile follows executeVLESSEnc: 0rtt, default padding.
package export

import (
	"crypto/ecdh"
	"crypto/mlkem"
	"encoding/base64"
	"strconv"
	"strings"
)

func vlessClientEncryption(decryption string) (string, bool) {
	if decryption == "none" {
		return "none", true
	}
	s := strings.Split(decryption, ".")
	if len(s) < 4 || s[0] != "mlkem768x25519plus" {
		return "", false
	}
	switch s[1] {
	case "native", "xorpub", "random":
	default:
		return "", false
	}
	for _, value := range strings.SplitN(strings.TrimSuffix(s[2], "s"), "-", 2) {
		if _, err := strconv.Atoi(value); err != nil {
			return "", false
		}
	}
	// Build counts short padding components, then splits that many bytes off
	// the front. Reproduce that split before interpreting the actual Init keys.
	padding := 0
	for _, value := range s[3:] {
		if len(value) < 20 {
			padding += len(value) + 1
			continue
		}
		b, _ := base64.RawURLEncoding.DecodeString(value)
		if len(b) != 32 && len(b) != 64 {
			return "", false
		}
	}
	keys := strings.Join(s[3:], ".")
	if padding > 0 {
		if padding > len(keys) || !vlessServerPadding(keys[:padding-1]) {
			return "", false
		}
		keys = keys[padding:]
	}
	public := []string{s[0], s[1], "0rtt"}
	for _, value := range strings.Split(keys, ".") {
		// The official Build and New caller both use the decoded bytes even
		// when DecodeString reports an error; text length is not the key type.
		b, _ := base64.RawURLEncoding.DecodeString(value)
		switch len(b) {
		case 32:
			key, err := ecdh.X25519().NewPrivateKey(b)
			if err != nil {
				return "", false
			}
			public = append(public, base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()))
		case 64:
			key, err := mlkem.NewDecapsulationKey768(b)
			if err != nil {
				return "", false
			}
			public = append(public, base64.RawURLEncoding.EncodeToString(key.EncapsulationKey().Bytes()))
		default:
			return "", false
		}
	}
	return strings.Join(public, "."), true
}

// Validate response padding with ParsePadding's semantics without retaining it
// in the public client profile. Extra tuple elements are ignored upstream.
func vlessServerPadding(padding string) bool {
	if padding == "" {
		return true
	}
	maxLen := 0
	for i, value := range strings.Split(padding, ".") {
		x := strings.Split(value, "-")
		if len(x) < 3 {
			return false
		}
		y := [3]int{}
		for j := range y {
			n, err := strconv.Atoi(x[j])
			if err != nil {
				return false
			}
			y[j] = n
		}
		if i == 0 && (y[0] < 100 || y[1] < 35 || y[2] < 35) {
			return false
		}
		if i%2 == 0 {
			maxLen += max(y[1], y[2])
		}
	}
	return maxLen <= 65553
}
