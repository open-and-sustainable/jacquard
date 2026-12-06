# Jacquard

<img src="docs/assets/jacquard_logo.png" alt="Jacquard logo" width="180">

Deterministic evidence verification for AI-assisted knowledge synthesis.

[![Go Reference](https://pkg.go.dev/badge/github.com/open-and-sustainable/jacquard.svg)](https://pkg.go.dev/github.com/open-and-sustainable/jacquard)
[![Documentation](https://img.shields.io/badge/docs-GitHub%20Pages-342777)](https://open-and-sustainable.github.io/jacquard/)

## About

Jacquard is open science software that verifies extracted claims against their
source documents. It validates extractions against schemas and claim rules, locates
quotes verbatim, and reports whether each quote supports the extracted text or
number under the configured rules. Size audits show how many items of each size
survive successive filtering stages.

The Go library, CLI, C shared library, and Python, R, and Julia packages use the
same rules and produce reproducible reports. See the
[verification contract](https://open-and-sustainable.github.io/jacquard/checker-contract.html)
for the rules and report formats.

## Installation

| Interface | Install a release | Guide |
| --- | --- | --- |
| Go | `go get github.com/open-and-sustainable/jacquard@latest` | [Go library](https://open-and-sustainable.github.io/jacquard/getting-started.html) |
| Python | `python -m pip install jacquard_py` from [PyPI](https://pypi.org/project/jacquard-py/) | [Python](https://open-and-sustainable.github.io/jacquard/python.html) |
| R | Install `jacquard` from [R-universe](https://open-and-sustainable.r-universe.dev/jacquard) | [R](https://open-and-sustainable.github.io/jacquard/r.html) |
| Julia | `Pkg.add("Jacquard")` from Julia General | [Julia](https://open-and-sustainable.github.io/jacquard/julia.html) |
| CLI | Download the executable for your platform from GitHub Releases | [Command line](https://open-and-sustainable.github.io/jacquard/command-line.html) |
| C | Download the shared library and matching header from GitHub Releases | [C shared library](https://open-and-sustainable.github.io/jacquard/cshared-library.html) |

[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases)
keeps the native files and language package bundles attached to each version.
For source builds, see the [development guide](https://open-and-sustainable.github.io/jacquard/development.html).

## Go library

Import the library:

```go
import "github.com/open-and-sustainable/jacquard"
```

Use `jacquard.Check(input)` for evidence verification and `jacquard.AuditSizes(input)`
for population audits. `CheckJSON` and `AuditSizesJSON` accept JSON requests and
return canonical report JSON. The [Go usage example](https://open-and-sustainable.github.io/jacquard/getting-started.html#check-extracted-claims)
shows a complete program. Schema helpers and interface validators are also available.

## Documentation

- [User guide](https://open-and-sustainable.github.io/jacquard/)
- [Verification contract](https://open-and-sustainable.github.io/jacquard/checker-contract.html)
- [Schemas and validation](https://open-and-sustainable.github.io/jacquard/schemas-validation.html)
- [C-shared library](https://open-and-sustainable.github.io/jacquard/cshared-library.html)
- [Development and testing](https://open-and-sustainable.github.io/jacquard/development.html)
- [Go API reference](https://pkg.go.dev/github.com/open-and-sustainable/jacquard)
- [Changelog](CHANGELOG.md)

## Testing

The test suite uses synthetic documents, extractions, populations, and expected
findings. Tests require no models, credentials, external corpora, or network calls.
Go downloads pinned build dependencies during setup; the test suite runs offline.

## Authors and contributions

Riccardo Boero — [ribo@nilu.no](mailto:ribo@nilu.no).
See [contribution guidelines](docs/CONTRIBUTING.md) and the
[code of conduct](docs/CODE_OF_CONDUCT.md).

## License

Apache License 2.0. See [LICENSE](LICENSE).

## Citation

> Boero, R. (2026). *Jacquard - Deterministic evidence verification for AI-assisted knowledge synthesis*. Zenodo. [10.5281/zenodo.24832663](https://doi.org/10.5281/zenodo.24832663)

Machine-readable citation metadata is in [CITATION.cff](CITATION.cff).
