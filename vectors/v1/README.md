# Conformance vectors v1

Frozen at the M1 gate (SPEC §21). All values are deterministic known
answers; the Ed25519 keys derive from fixed seeds and are test keys
only, never for deployment (SPEC §16).

| File | Content |
|---|---|
| `jcs_kat.json` | Canonical byte hex for representative JSON values. Independently cross checked against the rfc8785 reference package on 2026-10-11; frozen. |
| `jcs_reject.json` | Malformed wire input and the exact error each case must raise, at parse or canonicalize stage. |
| `crypto_kat.json` | Test keys, schema valid bodies for all six protocol objects, domain digests, genesis hash, signatures, and negative cases. |
| `ed25519_edge_cases.json` | Primitive acceptance/rejection vectors for SPEC §9 and ADR-018: small-order keys, noncanonical encodings, cofactorless verification and scalar bounds. |
| `canonicalization_cases.json` | Additive NFC/NFD names and values, strict numeric boundaries/spellings, escaped duplicate names and invalid Unicode. |
| `timestamp_cases.json` | Additive exact UTC/calendar acceptance and rejection cases, including ASCII digits, offsets and fractional precision. |
| `record_chain.json` | Two linked signed records, starting at the manifest-derived genesis, with canonical byte hex and distinct NFC/NFD payloads. |

`generate_kat.py` regenerates `crypto_kat.json` and `jcs_reject.json`
deterministically and refuses to run if `jcs_kat.json` drifts from the
implementation. Any intentional change to these files means the wire
profile changed and requires an ADR plus a new profile version
(SPEC reading and document control).

The frozen files above retain their original bytes. Adding tests for existing
rules does not change the casf-v1 profile. `generate_additional.py` checks the
three additive files deterministically; `--write` regenerates only those files.
Its canonical string expectations are explicit literals. The chain uses the
frozen public test keys; its computed answers are independently checked in Go.

Consumed by `tests/conformance/test_vectors.py`,
`tests/conformance/test_additional_vectors.py`, and the
[independent Go checker](../../tests/conformance/go/README.md). The Go checker
runs continuously in the required Ubuntu Python 3.12 CI job. It checks bytes,
hashes, signatures and chain links; it does not implement the complete trust
policy or constitute an independent audit.

NFC and NFD are intentionally different protocol data, for both names and
values. Escaped and literal spellings of the same decoded Unicode string are
equivalent. Rejection fixtures retain raw `wire` or `wire_hex`: do not first
deserialize them with a parser that discards duplicates or numeric spellings.
Application-defined decimal strings are opaque; `"1.0"` and `"1.00"` need not
have the same bytes. Timestamp rules apply to protocol timestamp fields, not
arbitrary application strings.

The added Ed25519 vectors retain the twelve message/key/signature triples from
[ed25519-speccheck](https://github.com/novifinancial/ed25519-speccheck/tree/65519336fda78a3d016e947df6d82848aca0c9da),
the Apache-2.0 implementation accompanying Chalkias, Garillot and Nikolaenko's
[Taming the many EdDSAs](https://eprint.iacr.org/2020/1244). Attribution and source
identity are retained in the JSON; the Apache license is provided in
[LICENSE](../../LICENSE). CASF adds names, explanations and expected outcomes,
plus an RFC 8032 positive control and synthetic boundary cases. `SchemaError`
means key rejection before verification; `InvalidSignature` means backend
rejection; `ACCEPT` means primitive verification succeeds. These raw-message
vectors do not replace CASF domain tests. ADR-018 adds invalid-key rejection
without changing the existing frozen bytes or the casf-v1 wire profile.
