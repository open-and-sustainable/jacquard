---
title: Python
layout: default
---

# Python

`jacquard_py` provides evidence verification, size audits, and interface validation
through the native Jacquard library. The Python package and the Go, R, and Julia
interfaces share one release version.

## Installation

Download the wheel matching your platform from
[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases), then
install the downloaded file:

```sh
python -m pip install ./jacquard_py-<version>-py3-none-<platform>.whl
```

Use Python 3.10 or later. Wheels include the shared library; Go and a C compiler
are unnecessary. Targets are Linux amd64/arm64 (glibc 2.34+), macOS amd64/arm64,
and Windows amd64. The wheel's platform tag states its macOS minimum.
These instructions use GitHub release downloads; they do not require a PyPI listing.

## Verify claims and audit retention
{: #check-and-audit }

```python
import json
from pathlib import Path
import jacquard_py

request = json.loads(Path("check_input.json").read_text(encoding="utf-8"))
report = jacquard_py.check(request)
print(report["summary"])

audit = jacquard_py.audit_sizes(Path("funnel_input.json").read_text(encoding="utf-8"))
print(audit["cutoffs"])
```

Copy the synthetic examples from `test/fixtures/check_input.json` and
`test/fixtures/funnel_input.json` in the repository. Both functions accept a
dictionary or a JSON string. They return dictionaries and raise
`jacquard_py.OperationError` for invalid requests or contracts. The exception has
`code` and `message` attributes. Unsupported claims appear as findings in a
successful report.

Python integers preserve exact count and amount values. Avoid converting them to
floating-point numbers before submitting a request.

## Validation and exact JSON

`validate_input`, `validate_output`, `validate_funnel_input`, and
`validate_funnel_output` return dictionaries containing `valid` and `issues`.
They validate interface structure. Use `check` to validate an extraction against
its contract and verify its evidence against the source text.

All six operations have a `_json` counterpart accepting a JSON string and
returning the exact native UTF-8 JSON string. `check_json` and `audit_sizes_json`
return the [C operation envelope](cshared-library.md): `ok` with either `report`
or `error`. They preserve canonical serialization. Validation JSON results have
`valid` and `issues`. Calls run locally without network or model services.

## Development

From the repository root, build the native library and install the Python source:

```sh
mkdir -p dist
go build -buildmode=c-shared -o dist/jacquard.so ./utils/sharedlib
export JACQUARD_LIBRARY_PATH="$PWD/dist/jacquard.so"
python -m pip install ./python
python python/tests/test_api.py
```

On Windows use a `.dll`; on macOS use a `.dylib`. Set the environment variable to
the absolute native-library path using your shell's syntax. The loader supports
this override for development and otherwise loads the bundled library. It copies
and frees each native result and retains the library for the process lifetime.
Source installation without an override retrieves the matching release library
and verifies its SHA-256 checksum during the wheel build.
