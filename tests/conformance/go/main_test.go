package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const vectorDirectory = "../../../vectors/v1"

func TestSharedVectors(t *testing.T) {
	if err := run(vectorDirectory); err != nil {
		t.Fatal(err)
	}
}

func TestCheckerRejectsCorruptedExpectations(t *testing.T) {
	for _, name := range []string{"canonical bytes", "error category", "timestamp", "signature outcome"} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			files, err := filepath.Glob(filepath.Join(vectorDirectory, "*.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(directory, filepath.Base(file)), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			var file string
			var data []byte
			switch name {
			case "canonical bytes":
				file = "jcs_kat.json"
				data = []byte(`[{"name":"wrong","input":{},"canonical_hex":"00"}]`)
			case "error category":
				file = "jcs_reject.json"
				data = []byte(`[{"name":"wrong","wire":"-0","expect":"SchemaError"}]`)
			case "timestamp":
				file = "timestamp_cases.json"
				data = []byte(`[{"name":"wrong","value":"2026-01-01T00:00:00Z","expect":"ACCEPT"}]`)
			case "signature outcome":
				file = "ed25519_edge_cases.json"
				original, err := os.ReadFile(filepath.Join(directory, file))
				if err != nil {
					t.Fatal(err)
				}
				data = bytes.Replace(original, []byte(`"expect": "ACCEPT"`), []byte(`"expect": "InvalidSignature"`), 1)
				if bytes.Equal(original, data) {
					t.Fatal("mutation did not change the fixture")
				}
			}
			if err := os.WriteFile(filepath.Join(directory, file), data, 0600); err != nil {
				t.Fatal(err)
			}
			if err := run(directory); err == nil {
				t.Fatal("corrupted expectation was accepted")
			}
		})
	}
}

func TestSignedButIncorrectChainLink(t *testing.T) {
	var k cryptoVectors
	var chain chainVectors
	if err := readVector(vectorDirectory, "crypto_kat.json", &k); err != nil {
		t.Fatal(err)
	}
	if err := readVector(vectorDirectory, "record_chain.json", &chain); err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	value, err := parseWire(chain.Records[1].Body)
	if err != nil {
		t.Fatal(err)
	}
	body = value.(map[string]any)
	body["prev_hash"] = chain.Genesis // Correct signature must not excuse a broken link.
	text, err := canonical(body, 1)
	if err != nil {
		t.Fatal(err)
	}
	record := &chain.Records[1]
	record.Body = json.RawMessage(text)
	record.CanonicalHex = hex.EncodeToString([]byte(text))
	record.Hash = digest("record", []byte(text))
	seed := sha256.Sum256([]byte("casf-kat-log"))
	key := ed25519.NewKeyFromSeed(seed[:])
	raw, _ := hex.DecodeString(record.Hash)
	signature := ed25519.Sign(key, domain("record-sign", raw))
	record.Signature = base64.RawURLEncoding.EncodeToString(signature)
	if err := verifySignature(key.Public().(ed25519.PublicKey), domain("record-sign", raw), signature); err != nil {
		t.Fatal("test signature invalid:", err)
	}
	if err := checkChain(k, chain); err == nil || !strings.Contains(err.Error(), "chain linkage") {
		t.Fatalf("wanted chain rejection, got %v", err)
	}
}

func TestStrictParserAndLimits(t *testing.T) {
	for _, wire := range []string{`{"x":1,}`, `[1,]`, `"\x41"`, `"\u123"`, `true false`, `+1`, `1e`, ``} {
		if _, err := parseWire([]byte(wire)); err == nil {
			t.Errorf("accepted malformed JSON: %q", wire)
		}
	}
	for _, value := range []any{strings.Repeat("a", 32769), map[string]any{strings.Repeat("a", 32769): nil}} {
		if _, err := canonical(value, 1); err != limitError {
			t.Errorf("wanted string limit rejection, got %v", err)
		}
	}
	if _, err := canonical(float64(1), 1); err != schemaError {
		t.Fatal("accepted a Go floating-point value")
	}
	if _, err := canonicalWire([]byte(strings.Repeat("[", 16) + "0" + strings.Repeat("]", 16))); err != nil {
		t.Fatal("rejected permitted depth:", err)
	}
}
