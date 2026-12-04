---
title: Command Line
layout: default
---

# Command line

## Installation

Download the native executable for your platform from
[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases).
Filenames include the platform, such as `jacquard_linux_amd64` or
`jacquard_windows_amd64.exe`. To use the examples below, save it as `jacquard` on
Linux and macOS or `jacquard.exe` on Windows. Run the commands from that directory.

On Linux and macOS, make the downloaded file executable.

```sh
chmod +x jacquard
```

For a source build, see the [development guide](development.md#setup-and-checks).

## Verify claims and audit retention

Save the synthetic [checker request](https://raw.githubusercontent.com/open-and-sustainable/jacquard/main/test/fixtures/check_input.json)
and [audit request](https://raw.githubusercontent.com/open-and-sustainable/jacquard/main/test/fixtures/funnel_input.json)
as `check_input.json` and `funnel_input.json` beside the executable.

Use `check` to verify evidence for an extraction and `audit-sizes` to audit
retention by item size.

```sh
./jacquard check < check_input.json
./jacquard audit-sizes < funnel_input.json
```

On Windows, use PowerShell 7.

```powershell
Get-Content -Raw -Encoding utf8 .\check_input.json | .\jacquard.exe check
Get-Content -Raw -Encoding utf8 .\funnel_input.json | .\jacquard.exe audit-sizes
```

Both commands write `{"ok":true,"report":...}` when they produce a report.
Unsupported evidence remains in the report and exits 0. Invalid requests or
contracts write `{"ok":false,"error":{"code":...,"message":...}}` and exit 1.
Invocation and I/O errors exit 2.

Use `-jsonl` for one request per line. Each line produces one envelope in input
order. Blank or malformed lines produce errors while later lines continue:

```sh
./jacquard check -jsonl < requests.jsonl
./jacquard audit-sizes -jsonl < populations.jsonl
```

The batch exit code is 1 if any operation failed, 0 if all operations produced
reports, or 2 for an invocation or I/O failure.

Validate one JSON value from stdin:

```sh
./jacquard validate -type input < check_input.json
./jacquard validate -type funnel_input < funnel_input.json
```

Print an embedded schema:

```sh
./jacquard schema -type output
```

The types are `input`, `output`, `funnel_input`, and `funnel_output`.
Validation writes `{"valid":true,"issues":[]}` on success. Invalid instances return
issues and exit 1. Unknown schema types, invocation errors, and I/O errors
exit 2. Successful validation and schema display exit 0. Diagnostic usage output
goes to stderr.

The [verification contract](checker-contract.md) defines evidence verification and audit
rules, data formats, and report semantics.
