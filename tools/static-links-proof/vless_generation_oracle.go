// Standalone proof oracle: standard library only; no XUI generator/renderer.
package main

import (
	"bytes"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		panic("response template output required")
	}
	response, err := os.ReadFile(os.Args[1])
	mustVG(err)
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			Private string `json:"private_key"`
			Public  string `json:"public_key"`
		} `json:"data"`
	}
	mustVG(json.Unmarshal(response, &envelope))
	if !envelope.OK {
		panic("successful real response required")
	}
	private, err := base64.RawURLEncoding.DecodeString(envelope.Data.Private)
	mustVG(err)
	key, err := ecdh.X25519().NewPrivateKey(private)
	mustVG(err)
	public := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	if public != envelope.Data.Public {
		panic("provider public differs from independent X25519")
	}
	template, err := os.ReadFile(os.Args[2])
	mustVG(err)
	if !bytes.Contains(template, []byte("__GENERATED_PRIVATE_X__")) || !bytes.Contains(template, []byte("__GENERATED_PUBLIC_X__")) {
		panic("sealed slots missing")
	}
	result := bytes.ReplaceAll(template, []byte("__GENERATED_PRIVATE_X__"), []byte(envelope.Data.Private))
	result = bytes.ReplaceAll(result, []byte("__GENERATED_PUBLIC_X__"), []byte(public))
	if !json.Valid(result) {
		panic("invalid literal template")
	}
	mustVG(os.WriteFile(os.Args[3], result, 0600))
	fmt.Println("independent stdlib X25519 and sealed-slot replacement: PASS")
}
func mustVG(err error) {
	if err != nil {
		panic(err)
	}
}
