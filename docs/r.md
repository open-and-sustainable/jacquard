---
title: R
layout: default
---

# R

The `jacquard` package provides evidence verification, size audits, and interface
validation through the native Jacquard library. It shares the main release version.

## Installation

Download `jacquard_<version>_r_<platform>.tar.gz` for your platform from
[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases).
Install `jsonlite` and `digest`, then the local source bundle:

```r
install.packages(c("jsonlite", "digest"))
install.packages("jacquard_<version>_r_<platform>.tar.gz",
                 repos = NULL, type = "source")
```

Use R 4.1 or later and a C compiler compatible with R (Rtools on Windows, Xcode
Command Line Tools on macOS). Installation compiles the small R interface; the
bundle includes the Go shared library, so Go is unnecessary. Native targets are
Linux amd64/arm64, macOS amd64/arm64, and Windows amd64. Use a bundle compatible
with your operating-system release. Linux release builds target Ubuntu 24.04.
The source bundles are GitHub downloads and require no CRAN listing.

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
