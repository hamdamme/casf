"""Check additive conformance fixtures; --write regenerates only the new files.

Canonical string expectations are written explicitly, not computed by CASF.
The two-record chain uses the frozen public test seeds and CASF primitives;
the independent Go checker verifies its bytes, hashes, links and signatures.
Existing frozen fixtures are read only. Run from the repository root.
"""

import argparse
import copy
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "src"))

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

from casf import crypto
from casf.canonical.jcs import canonicalize
from casf.model.schema import validate_protocol_body

VECTORS = ROOT / "vectors/v1"


def fixtures():
    accepted = [
        ("nfc_value", '{"text":"\u00e9"}', '{"text":"\u00e9"}'),
        ("nfd_value", '{"text":"e\u0301"}', '{"text":"e\u0301"}'),
        ("nfc_name", '{"\u00e9":1}', '{"\u00e9":1}'),
        ("nfd_name", '{"e\u0301":1}', '{"e\u0301":1}'),
        ("distinct_normalization_names", '{"\u00e9":1,"e\u0301":2}', '{"e\u0301":2,"\u00e9":1}'),
        ("escaped_nfc_value", r'{"text":"\u00e9"}', '{"text":"\u00e9"}'),
        ("escaped_nfd_value", r'{"text":"e\u0301"}', '{"text":"e\u0301"}'),
        ("surrogate_pair", r'{"s":"\ud83d\ude00"}', '{"s":"\U0001f600"}'),
        ("literal_replacement_character", '{"s":"\ufffd"}', '{"s":"\ufffd"}'),
        ("numeric_property_names", '{"2":0,"10":0}', '{"10":0,"2":0}'),
        (
            "safe_integer_bounds",
            '{"min":-9007199254740991,"max":9007199254740991}',
            '{"max":9007199254740991,"min":-9007199254740991}',
        ),
        (
            "large_and_decimal_strings",
            '{"large":"9007199254740992","decimal":"1.00"}',
            '{"decimal":"1.00","large":"9007199254740992"}',
        ),
        ("ordinary_zero", '{"v":0}', '{"v":0}'),
        ("non_html_escaping", '{"s":"<>\u2028\u2029/"}', '{"s":"<>\u2028\u2029/"}'),
    ]
    numeric = [
        ("positive_unsafe_integer", "9007199254740992"),
        ("negative_unsafe_integer", "-9007199254740992"),
        ("beyond_int64", "9223372036854775808"),
        ("positive_infinity", "Infinity"),
        ("negative_infinity", "-Infinity"),
        ("integral_float", "1.0"),
        ("uppercase_exponent", "1E3"),
        ("integral_exponent", "1e0"),
        ("negative_exponent", "1e-3"),
        ("negative_zero_float", "-0.0"),
        ("negative_zero_exponent", "-0e0"),
    ]
    rejects = [
        {"name": name, "wire": '{"v":' + value + "}", "expect": "NumericError"}
        for name, value in numeric
    ]
    rejects += [
        {
            "name": "escaped_duplicate_name",
            "wire": r'{"a":1,"\u0061":2}',
            "expect": "DuplicateKeyError",
        },
        {
            "name": "nested_duplicate_name",
            "wire": r'{"o":{"a":1,"\u0061":2}}',
            "expect": "DuplicateKeyError",
        },
        {
            "name": "unicode_duplicate_name",
            "wire": '{"\u00e9":1,"\\u00e9":2}',
            "expect": "DuplicateKeyError",
        },
        {"name": "lone_high_surrogate_name", "wire": r'{"\ud800":1}', "expect": "UnicodeError_"},
        {"name": "lone_low_surrogate_value", "wire": r'{"v":"\udfff"}', "expect": "UnicodeError_"},
        {
            "name": "high_surrogate_then_non_low",
            "wire": r'{"v":"\ud800\u0061"}',
            "expect": "UnicodeError_",
        },
        {"name": "invalid_utf8_name", "wire_hex": "7b22ff223a317d", "expect": "SchemaError"},
        {"name": "leading_zero", "wire": '{"v":01}', "expect": "SchemaError"},
        {"name": "trailing_input", "wire": "{}{}", "expect": "SchemaError"},
    ]
    cases = {
        "description": "Additive CASF v1 cases; NFC and NFD remain distinct data.",
        "accept": [
            {"name": name, "wire": wire, "canonical_hex": expected.encode("utf-8").hex()}
            for name, wire, expected in accepted
        ],
        "reject": rejects,
    }
    valid_times = [
        ("ordinary", "2026-01-01T00:00:00.000000Z"),
        ("leap_day", "2024-02-29T23:59:59.999999Z"),
        ("leap_century", "2000-02-29T00:00:00.000000Z"),
        ("minimum_year", "0001-01-01T00:00:00.000000Z"),
        ("maximum_year", "9999-12-31T23:59:59.999999Z"),
    ]
    invalid_times = [
        ("positive_offset", "2026-01-01T03:00:00.000000+03:00"),
        ("zero_offset", "2026-01-01T00:00:00.000000+00:00"),
        ("negative_offset", "2025-12-31T21:00:00.000000-03:00"),
        ("missing_fraction", "2026-01-01T00:00:00Z"),
        ("milliseconds", "2026-01-01T00:00:00.000Z"),
        ("seven_fraction_digits", "2026-01-01T00:00:00.0000000Z"),
        ("unicode_year", "\u0662\u0660\u0662\u0666-01-01T00:00:00.000000Z"),
        ("unicode_fraction", "2026-01-01T00:00:00.\u0660\u0660\u0660\u0660\u0660\u0660Z"),
        ("trailing_newline", "2026-01-01T00:00:00.000000Z\n"),
        ("trailing_text", "2026-01-01T00:00:00.000000Zx"),
        ("lowercase_z", "2026-01-01T00:00:00.000000z"),
        ("lowercase_t", "2026-01-01t00:00:00.000000Z"),
        ("space_separator", "2026-01-01 00:00:00.000000Z"),
        ("year_zero", "0000-01-01T00:00:00.000000Z"),
        ("short_year", "999-01-01T00:00:00.000000Z"),
        ("non_leap_day", "2023-02-29T00:00:00.000000Z"),
        ("non_leap_century", "1900-02-29T00:00:00.000000Z"),
        ("month_zero", "2026-00-01T00:00:00.000000Z"),
        ("day_overflow", "2026-04-31T00:00:00.000000Z"),
        ("hour_24", "2026-01-01T24:00:00.000000Z"),
        ("leap_second", "2026-01-01T00:00:60.000000Z"),
    ]
    timestamps = [
        {"name": name, "value": value, "expect": expect}
        for expect, group in [("ACCEPT", valid_times), ("SchemaError", invalid_times)]
        for name, value in group
    ]
    kat = json.loads((VECTORS / "crypto_kat.json").read_text())
    key = Ed25519PrivateKey.from_private_bytes(bytes.fromhex(kat["test_keys"]["log"]["seed_hex"]))
    previous = kat["genesis_hash"]
    records = []
    for seq, text in [(1, "\u00e9"), (2, "e\u0301")]:
        body = copy.deepcopy(kat["bodies"]["record"])
        body.update(
            seq=seq,
            prev_hash=previous,
            event_id=f"aaaaaaaa-bbbb-4ccc-8ddd-{seq:012d}",
            payload={"text": text},
        )
        validate_protocol_body("record", body)
        previous = crypto.digest_record(body)
        records.append(
            {
                "body": body,
                "canonical_hex": canonicalize(body).hex(),
                "record_hash": previous,
                "signature": crypto.sign_record(key, body),
            }
        )
    chain = {
        "description": "Two linked signed records; public test keys from crypto_kat.json.",
        "manifest_hash": kat["digests"]["manifest"],
        "genesis_hash": kat["genesis_hash"],
        "records": records,
    }
    return {
        "canonicalization_cases.json": cases,
        "timestamp_cases.json": timestamps,
        "record_chain.json": chain,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true")
    args = parser.parse_args()
    for name, value in fixtures().items():
        expected = json.dumps(value, indent=2, ensure_ascii=True) + "\n"
        target = VECTORS / name
        if args.write:
            target.write_text(expected, encoding="utf-8")
        elif target.read_text(encoding="utf-8") != expected:
            raise SystemExit(f"fixture drift: {name}")
    print("Three additive fixture files match their deterministic definitions.")


if __name__ == "__main__":
    main()
