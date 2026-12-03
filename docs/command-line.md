---
title: Command Line
layout: default
---

# Command line

Download the native executable for your platform from
[GitHub Releases](https://github.com/open-and-sustainable/jacquard/releases).
Filenames include the platform, such as `jacquard_linux_amd64` or
`jacquard_windows_amd64.exe`. On Linux and macOS, make the downloaded file executable
with `chmod +x`. Release downloads are retained independently of Actions artifacts.

The command's source is in `cmd/jacquard/`. Build it from a checkout with:

```sh
go build -o bin/jacquard ./cmd/jacquard
```

Use `check` to verify evidence for an extraction and `audit-sizes` to audit
retention by item size.

```sh
bin/jacquard check < test/fixtures/check_input.json
bin/jacquard audit-sizes < test/fixtures/funnel_input.json
```

Both commands write `{"ok":true,"report":...}` when they produce a report.
Unsupported evidence remains in the report and exits 0. Invalid requests or
contracts write `{"ok":false,"error":{"code":...,"message":...}}` and exit 1.
Invocation and I/O errors exit 2.

Use `-jsonl` for one request per line. Each line produces one envelope in input
order. Blank or malformed lines produce errors while later lines continue:

```sh
bin/jacquard check -jsonl < requests.jsonl
bin/jacquard audit-sizes -jsonl < populations.jsonl
```

The batch exit code is 1 if any operation failed, 0 if all operations produced
reports, or 2 for an invocation or I/O failure.

Validate one JSON value from stdin:

```sh
bin/jacquard validate -type input < test/fixtures/check_input.json
bin/jacquard validate -type funnel_input < test/fixtures/funnel_input.json
```

Print an embedded schema:

```sh
bin/jacquard schema -type output
```

The types are `input`, `output`, `funnel_input`, and `funnel_output`.
Validation writes `{"valid":true,"issues":[]}` on success. Invalid instances return
issues and exit 1. Unknown schema types, invocation errors, and I/O errors
exit 2. Successful validation and schema display exit 0. Diagnostic usage output
goes to stderr.

The [verification contract](checker-contract.md) defines evidence verification and audit
rules, data formats, and report semantics.
