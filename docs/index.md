---
title: Home
layout: default
---

# Jacquard

Deterministic evidence checking for AI-assisted knowledge synthesis.

Jacquard is open science software for deterministic evidence checking in
AI-assisted knowledge synthesis. It validates extraction schemas and claim rules,
locates exact quotes, checks text and numeric support, and produces per-claim
evidence reports. Size audits count retention across filtering stages. Go,
command-line, C, Python, R, and Julia interfaces run the same checking operations.

The [checker contract](checker-contract.md) defines five areas: contract validation,
exact quote checking, value support, evidence reporting, and filter-size auditing.
Validation produces reproducible findings with JSON Pointers to the affected values.

## Start here

- [Main features](main-features.md)
- [Getting started](getting-started.md)
- [Checker contract](checker-contract.md)
- [Schemas and validation](schemas-validation.md)
- [Command line](command-line.md)
- [C shared library](cshared-library.md)
- [Python](python.md), [R](r.md), and [Julia](julia.md) packages
- [Development and synthetic tests](development.md)
- [Go API reference](https://pkg.go.dev/github.com/open-and-sustainable/jacquard)
- [Changelog](https://github.com/open-and-sustainable/jacquard/blob/main/CHANGELOG.md)

## Open science

Rules are explicit, and findings are inspectable. The project uses the
[Apache License 2.0](https://github.com/open-and-sustainable/jacquard/blob/main/LICENSE).

## Citation

> Boero, R. Jacquard - Deterministic evidence checking for AI-assisted knowledge synthesis. Software. [GitHub](https://github.com/open-and-sustainable/jacquard).

Machine-readable [citation metadata](https://github.com/open-and-sustainable/jacquard/blob/main/CITATION.cff)
is maintained with the source.
