"""Portable edge cases and a linked chain, shared with the independent Go checker."""

import copy
import json
import subprocess
import sys
from pathlib import Path

import pytest

from casf import crypto
from casf.canonical.jcs import canonicalize, parse
from casf.model.schema import BODY_SPECS, validate_protocol_body
from casf.verifier import Mode, Result, TrustPins, verify
from tests.conformance.test_vectors import ERRORS, KAT

ROOT = Path(__file__).resolve().parents[2]
VECTORS = ROOT / "vectors/v1"
CASES = json.loads((VECTORS / "canonicalization_cases.json").read_text())
TIMESTAMPS = json.loads((VECTORS / "timestamp_cases.json").read_text())
CHAIN = json.loads((VECTORS / "record_chain.json").read_text())
TIME_FIELDS = [
    (kind, name)
    for kind, fields in BODY_SPECS.items()
    for name, field in fields.items()
    if field.kind == "ts"
]


@pytest.mark.parametrize("case", CASES["accept"], ids=lambda case: case["name"])
def test_additional_canonical_bytes(case):
    assert canonicalize(parse(case["wire"])).hex() == case["canonical_hex"]


@pytest.mark.parametrize("case", CASES["reject"], ids=lambda case: case["name"])
def test_additional_wire_rejections(case):
    wire = bytes.fromhex(case["wire_hex"]) if "wire_hex" in case else case["wire"]
    with pytest.raises(ERRORS[case["expect"]]):
        parse(wire)


@pytest.mark.parametrize("kind,field", TIME_FIELDS)
@pytest.mark.parametrize("case", TIMESTAMPS, ids=lambda case: case["name"])
def test_timestamp_vectors_at_every_signed_body_boundary(case, kind, field):
    body = copy.deepcopy(KAT["bodies"][kind])
    body[field] = case["value"]
    if case["expect"] == "ACCEPT":
        validate_protocol_body(kind, body)
    else:
        with pytest.raises(ERRORS[case["expect"]]):
            validate_protocol_body(kind, body)


def chain_report(records):
    authority = crypto.b64url_decode(KAT["test_keys"]["authority"]["public_b64"])
    witness = crypto.b64url_decode(KAT["test_keys"]["witness"]["public_b64"])
    mh = CHAIN["manifest_hash"]
    manifest = {
        "body": KAT["bodies"]["manifest"],
        "manifest_hash": mh,
        "signature": KAT["signatures"]["manifest"]["signature"],
    }
    status = {
        "body": KAT["bodies"]["status"],
        "signature": KAT["signatures"]["status"]["signature"],
    }
    pins = TrustPins(
        authority_keys={crypto.key_id(authority): authority},
        witness_keys={crypto.key_id(witness): witness},
        log_id=KAT["bodies"]["manifest"]["log_id"],
        manifest_hash=mh,
    )
    envelopes = [
        {key: record[key] for key in ("body", "record_hash", "signature")} for record in records
    ]
    return verify(
        manifest,
        envelopes,
        pins,
        mode=Mode.INTEGRITY,
        status_envelopes=[status],
        allow_unwitnessed=True,
    )


def test_two_record_chain_bytes_hashes_signatures_and_report():
    assert CHAIN["manifest_hash"] == KAT["digests"]["manifest"]
    previous = crypto.genesis_hash(CHAIN["manifest_hash"])
    assert CHAIN["genesis_hash"] == previous
    key = crypto.b64url_decode(KAT["test_keys"]["log"]["public_b64"])
    for seq, record in enumerate(CHAIN["records"], 1):
        body = record["body"]
        validate_protocol_body("record", body)
        assert body["seq"] == seq
        assert body["prev_hash"] == previous
        assert canonicalize(body).hex() == record["canonical_hex"]
        previous = crypto.digest_record(body)
        assert previous == record["record_hash"]
        crypto.verify_record(key, body, record["signature"])
    report = chain_report(CHAIN["records"])
    assert report.result == Result.PASS
    assert report.verified_through == 2


def test_two_record_chain_reordering_fails():
    assert chain_report(list(reversed(CHAIN["records"]))).result == Result.FAIL


def test_additional_vector_definitions_are_reproducible():
    subprocess.run(
        [sys.executable, "-B", str(VECTORS / "generate_additional.py")],
        cwd=ROOT,
        check=True,
        capture_output=True,
        text=True,
    )
