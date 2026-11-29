---
title: Research & Development
layout: default
---

# Research and development

Jacquard supports reproducible, AI-assisted knowledge synthesis through explicit,
deterministic checks of documentary support, independent of the extraction method.

The [checker contract](checker-contract.md) records the rules for claim validation,
quote location and diagnosis, value support, evidence reports, and size audits.
Go, CLI, and C interfaces run the same checking and audit engines.

Explicit contracts make behavior changes visible. Content hashes identify language
rules and claim-checking contracts. Changes preserve reproducibility and include
a changelog entry.

The [test suite](testing.md) uses synthetic fixtures to exercise computed evidence
findings, source spans, numeric boundaries, retention counts, reproducibility,
and cross-language bindings.

Contributions should include a minimal invented case demonstrating the behavior,
the applicable contract section, and an expected result. See
[contribution guidelines](CONTRIBUTING.md).
