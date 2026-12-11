// Command conformance checks public CASF test vectors independently of Python.
// It is a conformance utility, not a production verifier or trust decision API.
package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

type wireCase struct {
	Name         string
	Input        json.RawMessage
	Wire         string
	WireHex      string `json:"wire_hex"`
	CanonicalHex string `json:"canonical_hex"`
	Expect       string
	Stage        string
}

type keyVector struct {
	Public string `json:"public_b64"`
	KeyID  string `json:"key_id"`
}

type signatureVector struct {
	SignedBy  string `json:"signed_by"`
	Signature string
}

type cryptoVectors struct {
	Keys       map[string]keyVector `json:"test_keys"`
	Bodies     map[string]json.RawMessage
	Digests    map[string]string
	Genesis    string `json:"genesis_hash"`
	Signatures map[string]signatureVector
	Negative   []struct{ Name, Input string }
}

type chainRecord struct {
	Body         json.RawMessage
	CanonicalHex string `json:"canonical_hex"`
	Hash         string `json:"record_hash"`
	Signature    string
}

type chainVectors struct {
	ManifestHash string `json:"manifest_hash"`
	Genesis      string `json:"genesis_hash"`
	Records      []chainRecord
}

func readVector(directory, name string, target any) error {
	data, err := os.ReadFile(filepath.Join(directory, name))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func outcome(err error) string {
	if err == nil {
		return "ACCEPT"
	}
	return err.Error()
}

func checkWireCase(c wireCase, accept bool) error {
	wire := []byte(c.Wire)
	if c.Input != nil {
		wire = c.Input
	}
	if c.WireHex != "" {
		var err error
		wire, err = hex.DecodeString(c.WireHex)
		if err != nil {
			return err
		}
	}
	value, err := parseWire(wire)
	if accept {
		if err != nil {
			return err
		}
		text, err := canonical(value, 1)
		if err != nil {
			return err
		}
		if hex.EncodeToString([]byte(text)) != c.CanonicalHex {
			return fmt.Errorf("canonical bytes differ")
		}
		return nil
	}
	if c.Stage == "canonicalize" {
		if err != nil {
			return fmt.Errorf("unexpected parse rejection: %w", err)
		}
		_, err = canonical(value, 1)
	} else if c.Stage != "" && c.Stage != "parse" {
		return fmt.Errorf("unknown stage %q", c.Stage)
	}
	if err == nil || outcome(err) != c.Expect {
		return fmt.Errorf("got %s, expected %s", outcome(err), c.Expect)
	}
	return nil
}

func checkCrypto(k cryptoVectors) error {
	for role, key := range k.Keys {
		raw, err := decodeBase64(key.Public)
		if err != nil {
			return err
		}
		if digest("key-id", raw) != key.KeyID {
			return fmt.Errorf("%s key ID differs", role)
		}
	}
	for _, kind := range []string{"manifest", "record", "checkpoint", "receipt", "latest", "status"} {
		canonical, err := canonicalWire(k.Bodies[kind])
		if err != nil {
			return err
		}
		hash := digest(kind, canonical)
		if hash != k.Digests[kind] {
			return fmt.Errorf("%s digest differs", kind)
		}
		key, err := decodeBase64(k.Keys[k.Signatures[kind].SignedBy].Public)
		if err != nil {
			return err
		}
		sig, err := decodeBase64(k.Signatures[kind].Signature)
		if err != nil {
			return err
		}
		raw, _ := hex.DecodeString(hash)
		if err := verifySignature(key, domain(kind+"-sign", raw), sig); err != nil {
			return fmt.Errorf("%s signature: %w", kind, err)
		}
	}
	mh, err := hex.DecodeString(k.Digests["manifest"])
	if err != nil || digest("genesis", mh) != k.Genesis {
		return fmt.Errorf("genesis differs")
	}
	for _, negative := range k.Negative {
		switch negative.Name {
		case "noncanonical_base64url_trailing_bits":
			if _, err := decodeBase64(negative.Input); err == nil {
				return fmt.Errorf("accepted noncanonical base64url")
			}
		case "record_signature_under_manifest_domain":
			body, err := canonicalWire(k.Bodies["record"])
			if err != nil {
				return err
			}
			raw, _ := hex.DecodeString(digest("manifest", body))
			key, _ := decodeBase64(k.Keys["log"].Public)
			sig, _ := decodeBase64(k.Signatures["record"].Signature)
			if verifySignature(key, domain("manifest-sign", raw), sig) == nil {
				return fmt.Errorf("accepted wrong signature domain")
			}
		default:
			return fmt.Errorf("unhandled crypto negative case %q", negative.Name)
		}
	}
	return nil
}

func checkChain(k cryptoVectors, chain chainVectors) error {
	if len(chain.Records) != 2 || chain.ManifestHash != k.Digests["manifest"] || chain.Genesis != k.Genesis {
		return fmt.Errorf("invalid chain fixture identity or length")
	}
	manifest, err := parseWire(k.Bodies["manifest"])
	if err != nil {
		return err
	}
	manifestBody, ok := manifest.(map[string]any)
	if !ok {
		return fmt.Errorf("manifest must be an object")
	}
	key, err := decodeBase64(k.Keys["log"].Public)
	if err != nil {
		return err
	}
	previous := chain.Genesis
	for i, record := range chain.Records {
		value, err := parseWire(record.Body)
		if err != nil {
			return err
		}
		body, ok := value.(map[string]any)
		if !ok || body["type"] != "record" || body["version"] != int64(1) ||
			body["seq"] != int64(i+1) || body["prev_hash"] != previous ||
			body["manifest_hash"] != chain.ManifestHash ||
			body["log_id"] != manifestBody["log_id"] || body["key_id"] != k.Keys["log"].KeyID {
			return fmt.Errorf("record %d: chain linkage differs", i+1)
		}
		timestamp, ok := body["recorded_at"].(string)
		if !ok || checkTimestamp(timestamp) != nil {
			return fmt.Errorf("record %d: invalid timestamp", i+1)
		}
		text, err := canonical(body, 1)
		if err != nil {
			return err
		}
		if hex.EncodeToString([]byte(text)) != record.CanonicalHex || digest("record", []byte(text)) != record.Hash {
			return fmt.Errorf("record %d: canonical bytes or digest differ", i+1)
		}
		sig, err := decodeBase64(record.Signature)
		if err != nil {
			return err
		}
		raw, err := hex.DecodeString(record.Hash)
		if err != nil {
			return err
		}
		if err := verifySignature(key, domain("record-sign", raw), sig); err != nil {
			return err
		}
		previous = record.Hash
	}
	return nil
}

func run(directory string) error {
	for _, suite := range []struct {
		name   string
		accept bool
	}{{"jcs_kat.json", true}, {"jcs_reject.json", false}} {
		var cases []wireCase
		if err := readVector(directory, suite.name, &cases); err != nil {
			return err
		}
		if len(cases) == 0 {
			return fmt.Errorf("%s has no cases", suite.name)
		}
		for _, c := range cases {
			if err := checkWireCase(c, suite.accept); err != nil {
				return fmt.Errorf("%s/%s: %w", suite.name, c.Name, err)
			}
		}
		fmt.Printf("PASS %s: %d cases\n", suite.name, len(cases))
	}
	var additional struct{ Accept, Reject []wireCase }
	if err := readVector(directory, "canonicalization_cases.json", &additional); err != nil {
		return err
	}
	if len(additional.Accept) == 0 || len(additional.Reject) == 0 {
		return fmt.Errorf("additional acceptance and rejection cases are required")
	}
	for _, suite := range []struct {
		cases  []wireCase
		accept bool
	}{{additional.Accept, true}, {additional.Reject, false}} {
		for _, c := range suite.cases {
			if err := checkWireCase(c, suite.accept); err != nil {
				return fmt.Errorf("canonicalization_cases/%s: %w", c.Name, err)
			}
		}
	}
	fmt.Printf("PASS canonicalization_cases.json: %d cases\n", len(additional.Accept)+len(additional.Reject))
	var timestamps []struct{ Name, Value, Expect string }
	if err := readVector(directory, "timestamp_cases.json", &timestamps); err != nil {
		return err
	}
	if len(timestamps) == 0 {
		return fmt.Errorf("timestamp cases are required")
	}
	for _, c := range timestamps {
		if got := outcome(checkTimestamp(c.Value)); got != c.Expect {
			return fmt.Errorf("timestamp/%s: got %s, expected %s", c.Name, got, c.Expect)
		}
	}
	fmt.Printf("PASS timestamp_cases.json: %d cases\n", len(timestamps))
	var k cryptoVectors
	if err := readVector(directory, "crypto_kat.json", &k); err != nil {
		return err
	}
	if err := checkCrypto(k); err != nil {
		return err
	}
	fmt.Println("PASS crypto_kat.json: key IDs, six domains/signatures, genesis and negative cases")
	var edges struct {
		Cases []struct {
			Name      string
			PublicKey string `json:"public_key_hex"`
			Message   string `json:"message_hex"`
			Signature string `json:"signature_hex"`
			Expect    string
		}
	}
	if err := readVector(directory, "ed25519_edge_cases.json", &edges); err != nil {
		return err
	}
	if len(edges.Cases) == 0 {
		return fmt.Errorf("Ed25519 edge cases are required")
	}
	for _, c := range edges.Cases {
		decoded := make([][]byte, 3)
		for i, value := range []string{c.PublicKey, c.Message, c.Signature} {
			var err error
			decoded[i], err = hex.DecodeString(value)
			if err != nil {
				return err
			}
		}
		if got := outcome(verifySignature(decoded[0], decoded[1], decoded[2])); got != c.Expect {
			return fmt.Errorf("ed25519/%s: got %s, expected %s", c.Name, got, c.Expect)
		}
	}
	fmt.Printf("PASS ed25519_edge_cases.json: %d cases\n", len(edges.Cases))
	var chain chainVectors
	if err := readVector(directory, "record_chain.json", &chain); err != nil {
		return err
	}
	if err := checkChain(k, chain); err != nil {
		return err
	}
	fmt.Println("PASS record_chain.json: two linked signed records")
	return nil
}

func main() {
	directory := flag.String("vectors", "../../../vectors/v1", "CASF v1 vector directory")
	flag.Parse()
	if err := run(*directory); err != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", err)
		os.Exit(1)
	}
}
