---
title: Contributing
layout: default
---

# Contributing to Jacquard

Use Go 1.26 or later, clone the repository, and run `go mod download` followed by
`go test ./...`. A C compiler and Python 3 are needed for shared-library smoke tests.

Follow the [verification contract](checker-contract.md), document exported APIs, format
Go code with `gofmt`, and include focused tests for changed behavior. Keep the root
Go source limited to the public entry point in `jacquard.go`. Implementation belongs
under `internal/`, with unit tests beside it. Public API examples, integration
fixtures, and cross-interface tests live in `test/`.
All test data must be synthetic. Use fixed seeds for generated cases and never require
models, credentials, downloaded test data, or a private dataset.

Include package comments and public function comments describing parameters,
results, and errors. Keep executable synthetic examples under `test/`.
Document C string ownership at each exported entry
point. Preview Go documentation locally with `go doc`.

Before submitting, run the checks in [development](development.md). Describe the
problem, resulting behavior, and validation in a pull request. Interface/rule changes
need corresponding tests and a categorized `[Unreleased]` changelog entry.
Keep the README citation, documentation home-page citation, and `CITATION.cff`
consistent. Record the release date in the changelog and the release title in
the CFF message. Add Jacquard archive identifiers when they are assigned.

Participants follow the [code of conduct](CODE_OF_CONDUCT.md).
