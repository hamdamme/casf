# Independent security review brief

Status: P04 — Pending independent evaluation; incomplete. Prepared for reviewer
selection; no independent assessment has been
performed or commissioned by this document. No external outreach is authorized.
The intended deployment is internal business-transaction audit records; validation data
must remain synthetic until deployment acceptance is approved.

## Exact review subject

Repository: [hamdamme/casf](https://github.com/hamdamme/casf).
Pinned baseline: `d91d87aa5a5e2040b5a1e8be34312396190063dd` (PR 91 merge),
including the additional canonicalization vectors and independent Go conformance
checker. This is a post-release source review, not a replacement rc4 artifact.
The package version remains `0.1.0rc4`; the published experimental prerelease
was built from `ce6cd67c01df2af283b2e07fc1b832e79bb14821` (PR 87 merge).
Published rc2 and rc3 omit later corrections, including small-order
Ed25519 public-key rejection. Review the pinned source, not an unqualified
package version.

Create a separate checkout, preserving full history for historical-data tests:

```sh
git clone https://github.com/hamdamme/casf.git casf-independent-review
cd casf-independent-review
git checkout --detach d91d87aa5a5e2040b5a1e8be34312396190063dd
git rev-parse HEAD
git status --porcelain
```

Record both outputs before installing dependencies. Use the pinned lock/tooling
instructions in [dependencies](../reference/dependencies.md) and the
[validation matrix](validation-matrix.md). Record actual import locations and
runtime versions. If reviewing another revision, identify its hash and examine
the intervening diff; do not silently carry findings across revisions.
Follow the [academic reproducibility walkthrough](academic-review-walkthrough.md)
for the pinned conformance checks, synthetic workflow and rollback comparison.
This brief and walkthrough are a later documentation handoff: keep them open
when checking out the pinned source, which does not contain these updated instructions.

## Required inputs and evidence

Read [DEVELOPMENT.md](../../DEVELOPMENT.md), the
[specification](../specification/CASF_SPEC_001.md),
[ADRs](../adr/), and [current reference](../reference/current-reference.md).
Include [ADR-018: Ed25519 verification profile](../adr/ADR-018-ed25519-verification-profile.md),
the [Ed25519 edge-case vectors](../../vectors/v1/ed25519_edge_cases.json),
the [canonicalization cases](../../vectors/v1/canonicalization_cases.json),
[timestamp cases](../../vectors/v1/timestamp_cases.json),
[linked-record fixture](../../vectors/v1/record_chain.json), and
[Go checker scope](../../tests/conformance/go/README.md).
For the separate published build, retain
the [ce6cd67 candidate record](0.1.0rc4/candidate-0.1.0rc4-ce6cd67.md) and
the [rc4 release notes](0.1.0rc4/notes-0.1.0rc4.md).
The [requirement map](requirement-evidence.md) identifies assertions, not a claim
that every behavior was reviewed. Preserve the
[Team A remediation](reviews/team-a-remediation.md),
[line-review corrections](reviews/line-review-2026-11-11.md),
[cross-host record](reviews/two-host-rehearsal.md), and
[guided campaign](reviews/guided-fuzz-2026-11-12.json) as historical prior evidence for
their own revisions.

For the review baseline `d91d87a`, post-merge
[CI 256](https://github.com/hamdamme/casf/actions/runs/48697001853) passed all ten
required jobs, including the Go checker in Ubuntu's Python 3.12 job. The checker
uses a separate language and standard library; it is maintainer-provided
conformance evidence, not an independent security assessment or full verifier.
The [walkthrough](academic-review-walkthrough.md#recorded-walkthrough-check)
separately records local procedure checks on this exact baseline. This
documentation PR needs its own CI; CI 256 is not attributed to it.

For the historical build `ce6cd67`, [CI 248](https://github.com/hamdamme/casf/actions/runs/45107762353)
passed all ten required configurations. Each macOS configuration passed 1,914
tests; each Ubuntu configuration passed 1,894 tests with 20 native Darwin ACL
skips. Parser campaigns passed 72,900 cases. The candidate record retains
the exact environments, source hashes, artifact identity and validation limits.

Historical PR 60 generated recovery sequences passed the
[12-job matrix](https://github.com/hamdamme/casf/actions/runs/43151328225).
PR 61's guided parser work passed the
[12-job matrix](https://github.com/hamdamme/casf/actions/runs/43343122455),
1,421 local tests, and a 20,025-input local campaign. These older results apply
only to their own revisions, not to `d91d87a`. These are maintainer
validation results; independently reproduce relevant claims. Download CI
artifacts before their 14-day retention expires if they are needed for review.

## Review questions

For initial academic feedback, prioritize these questions:

1. **Threat model:** Are assumptions A1–A6 in SPEC Sections 6–7 sufficient and
   realistic? What survives writer-key compromise, witness equivocation, or loss
   of independently retained verifier state, and what cannot be guaranteed?
2. **Rollback interpretation:** Does the distinction between `PASS`,
   `INCONCLUSIVE / WITNESS_AHEAD` and `FAIL / WITNESS_STATE_CONFLICT` communicate
   the evidence correctly? H1's predeclared primary `FAIL` expectation remains
   unmet; suggest a separately declared follow-up rather than relabeling it.
3. **Contribution and experiments:** Is the conditional guarantee stated
   precisely enough to assess the contribution relative to established audit
   and transparency approaches? Which missing comparison or experiment would
   most improve the evidence? The full A/B/C comparison and workload matrix
   are incomplete; same-host results do not establish administrative independence.
4. **Interoperability:** Are the byte rules and vector provenance sufficient
   for another implementation? Which untested inputs or common assumptions
   could make the Python and Go implementations agree incorrectly?

Read the [research guide](../../research/README.md),
[limitations](../../research/limitations.md), and
[preprint guide](../../research/preprint/README.md) alongside these questions.
Historical performance results belong to their measured revisions, not this
review baseline. Initial academic feedback does not by itself close P04.

The broader security review should also cover:

| Area | Entry points | Required negative evidence |
| --- | --- | --- |
| Canonical bytes and domains | `src/casf/canonical/`, `src/casf/crypto/`, conformance vectors; Ed25519 verification semantics (cofactorless equation, `S < L`, small-order and noncanonical key rejection) | Ambiguous encodings, wrong domains, altered signed fields and boundary inputs cannot authenticate. |
| Key lifecycle and filesystem | `src/casf/keys.py`, `src/casf/filesystem.py`, lifecycle and administration | Wrong keys, symlinks, permissions, interrupted publication and missing credentials fail safely without disclosure. |
| Trust and revocation | `src/casf/trust/`, writer startup, verifier | Evidence cannot supply its own authority; stale status and rollback cannot clear independently retained revocation/high-water state. |
| Epoch and witness binding | `src/casf/witness/`, lifecycle, verifier anchor | Authenticated predecessor required; cross-log receipts, conflicting checkpoints and duplicate retries preserve binding and durable state. |
| Writer and recovery | `src/casf/writer/`, `src/casf/storage/`, bundle | Commit uncertainty, stale backups, storage failures and lost replies cannot silently authorize conflicting history. |
| Network boundary | transport, online client, witness HTTP/protocol/server | Certificate/hostname authentication, time/body/concurrency bounds, malformed responses, permanent rejection categories and token redaction. |
| Public API and reporting | CLI, typed APIs, verifier/report | Invalid policy types fail closed; trust, anchoring, freshness and completeness remain distinct; failure precedence matches the specification. |
| Packaging and claims | workflows, lockfile, release/research records | Tested imports match identified artifacts; published-version and research claims match actual evidence. |

The reviewer chooses additional adversarial methods and records what was and
was not examined. Native crypto libraries and host patches need their own
version/advisory assessment. No invented cryptographic or protocol changes:
questions affecting bytes, domains, trust or failure semantics require an ADR.

## Finding and acceptance record

For every finding retain: identifier, severity/rationale, examined revision,
affected API/path, synthetic reproduction, expected versus observed outcome,
impact assumptions, failing regression, fix revision, retest result and reviewer
disposition. Keep reproducible failures even if existing tests pass. Use the
[private disclosure process](../../SECURITY.md) for sensitive findings; do not
place real records, credentials or keys in public issues or patches.

Close P04 only when an identified independent reviewer supplies a signed or
otherwise attributable report with scope, source hashes, methods, findings and
unresolved items, and the maintainer records resolution or explicit disposition
of each finding. The operator has no reviewer selected and requested a handoff package. Reviewer
identity, engagement scope, timing and report location remain **unassigned**. A prepared brief or a green CI run does not close P04.

## Deployment questions that remain open

Normal reboot [passed on the rehearsal revision](reviews/reboot-2026-11-16.md) and was
accepted in PR 69. Whole-machine power-loss testing is pending future validation
and remains incomplete (P03); the [USB-only result](reviews/usb-interruption-2026-11-16.md) does not close it. The two-host rehearsal
used one administrator; it does not establish administrative independence.
The [operating worksheet](internal-operations-worksheet.md) still needs real
owners and acceptance evidence. Canonical H1 retains its unmet primary result:
without retained conflicting evidence WITNESS_AHEAD is INCONCLUSIVE, not the
predeclared FAIL. Changed semantics require separate protocol review.
