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

Native CLI executables, C shared libraries, and C headers are available from
[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases).
These downloads stay attached to their release and are separate from temporary
Actions artifacts. The CLI and library source are included in this repository.

To build from source, use Go 1.26 or later. Building the optional shared library
also requires a C compiler. From this checkout:

```sh
go test ./...
go build -o bin/jacquard ./cmd/jacquard
```

Verify extracted claims and run a size audit using synthetic examples.

```sh
go run ./cmd/jacquard check < test/fixtures/check_input.json
go run ./cmd/jacquard audit-sizes < test/fixtures/funnel_input.json
```

## Go library

Import the library:

```go
import "github.com/open-and-sustainable/jacquard"
```

Use `jacquard.Check(input)` for evidence verification and `jacquard.AuditSizes(input)`
for population audits. `CheckJSON` and `AuditSizesJSON` accept JSON requests and
return canonical report JSON. See the [Go usage example](docs/getting-started.md)
for a complete program. Schema helpers and interface validators are also available.

## Python, R, and Julia

The consumer packages wrap the same native library and share its release version.

| Language | Package | Guide |
| --- | --- | --- |
| Python | `jacquard_py` | [PyPI installation and usage](docs/python.md) |
| R | `jacquard` | [R-universe installation and usage](docs/r.md) |
| Julia | `Jacquard` | [Julia package installation and usage](docs/julia.md) |

GitHub release bundles include the native library. Python wheels and Julia
archives need no compiler. R source bundles compile a small C interface using
R's build tools. All three packages expose evidence verification, size audits,
four structural validators, and exact JSON access. Package source and synthetic
tests live in `python/`, `r-package/`, and `julia/Jacquard/`.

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
