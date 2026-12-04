---
title: R
layout: default
---

# R

The `jacquard` package provides evidence verification, size audits, and interface
validation through the native Jacquard library. It shares the main release version.

## Installation

For a release indexed by [R-universe](https://open-and-sustainable.r-universe.dev),
install `jacquard` and its dependencies with R's package manager.

```r
install.packages("jacquard", repos = c(
    "https://open-and-sustainable.r-universe.dev",
    "https://cloud.r-project.org"
))
```

Use R 4.1 or later on Linux amd64/arm64, macOS amd64/arm64, or Windows amd64.
R-universe binaries include the native library. When R installs from source,
it uses an R-compatible C compiler for the small interface and downloads the
matching released Jacquard library with a checksum. Linux native builds target
Ubuntu 24.04.

[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases)
also provides platform-specific R source bundles with the library included.
After installing `jsonlite` and `digest`, install the downloaded archive with
`install.packages(path, repos = NULL, type = "source")`.

## Verify claims and audit retention
{: #check-and-audit }

```r
library(jacquard)

request <- paste(readLines("check_input.json", encoding = "UTF-8"), collapse = "\n")
report <- check(request)
report$summary

population <- paste(readLines("funnel_input.json", encoding = "UTF-8"), collapse = "\n")
audit_sizes(population)$cutoffs
```

The repository's `test/fixtures/` contains these synthetic input examples.
Both operations accept a list or JSON string and return report lists. Invalid
requests or contracts signal `jacquard_error`, with a `code` field.
Unsupported evidence remains a finding in a successful report.

R doubles cannot represent every large integer. Parsed results retain integers
beyond the exact double range as decimal strings. Supply requests with large
integer literals as JSON strings, since converting a rounded R double to JSON
cannot recover its original value. `check_json` and `audit_sizes_json` return
the unchanged native JSON envelope (`ok` and either `report` or `error`) and
preserve every numeric literal.

## Validation

`validate_input`, `validate_output`, `validate_funnel_input`, and
`validate_funnel_output` return lists with `valid` and `issues`. Each has a
`_json` counterpart accepting and returning JSON strings. These functions check
interface structure. Use `check` to validate an extraction against its contract
and verify its evidence against the source text. R's `?check` and
`?validate_input` describe the exported functions.

## Development

Build the native shared library as described in [development](development.md),
then set `JACQUARD_LIBRARY_PATH` to its absolute path before installing:

```sh
R CMD INSTALL r-package
Rscript r-package/tests/api.R
```

The installation hook copies the override into the package. Without a bundled
library or override, it downloads the exact matching release and verifies its
SHA-256 checksum. Calls run locally without downloads. The R bridge copies and
frees returned native strings and keeps the library loaded for the process lifetime.
