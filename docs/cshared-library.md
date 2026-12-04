---
title: C-Shared Library
layout: default
---

# C-shared library

The C exports verify evidence, compute size audits, and validate JSON
interfaces using the same operations as native Go callers and the CLI.

## Installation

Download the shared library and matching C header for your platform from
[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases).
For example, on Linux amd64 use `jacquard_linux_amd64.so` with
`jacquard_linux_amd64.h` from the same release. The other targets are Linux arm64,
macOS amd64/arm64, and Windows amd64.

## Exported functions

- `RunCheck(input)`
- `RunAuditSizes(input)`
- `RunValidationInput(input)`
- `RunValidationOutput(input)`
- `RunValidationFunnelInput(input)`
- `RunValidationFunnelOutput(input)`
- `FreeCString(result)`

`RunCheck` and `RunAuditSizes` accept one NUL-terminated UTF-8 JSON request and
return an owned JSON envelope: `{"ok":true,"report":...}` on operation success,
or `{"ok":false,"error":{"code":...,"message":...}}` on failure. Negative
evidence findings appear in the report. NULL inputs return `invalid_request`.
Reports use canonical JSON with precise numeric values. Document reports include
the contract and language-table content hashes.

Each validation function accepts one NUL-terminated UTF-8 JSON string and returns an
owned NUL-terminated JSON string. Results contain `valid` and
`issues`, plus `error` for an unavailable schema or invalid invocation. NULL inputs
produce a JSON error. No diagnostic text is printed by the library.

**Free each result exactly once with `FreeCString`.** Input buffers remain owned by
the caller. `FreeCString(NULL)` is safe. Keep the library loaded until its returned
strings have been freed.

## C

Save this as `example.c` alongside the Linux amd64 downloads. The empty request
demonstrates how to read and free a native error response.

```c
#include <stdio.h>
#include "jacquard_linux_amd64.h"

int main(void) {
    char *result = RunCheck("{}");
    puts(result);
    FreeCString(result);
    return 0;
}
```

Compile and run from the same directory.

```sh
cc example.c ./jacquard_linux_amd64.so -o example
./example
```

## Python

The [Python package](python.md) wraps this interface. For a direct call with
`ctypes`, place the shared library and the
[synthetic checker request](https://raw.githubusercontent.com/open-and-sustainable/jacquard/main/test/fixtures/check_input.json)
in the working directory and save the request as `check_input.json`.

Preserve the returned pointer with `c_void_p`; automatic conversion to Python bytes
would lose the pointer that must be freed.

```python
import ctypes
from pathlib import Path

lib = ctypes.CDLL(str(Path("jacquard_linux_amd64.so").resolve()))
lib.RunCheck.argtypes = [ctypes.c_char_p]
lib.RunCheck.restype = ctypes.c_void_p
lib.FreeCString.argtypes = [ctypes.c_void_p]
lib.FreeCString.restype = None

data = Path("check_input.json").read_bytes()
ptr = lib.RunCheck(data)
try:
    print(ctypes.string_at(ptr).decode("utf-8"))
finally:
    lib.FreeCString(ptr)
```

## Build

To build from a checkout, use Go and a C compiler from the repository root.

```sh
mkdir -p dist
go build -buildmode=c-shared -o dist/jacquard.so ./utils/sharedlib
```

Use `.dylib` on macOS or `.dll` on Windows. Go generates the corresponding
`jacquard.h` alongside the library.

## Synthetic FFI smoke test

From the repository root, run the test against a local build.

```sh
python3 test/shared_library_test.py dist/jacquard.so
```
