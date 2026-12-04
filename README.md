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
[verification contract](docs/checker-contract.md) for the rules and report formats.

## Installation

| Interface | Install a release | Guide |
| --- | --- | --- |
| Go | `go get github.com/open-and-sustainable/jacquard@latest` | [Go library](docs/getting-started.md) |
| Python | `python -m pip install jacquard_py` from PyPI | [Python](docs/python.md) |
| R | Install `jacquard` from the organization's R-universe | [R](docs/r.md) |
| Julia | `Pkg.add("Jacquard")` from Julia General | [Julia](docs/julia.md) |
| CLI | Download the executable for your platform from GitHub Releases | [Command line](docs/command-line.md) |
| C | Download the shared library and matching header from GitHub Releases | [C shared library](docs/cshared-library.md) |

[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases)
keeps the native files and language package bundles attached to each version.
For source builds, see the [development guide](docs/development.md).

## Go library

Import the library:

```go
import "github.com/open-and-sustainable/jacquard"
```

Use `jacquard.Check(input)` for evidence verification and `jacquard.AuditSizes(input)`
for population audits. `CheckJSON` and `AuditSizesJSON` accept JSON requests and
return canonical report JSON. See the [Go usage example](docs/getting-started.md)
for a complete program. Schema helpers and interface validators are also available.

## Documentation

- [User guide](https://open-and-sustainable.github.io/jacquard/)
- [Verification contract](docs/checker-contract.md)
- [Schemas and validation](docs/schemas-validation.md)
- [C-shared library](docs/cshared-library.md)
- [Development and testing](docs/development.md)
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

> Boero, R. Jacquard - Deterministic evidence verification for AI-assisted knowledge synthesis. Software. [GitHub](https://github.com/open-and-sustainable/jacquard).

Machine-readable citation metadata is in [CITATION.cff](CITATION.cff).
