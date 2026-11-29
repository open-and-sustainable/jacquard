---
title: Getting Started
layout: default
---

# Getting started

## Requirements

Use Go 1.26 or later. A C compiler is required to build the shared library.
The library needs no model service or credentials.

From a checkout, download the pinned Go dependencies and run the synthetic suite:

```sh
go mod download
go test ./...
```

## Check extracted claims

`CheckJSON` reads a document, extraction, and contract and returns a canonical
evidence report. Invalid requests return an error; unsupported claims produce
findings in the report.

```go
package main

import (
    "os"

    "github.com/open-and-sustainable/jacquard"
)

func main() {
    data, err := os.ReadFile("test/fixtures/check_input.json")
    if err != nil {
        panic(err)
    }
    report, err := jacquard.CheckJSON(data)
    if err != nil {
        panic(err)
    }
    os.Stdout.Write(append(report, '\n'))
}
```

Run the equivalent CLI:

```sh
go run ./cmd/jacquard check < test/fixtures/check_input.json
```

The example contains five claims. Its report has `format.valid=true` and
`summary.supported=5`, with exact source spans, the literal count 3, and a USD
amount reading of 150000000 cents.

Use `Check(input)` to pass a typed `Input` and receive an `Output`.

## Audit filtering by item size

Use `AuditSizes(input)` for typed populations or `AuditSizesJSON(data)` for JSON:

```sh
go run ./cmd/jacquard audit-sizes < test/fixtures/funnel_input.json
```

The audit reports every stage/field/bucket cell, including zero counts, together
with the reference population's nearest-rank decile cutoffs.

## Next steps

Read [schemas and validation](schemas-validation.md) for the distinction between
request validation and extraction validation, and [C-shared library](cshared-library.md)
for exported functions and memory ownership.
