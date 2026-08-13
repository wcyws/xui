package security

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"io"
)

const realityShortIDBytes = 8

// GenerateRealityShortID generates an Xray REALITY short ID.
func GenerateRealityShortID() (string, error) {
	return generateRealityShortID(cryptorand.Reader)
}

func generateRealityShortID(reader io.Reader) (string, error) {
	var raw [realityShortIDBytes]byte
	read := 0
	for read < len(raw) {
		n, err := reader.Read(raw[read:])
		read += n
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", io.ErrNoProgress
		}
	}

	var encoded [realityShortIDBytes * 2]byte
	hex.Encode(encoded[:], raw[:])
	return string(encoded[:]), nil
}
