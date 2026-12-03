---
title: Schemas & Validation
layout: default
---

# Schemas and validation

`internal/validation/schemas/` contains embedded draft-07 schemas for four interfaces:

| Type | Go type | Validator |
| --- | --- | --- |
| `input` | `jacquard.Input` | `jacquard.ValidateInput` |
| `output` | `jacquard.Output` | `jacquard.ValidateOutput` |
| `funnel_input` | `jacquard.FunnelInput` | `jacquard.ValidateFunnelInput` |
| `funnel_output` | `jacquard.FunnelOutput` | `jacquard.ValidateFunnelOutput` |

Import `github.com/open-and-sustainable/jacquard` for every type and function above.
The schema files are internal data exposed through `jacquard.Schema`.

Each validator takes one JSON string. `jacquard.Validate(instance, kind)` selects
the interface explicitly; an unknown kind returns an error. Retrieve a fresh
schema copy with `jacquard.Schema("input")`.

## Two validation layers

Interface validation checks whether a request or report conforms to its JSON
interface schema. Extraction schema validation checks the extracted data itself
against the caller's embedded schema. Use
`jacquard.ValidateJSON(input.Extraction, input.Contract.Schema)` to run that schema
validation on its own.

## Evidence verification

`jacquard.Check` applies the extraction schema and claim rules and verifies evidence
against the supplied source text. An extracted count of five can meet the schema's
integer constraint while the cited quote says `three volunteers`. The evidence
report records the unsupported value as a claim status and a contract issue.
Extraction schema failures also appear in the report. Malformed verification
requests return operation errors. See the [verification contract](checker-contract.md)
for how to read the results.

## Explicit schema validation

`jacquard.ValidateJSON(instance, schema)` returns sorted `jacquard.Issue`
values and an error for an unusable schema. Malformed instance JSON is an
`invalid_json` finding. Valid instances return a non-null empty issue slice.

Schema compilation is restricted to the supplied schema. Local `$ref` references
work; attempts to load a file or URL are rejected by the schema loader. Numbers are
decoded without a floating-point conversion. Issue paths preserve property names
containing dots and escape slashes and tildes as JSON Pointer tokens.
