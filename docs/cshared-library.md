---
title: C-Shared Library
layout: default
---

# C-shared library

The C exports run document checks, compute size audits, and validate JSON
interfaces using the same operations as native Go callers and the CLI.

Download native libraries and matching C headers from
[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases).
Each release includes Linux amd64/arm64, macOS amd64/arm64, and Windows amd64 builds,
alongside the CLI executables. Release downloads are retained independently of
Actions artifacts. The shared-library source is in `utils/sharedlib/`.

## Build

From the repository root, with Go and a C compiler:

```sh
mkdir -p dist
go build -buildmode=c-shared -o dist/jacquard.so ./utils/sharedlib
```

Use `.dylib` on macOS or `.dll` on Windows. Go generates the corresponding
`jacquard.h`; distribute the header with the library. Release CI is configured to
build native libraries and headers when a release is published.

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

```c
#include <stdio.h>
#include "jacquard.h"

int main(void) {
    char *result = RunCheck("{}");
    puts(result);
    FreeCString(result);
    return 0;
}
```

## Python

Preserve the returned pointer with `c_void_p`; automatic conversion to Python bytes
would lose the pointer that must be freed.

```python
import ctypes
from pathlib import Path

lib = ctypes.CDLL(str(Path("dist/jacquard.so").resolve()))
lib.RunCheck.argtypes = [ctypes.c_char_p]
lib.RunCheck.restype = ctypes.c_void_p
lib.FreeCString.argtypes = [ctypes.c_void_p]
lib.FreeCString.restype = None

data = Path("test/fixtures/check_input.json").read_bytes()
ptr = lib.RunCheck(data)
try:
    print(ctypes.string_at(ptr).decode("utf-8"))
finally:
    lib.FreeCString(ptr)
```

## Synthetic FFI smoke test

```sh
python3 test/shared_library_test.py dist/jacquard.so
```
