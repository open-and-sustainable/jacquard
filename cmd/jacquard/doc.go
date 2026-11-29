// Command jacquard checks extracted claims, audits filtering by size, and validates JSON.
//
// # Commands
//
// The check and audit-sizes commands read a JSON request and return an ok/report
// or ok/error envelope. With -jsonl, they process one independent request per
// line, preserving input order and continuing after malformed records.
//
// The validate command reads one JSON value from stdin and writes a JSON result
// containing valid, issues, and an optional configuration error. The schema
// command writes an embedded draft-07 schema. Both accept -type, with input as
// the default. Supported types are input, output, funnel_input,
// and funnel_output.
//
// # Exit status
//
// Exit status 0 indicates a produced report, successful validation, or schema
// display. A negative evidence finding is a report. Status 1 indicates an
// operation failure or invalid JSON instance; status 2 indicates an invocation,
// configuration, or I/O error. Usage diagnostics go to stderr.
//
// # Example usage
//
//	jacquard check < test/fixtures/check_input.json
//	jacquard audit-sizes < test/fixtures/funnel_input.json
//	jacquard schema -type funnel_output
package main
