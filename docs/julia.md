---
title: Julia
layout: default
---

# Julia

`Jacquard` provides evidence verification, size audits, and interface validation using
the native library. The Julia package shares the main Jacquard release version.

## Installation

Download and extract `Jacquard_<version>_julia_<platform>.tar.gz` from
[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases).
Keep the extracted directory, then install it from Julia:

```julia
using Pkg
Pkg.develop(path="/absolute/path/to/Jacquard")
Pkg.build("Jacquard")
```

Use Julia 1.10 or later. The archive includes the matching shared library, so
Go and a C compiler are unnecessary. Native targets are Linux amd64/arm64,
macOS amd64/arm64, and Windows amd64. Use an operating-system release compatible
with the native build (Ubuntu 24.04 for Linux). Installation uses the local
package path and requires no General registry listing for Jacquard. Pkg installs
the JSON dependency through its normal registry.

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
