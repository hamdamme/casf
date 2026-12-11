# Academic reproducibility walkthrough

Review source: `d91d87aa5a5e2040b5a1e8be34312396190063dd` (PR 91 merge).
Start with the [review brief](independent-review-brief.md) for the threat model,
review questions and P04 acceptance criteria. Keep these instructions open
separately: this handoff document was added after the pinned source revision.

The walkthrough checks selected behavior using synthetic data. It is not a
security audit, proof, production deployment or performance comparison. The
published rc4 artifacts remain those built from `ce6cd67`; do not replace them
or attribute these later conformance checks to that release.

## 1. Pin the source and isolate the environment

Use a new checkout as described in the brief, preserving full Git history.
Run the following from its root in Bash, with Python 3.12, uv 0.13.5 and Go
1.27.5 available on PATH. The [dependency guide](../reference/dependencies.md)
describes installing pinned uv in a separate tooling environment. Network
access is needed for dependency installation; subsequent demonstrations use
loopback only. Use a host that allows local server sockets.

```bash
set -eu
test "$(git rev-parse HEAD)" = d91d87aa5a5e2040b5a1e8be34312396190063dd
test -z "$(git status --porcelain)"
uv --version
python3.12 --version
go version
CASF_REVIEW_ROOT="$(mktemp -d)"
UV_PROJECT_ENVIRONMENT="$CASF_REVIEW_ROOT/venv" uv sync \
  --locked --no-editable --extra witness --extra dev --group build \
  --python python3.12
CASF_REVIEW_PYTHON="$CASF_REVIEW_ROOT/venv/bin/python"
PYTHONPATH=src "$CASF_REVIEW_PYTHON" tests/validation_environment.py \
  --import-mode source --output "$CASF_REVIEW_ROOT/environment.json"
```

Keep the same shell for the following commands. The recorder checks the actual
source import and records its hashes, commit, cleanliness and installed runtime
versions. The Python interpreter selected by uv may differ from the shell's
Python; use the recorded environment, not the earlier version banner, as
evidence. The temporary environment leaves an existing project `.venv` intact.

## 2. Compare canonical bytes, hashes and signatures

```bash
PYTHONPATH=src "$CASF_REVIEW_PYTHON" vectors/v1/generate_additional.py
PYTHONPATH=src "$CASF_REVIEW_PYTHON" -m pytest -q tests/conformance \
  --junitxml="$CASF_REVIEW_ROOT/conformance.xml"
(
  cd tests/conformance/go
  export GOTOOLCHAIN=local
  go vet ./...
  go test ./...
  go run .
)
```

The generator checks definitions without writing fixtures. On this baseline,
Python has 219 conformance cases; Go reports seven `PASS` groups. Both consume
the [public vectors](../../vectors/v1/README.md): canonical byte hex, rejected
wire inputs, exact timestamps, domain-separated hashes, Ed25519 edge cases and
a two-record chain. NFC/NFD strings remain distinct; floating-point spellings,
unsafe integers and alternate timestamp spellings are rejected. The Python
chain test also requires reordering to fail.

The [Go utility](../../tests/conformance/go/README.md) uses the standard library
without calling Python. It does not implement complete protocol schemas,
trust/revocation policy, witness reconciliation or rollback decisions.
Agreement on these vectors is bounded conformance evidence, not proof for all
inputs or an independently commissioned assessment.

## 3. Exercise the public workflow

```bash
PYTHONPATH=src "$CASF_REVIEW_PYTHON" -m examples.verified_workflow \
  "$CASF_REVIEW_ROOT/demo"
```

Expect `Completed 21 checks`. Inspect `demo/summary.json`: it records separate
verification dimensions and diagnostics. The workflow exercises encrypted key
creation, a loopback witness, append/retry, export, verification, tampering,
backup/restore, sealing and witness unavailability. It retains public synthetic
output and disposes of its temporary keys and state; this disposable-state
behavior must not be copied into a real deployment. See the
[demo guide](../guide/demo.md) for the exact scope.

## 4. Reproduce the rollback distinction

```bash
PYTHONPATH=src "$CASF_REVIEW_PYTHON" -m benchmarks.h1_writer_rollback \
  benchmarks/h1-writer-rollback.v1.json "$CASF_REVIEW_ROOT/h1"
cat "$CASF_REVIEW_ROOT/h1/report.md"
```

The unchanged manifest runs ten fixed seeds, restores the writer from 32 to 24
records and leaves the witness at 32, using checkpoint batches of eight.
Inspect `h1/runs.v1.json` and every per-run record, not just the exit status.

| Case | Predeclared expectation | Reproduced outcome on the review baseline | Interpretation |
| --- | --- | --- | --- |
| Old valid local history, no independent newer reference | PASS | PASS, 10/10 | Integrity does not establish currentness |
| Old writer, honest reachable newer witness, no retained newer client checkpoint | FAIL | INCONCLUSIVE / WITNESS_AHEAD, 10/10 | H1 primary expectation remains unmet |
| Same old writer with a newer checkpoint independently retained by the client | FAIL | FAIL / WITNESS_STATE_CONFLICT, 10/10 | Conflict with retained trusted state is rejected |
| Current local, current witnessed and recovered controls | PASS | PASS, 10/10 each | Healthy controls remain valid |

Expected tally for this reproduction: 40 `as_expected`, 10 `outcome_mismatch`,
10 `detection`, no invalid trials. Exit zero means no invalid trials; it does
**not** mean H1 passed. Preserve mismatches or invalid trials from another run
and investigate differences without changing the predeclared expectation.
Online reports also retain `STATUS_CURRENTNESS_UNCONFIRMED`: a supplied signed
active status does not prove globally current revocation knowledge.

This same-host research harness uses synthetic test keys, an explicitly
local-only writer and a research adapter for multiple local checkpoints in
arm B. It does not exercise default verified startup, demonstrate independent
witness administration, or test physical power loss. Do not transfer this
setup to operational use. Timings in its generated report are incidental to
this walkthrough; no new performance claim or comparison is made.

## Recorded walkthrough check

On 10 December 2026, the procedure was checked on clean `d91d87a`, before the
handoff documentation edits: macOS arm64, Python 3.12.0, SQLite 3.43.1,
cryptography 50.0.2, pytest 9.1.1, uv 0.13.5 and Go 1.27.5. All 219 Python
conformance tests, Go vet/tests/seven fixture groups and 21 demo checks passed.
The ten H1 trials produced the outcomes above, with no invalid trials and ten
primary outcome mismatches. These are maintainer procedure checks; the older
[research measurements](../../research/current-evidence-2026-11-10.md) remain
evidence only for their own revisions and were not overwritten.

For broader validation, follow the [validation matrix](validation-matrix.md).
The baseline's [CI 256](https://github.com/hamdamme/casf/actions/runs/48697001853)
passed all ten jobs; this later documentation change requires its own CI.

## What to return for review

Keep the source hash, environment record, commands, exit statuses, conformance
report, demo summary and H1 raw records, including any failures. Record the
Go version separately. Generated environment records contain local paths;
review them before sharing and use the [private disclosure process](../../SECURITY.md)
for sensitive findings. Keep original evidence and put any redacted sharing
copy separately. Do not commit generated environments or replace historical
results. Output directories must be new for every run.

Answer the [focused review questions](independent-review-brief.md#review-questions),
identifying the examined revision, assumptions, scope and unresolved concerns.
P03 remains pending future validation; P04 remains pending independent
evaluation. Reproducing this walkthrough or providing initial academic
feedback does not close either gate.
