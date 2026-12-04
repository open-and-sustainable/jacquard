---
title: Julia
layout: default
---

# Julia

`Jacquard` provides evidence verification, size audits, and interface validation using
the native library. The Julia package shares the main Jacquard release version.

## Installation

For a release registered in [General](https://github.com/JuliaRegistries/General),
install Jacquard with Julia's package manager.

```julia
using Pkg
Pkg.add("Jacquard")
```

Use Julia 1.10 or later on Linux amd64/arm64, macOS amd64/arm64, or Windows amd64.
During installation, Pkg fetches the matching Jacquard shared library and the
package verifies its SHA-256 checksum. Linux native builds target Ubuntu 24.04.

You can also install a tagged [GitHub release](https://github.com/open-and-sustainable/jacquard/releases)
directly with Pkg before it is indexed in General. Set `rev` to the published
release tag.

```julia
Pkg.add(url="https://github.com/open-and-sustainable/jacquard.git",
        subdir="julia/Jacquard", rev="v<release-version>")
```

## Verify claims and audit retention
{: #check-and-audit }

```julia
using Jacquard

report = check(read("check_input.json", String))
println(report["summary"])

audit = audit_sizes(read("funnel_input.json", String))
println(audit["cutoffs"])
```

The repository's `test/fixtures/` contains these synthetic examples. Both
operations accept a dictionary or JSON string and return parsed reports.
`Jacquard.OperationError` reports invalid requests and contracts, with `code`
and `message` fields. Unsupported claims appear as findings in successful reports.
JSON.jl preserves large JSON integers as `BigInt`; pass large integer values as
`BigInt` or exact JSON literals rather than floating-point values.

## Validation and exact JSON

`validate_input`, `validate_output`, `validate_funnel_input`, and
`validate_funnel_output` return structural-validation results with `valid` and
`issues`. Use `check` to validate an extraction against its contract and verify
its evidence against the source text.

Every operation has a `_json` counterpart accepting and returning UTF-8 JSON
strings. `check_json` and `audit_sizes_json` return the exact native envelope
with `ok` and either `report` or `error`; validation results have `valid` and
`issues`. Raw calls preserve canonical serialization. The loader copies and
frees each native result and retains the library for the process lifetime.

## Development

From a checkout, set `JACQUARD_LIBRARY_PATH` to an existing native-library file,
then install and test the source package:

```julia
using Pkg
Pkg.develop(path="julia/Jacquard")
Pkg.build("Jacquard")
Pkg.test("Jacquard")
```

Without a bundled library or development override, the build hook retrieves the
exact matching GitHub release library and verifies its SHA-256 checksum. Evidence
verification and size audits run locally without network or model services.
