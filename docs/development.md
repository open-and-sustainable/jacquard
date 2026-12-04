---
title: Development
layout: default
---

# Development

## Repository layout

The public Go API is exposed by the root `jacquard` package:

| Path | Purpose |
| --- | --- |
| `jacquard.go` | Public entry point: exported types and functions |
| `internal/contract/` | Document, claim, report, and audit data types |
| `internal/checker/` | Claim selection, semantic rules, quote matching, and value support |
| `internal/checker/language/` | English number, phrase, currency, and typography rules |
| `internal/audit/` | Size cutoffs, population rules, and retention counts |
| `internal/jsonutil/` | Precise JSON decoding and canonical serialization |
| `internal/transport/` | Operation envelopes shared by CLI and C callers |
| `internal/buildinfo/` | Software version included in reports |
| `internal/validation/` | Validation implementation, schema loading, and unit tests |
| `internal/validation/schemas/` | Embedded JSON schema files |
| `cmd/jacquard/` | Evidence verification, size audits, JSON Lines, validation, and schema-display CLI |
| `utils/sharedlib/` | C exports and string ownership boundary |
| `utils/packages.py` | Common-version checks and native language-package builds |
| `python/` | Python package, platform-wheel hook, and installed-package tests |
| `r-package/` | R package, registered C bridge, help pages, and tests |
| `julia/Jacquard/` | Julia package, native install hook, and tests |
| `test/` | Public API examples, integration fixtures, and FFI smoke test |
| `docs/` | User/integrator/contributor guide using the GreenDoc theme |
| `.github/workflows/` | Go checks and native CLI/library release builds |

The root contains one Go source file, `jacquard.go`. It exposes the public API and
delegates to the internal packages. Unit tests sit beside the implementation;
public API examples and cross-package tests live in `test/`. The
[verification contract](checker-contract.md) defines the data formats and rules
for evidence verification and size audits.

## Go documentation

The entry point's package comment covers purpose, supported interfaces, behavior,
and usage. Public declarations document their inputs, outputs, errors, and ownership
where applicable. Internal packages include package comments. Go doc links connect
related types and functions.

Usage examples live under `test/` so `go test` compiles and executes them against
the public API. The package comment also includes a usage example. All test data
is synthetic.
Inspect the rendered documentation locally without publishing:

```sh
go doc .
go doc ValidateJSON
go test -run Example ./...
```

## Setup and checks

Use Go 1.26+ and a C compiler. Download dependencies once with `go mod download`.
Then run:

```sh
gofmt -w .
go vet ./...
go test -race ./...
go build -o bin/jacquard ./cmd/jacquard
go build -buildmode=c-shared -o dist/jacquard.so ./utils/sharedlib
python3 test/shared_library_test.py dist/jacquard.so bin/jacquard
```

Create `bin/` and `dist/` first when building manually. Build outputs are ignored.
CI uses `go-version-file: go.mod` so its toolchain follows the module's declared
minimum rather than a separately maintained version number.

## Synthetic testing

The test suite uses synthetic documents and populations stored in this repository.
It runs without credentials, model answers, private data, or an external corpus.
The [testing guide](testing.md) lists executable coverage and contract scenarios.

## Language packages and releases

`python3 utils/packages.py version` checks that `CITATION.cff`, Python's
`pyproject.toml`, R's `DESCRIPTION`, and Julia's `Project.toml` contain the same
release version. Update those four entries together and publish a GitHub release
from the tested commit with a tag of `v` followed by that version. The Go module
uses that tag, and the CLI and shared library include it in their reports.
Publishing starts the **Build Release Downloads** workflow.

To build packages from a native shared library, install Python build tools into
a virtual environment and run:

```sh
python -m pip install build hatchling
# Linux wheel repair also requires auditwheel and patchelf.
python utils/packages.py build --library dist/jacquard.so
```

Use a fresh output directory (`--output` overrides `dist/packages`). The builder
creates a platform wheel, an R source bundle, a Julia archive, and a native-library
SHA-256 file under `dist/packages/release/`. Each package includes the same native
library and Apache license. Linux wheels are checked and repaired for glibc 2.34+.
R source bundles include the native library and compile only the R bridge.

CI installs the produced Python wheel, builds and installs the R source package
with `R CMD build` and `R CMD INSTALL`, and installs the Julia subdirectory with
`Pkg.add`. The R and Julia installers exercise the versioned library and checksum
download using local release files. Python and Julia run on all five native
targets. R runs on Linux amd64, macOS amd64/arm64, and Windows amd64. Package tests
use synthetic fixtures and run locally after installation. The release workflow
attaches these bundles permanently alongside the CLI, library, and header.

### Registry distribution

The release workflow publishes `jacquard_py` to PyPI after all stable release
builds succeed. It downloads the tested wheels from the GitHub release, validates
their metadata, and uses Twine with the repository Actions secret `PYPI_API_TOKEN`.
The first upload creates the PyPI project. After that upload, replace the
bootstrap token with a token scoped to `jacquard_py` and revoke the bootstrap token.

The R-universe [organization registry](https://github.com/open-and-sustainable/open-and-sustainable.r-universe.dev)
uses `r-package` as the package subdirectory. Merge the
[registry entry](https://github.com/open-and-sustainable/open-and-sustainable.r-universe.dev/pull/1)
after the first release's native downloads and checksums are attached. R-universe
tracks the latest published release and builds the source and binary distributions
from it.

The organization's [JuliaRegistrator installation](https://github.com/apps/juliateam-registrator)
covers Jacquard. After the release workflow uploads all native assets, it
compares the Julia source on the default branch with the tagged package and
posts the registration request to [issue #1](https://github.com/open-and-sustainable/jacquard/issues/1).
JuliaRegistrator replies there with the General registry PR.

If the Julia package source on the default branch differs from the release, post
`@JuliaRegistrator register subdir=julia/Jacquard` on the tagged release commit
after the assets are available. General reviews and indexes the package
independently. The package subdirectory includes its Apache license.

## Documentation

Configure the site title, description, navigation, colors, and artwork paths in
`docs/_config.yml`. The site uses the `open-and-sustainable/greendoc_theme` theme
with a local layout in `docs/_layouts/default.html`.

The [Documentation Pages workflow](publishing.md) builds `docs/` from `main`
and publishes the generated artifact to GitHub Pages.

## Changelog and citation metadata

Use these categories in `CHANGELOG.md`: Added, Changed, Deprecated, Removed, Fixed,
and Security. Keep pending changes under `[Unreleased]`. At release time, move
them to `[MAJOR.MINOR.PATCH] - YYYY-MM-DD`,
record the actual release date, and start a new unreleased entry.

Keep `CITATION.cff`, the README citation, and the documentation home-page citation
consistent. The CFF records the title, author, ORCID, affiliation, repository,
documentation URL, abstract, keywords, license, and common package version. Add release date,
DOI, and the DOI identifier entry when those values exist. The Go API reference
is generated from source comments and executable examples when the module is
published and indexed by pkg.go.dev.
