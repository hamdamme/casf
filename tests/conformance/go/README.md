# Independent Go conformance checker

This test utility reads the same public vectors as Python without importing,
calling, or generating expectations through CASF. It uses only Go's standard
library. Go 1.27.5 is pinned in CI; no Go packages are added to CASF's runtime.

From this directory:

```sh
go vet ./...
go test ./...
go run .
```

Use `go run . -vectors /path/to/vectors/v1` to check another copy. Every file is
required, and a mismatch exits nonzero. The tool checks:

- Frozen JCS bytes and rejection cases, plus the additive Unicode/numeric cases.
- Exact ASCII UTC timestamps, calendar validity and six fractional digits.
- Key IDs, all six object domain hashes, genesis, signatures and wrong domains.
- Every ADR-018 Ed25519 edge case, including small-order/noncanonical public
  keys, mixed-order behavior and scalar bounds, using `crypto/ed25519`.
- A two-record chain's canonical bytes, hashes, signatures, sequence and links.

The wire parser retains number spellings and rejects duplicate decoded names
and invalid Unicode before conversion. Ordinary `encoding/json.Unmarshal`
would lose duplicate names and replace invalid Unicode, so it is used only for
the fixture containers and string decoding after validation. Property ordering
uses UTF-16 units; Unicode normalization and HTML escaping are not performed.

Tests corrupt expected bytes, rejection categories, timestamp and signature
outcomes, and sign a deliberately incorrect chain link. They require rejection
rather than simply proving that the positive fixture runs.

## Scope and provenance

This is a conformance utility, not a production verifier, independent security
audit, or implementation of the complete CASF trust policy. It does not implement
SQLite, HTTP, witness reconciliation, revocation, full protocol-body schemas or
rollback decisions. Python still exercises complete schemas and verifier reports.
Acceptance of these fixtures does not establish every possible input's behavior.

Canonical expectations in the additive fixtures are explicit literal strings.
The chain builder uses CASF primitives and public test seeds; this Go checker
independently checks the resulting values. Frozen JCS and external Ed25519
provenance remain in the [vector index](../../../vectors/v1/README.md).
The existing `crypto_kat.json` bodies are primitive tests, not a connected log;
the additive `record_chain.json` starts at the manifest-derived genesis.

CI runs the checker inside the required `test (3.12)` Ubuntu job. Python consumes
the additive fixtures in all ten existing acceptance configurations. No new
branch-protection setting or publishing credential is needed.
