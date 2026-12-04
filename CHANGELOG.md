# Jacquard Changelog

## [0.1.0] - 2026-12-04

### Added

- Validation of JSON interfaces and caller-defined extraction rules for text,
  categories, counts, amounts, and notes.
- Verbatim quote matching with source offsets and mismatch diagnoses, literal
  value checks, arbitrary-precision English counts, and optional USD readings.
- Reproducible evidence reports with per-claim findings, summary counts, canonical
  JSON, and hashes of the rules used.
- Retention audits by filtering stage and item-size decile, with separate buckets
  for missing, unparsed, and zero measurements.
- A Go library, CLI, C shared library, and Python, R, and Julia packages, with
  native downloads and installation guides.
