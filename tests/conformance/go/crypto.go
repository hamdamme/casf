package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

func domain(name string, message []byte) []byte {
	return append([]byte("CASF/v1/"+name+"\x00"), message...)
}

func digest(name string, data []byte) string {
	sum := sha256.Sum256(domain(name, data))
	return hex.EncodeToString(sum[:])
}

func decodeBase64(text string) ([]byte, error) {
	value, err := base64.RawURLEncoding.Strict().DecodeString(text)
	if err != nil || text == "" || base64.RawURLEncoding.EncodeToString(value) != text {
		return nil, schemaError
	}
	return value, nil
}

// SPEC section 9: compare the seven encodings with the sign bit cleared,
// and reject every noncanonical y >= 2^255-19. These are public constants.
func checkPublicKey(key []byte) error {
	if len(key) != ed25519.PublicKeySize {
		return schemaError
	}
	y := bytes.Clone(key)
	y[31] &= 0x7f
	p := bytes.Repeat([]byte{0xff}, 32)
	p[0], p[31] = 0xed, 0x7f
	for i := 31; i >= 0; i-- {
		if y[i] < p[i] {
			break
		}
		if y[i] > p[i] || i == 0 {
			return schemaError
		}
	}
	for _, encoded := range []string{
		"0000000000000000000000000000000000000000000000000000000000000000",
		"0100000000000000000000000000000000000000000000000000000000000000",
		"26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05",
		"c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a",
		"ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"edffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"eeffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
	} {
		blocked, _ := hex.DecodeString(encoded)
		if bytes.Equal(y, blocked) {
			return schemaError
		}
	}
	return nil
}

func verifySignature(key, message, signature []byte) error {
	if err := checkPublicKey(key); err != nil {
		return err
	}
	// Go's maintained primitive implements pure Ed25519 and enforces S < L.
	// The external edge vectors check its compatibility with ADR-018.
	if !ed25519.Verify(key, message, signature) {
		return profileError("InvalidSignature")
	}
	return nil
}
