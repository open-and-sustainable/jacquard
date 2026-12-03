---
title: Main Features
layout: default
---

# Main features

Jacquard verifies documentary support for extracted claims using the supplied
source text and explicit rules. The [verification contract](checker-contract.md)
specifies how validation, verification, reporting, and size audits work.

| Capability | Question answered | Result |
| --- | --- | --- |
| Contract validation | Does the extraction obey its schema and claim rules? | Validity and issues at JSON Pointers |
| Quote verification | Does the quote appear verbatim in the source, and where? | Exact occurrences or a mismatch diagnosis |
| Value support | Does the cited quote support the extracted text or number under the claim rules? | Support findings and parsed literals |
| Evidence reporting | Which claims have supporting evidence? | One evidence status per claim and totals |
| Filter-size audit | How many small and large items survive each stage? | A complete stage × field × bucket table |

Contracts describe caller-defined fields. The same core supports a participant
count, an inventory count, a place name, or an amount without embedding a project's
subject matter in its rules.

The Go library, CLI, C exports, and [Python](python.md), [R](r.md), and
[Julia](julia.md) packages run evidence verification and size audits and validate
their request/report interfaces. See [getting started](getting-started.md)
for a complete Go example and [schemas and validation](schemas-validation.md) for
the separate validation helpers.
