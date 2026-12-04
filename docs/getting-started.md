---
title: Getting Started
layout: default
---

# Getting started

## Choose an interface

- For [Python](python.md), [R](r.md), or [Julia](julia.md), install the released
  package using the language's package manager.
- For the [command line](command-line.md) or [C shared library](cshared-library.md),
  download the files for your platform from GitHub Releases.
- For Go, add Jacquard to your application module as shown below.

## Install the Go library

Use Go 1.26 or later. Run this command in your application module.

```sh
go get github.com/open-and-sustainable/jacquard@latest
```

## Verify extracted claims
{: #check-extracted-claims }

`CheckJSON` reads a document, extraction, and contract. It validates the extraction,
verifies quoted evidence against the source, and returns a canonical report.
Invalid requests return an error. Unsupported claims appear as findings in the report.

Save the [synthetic checker request](https://raw.githubusercontent.com/open-and-sustainable/jacquard/main/test/fixtures/check_input.json)
as `check_input.json` next to your Go program.

```go
package main

import (
    "os"

    "github.com/open-and-sustainable/jacquard"
)

func main() {
    data, err := os.ReadFile("check_input.json")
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

The example contains five claims. Its report has `format.valid=true` and
`summary.supported=5`, with exact source spans, the literal count 3, and a USD
amount reading of 150000000 cents.

Use `Check(input)` to pass a typed `Input` and receive an `Output`. The
[command-line guide](command-line.md#verify-claims-and-audit-retention) runs
the same request with the release executable.

## Audit filtering by item size

Use `AuditSizes(input)` for typed populations or pass the
[synthetic audit request](https://raw.githubusercontent.com/open-and-sustainable/jacquard/main/test/fixtures/funnel_input.json)
to `AuditSizesJSON(data)` as JSON bytes.

The audit reports every stage/field/bucket cell, including zero counts, together
with the reference population's nearest-rank decile cutoffs.

## Next steps

See [schemas and validation](schemas-validation.md) for the difference between
interface validation, extraction schema validation, and evidence verification.
See the [C shared library guide](cshared-library.md) for exported functions and
memory ownership.
