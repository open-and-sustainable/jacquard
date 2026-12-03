---
title: Research & Development
layout: default
---

# Research and development

Jacquard supports reproducible, AI-assisted knowledge synthesis by verifying
documentary support under explicit rules, independent of the extraction method.

The [verification contract](checker-contract.md) records the rules for claim validation,
quote location and diagnosis, value support, evidence reports, and size audits.
The Go, CLI, C, Python, R, and Julia interfaces use the same verification and
audit engines.

Explicit contracts make behavior changes visible. Content hashes identify language
rules and claim contracts. Changes preserve reproducibility and include
a changelog entry.

The [test suite](testing.md) uses synthetic fixtures to exercise computed evidence
findings, source spans, numeric boundaries, retention counts, reproducibility,
and cross-language bindings.

Contributions should include a minimal invented case demonstrating the behavior,
the applicable contract section, and an expected result. See
[contribution guidelines](CONTRIBUTING.md).
