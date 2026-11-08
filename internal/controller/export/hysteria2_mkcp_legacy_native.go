package export

import (
	"errors"
	"strings"
)

// Validate the pinned UDP FinalMask leaf without normalizing its source values.
func validateMkcpLegacySettings(value any, path string) *Reason {
	cfg, reason := headerFields(value, path, "header", "value")
	if reason != nil {
		return reason
	}
	header, valid := headerString(cfg["header"])
	if !valid {
		return unsupported(path + ".header")
	}
	passwordOrDomain, valid := headerString(cfg["value"])
	if !valid {
		return unsupported(path + ".value")
	}
	switch strings.ToLower(header) {
	case "", "dtls", "srtp", "utp", "wechat", "wireguard":
		return nil
	case "dns":
		domain := passwordOrDomain
		if domain == "" {
			domain = "www.baidu.com"
		}
		buffer := make([]byte, 256)
		offset, err := packMkcpLegacyDomainName(domain+".", buffer)
		// Core slices buffer[:offset]. Its packer can return 257 with nil
		// error; reject that constructor panic as an unsupported value.
		if err != nil || offset > len(buffer) {
			return unsupported(path + ".value")
		}
		return nil
	default:
		return unsupported(path + ".header")
	}
}

// This function is adapted from Xray-core, licensed under MPL-2.0:
// https://github.com/XTLS/Xray-core/blob/5ca6f4b7d4dc20a881d4330e498892697627ec0c/transport/internet/finalmask/mkcp/header/header_dns.go
// Adaptation: rename packDomainName and omit comments and the empty default
// branch. Keep its byte, escape, empty-label and trailing-offset behavior;
// the caller checks the Core slice bound.
func packMkcpLegacyDomainName(s string, msg []byte) (off1 int, err error) {
	off := 0
	ls := len(s)
	var (
		begin int
		bs    []byte
	)
	for i := 0; i < ls; i++ {
		var c byte
		if bs == nil {
			c = s[i]
		} else {
			c = bs[i]
		}
		switch c {
		case '\\':
			if off+1 > len(msg) {
				return len(msg), errors.New("buffer size too small")
			}
			if bs == nil {
				bs = []byte(s)
			}
			copy(bs[i:ls-1], bs[i+1:])
			ls--
		case '.':
			labelLen := i - begin
			if labelLen >= 1<<6 {
				return len(msg), errors.New("bad rdata")
			}
			if off+1+labelLen > len(msg) {
				return len(msg), errors.New("buffer size too small")
			}
			msg[off] = byte(labelLen)
			if bs == nil {
				copy(msg[off+1:], s[begin:i])
			} else {
				copy(msg[off+1:], bs[begin:i])
			}
			off += 1 + labelLen
			begin = i + 1
		}
	}
	if off < len(msg) {
		msg[off] = 0
	}
	return off + 1, nil
}
