# Jacquard Changelog

This file records notable changes to Jacquard.
Releases use semantic versioning as in `MAJOR.MINOR.PATCH`.

## Change entries

- Added: New features.
- Changed: Changes in existing functionality.
- Deprecated: Once-stable features scheduled for removal.
- Removed: Removed features.
- Fixed: Bug fixes.
- Security: Vulnerability fixes.

## [Unreleased]

### Added

- Python `jacquard_py`, R `jacquard`, and Julia `Jacquard` packages with bundled
  native-library delivery, parsed reports, exact JSON access, structural validators,
  synthetic installation tests, and language-specific usage guides.
- Common-version checks, native-download SHA-256 verification, platform Python
  wheels, and R/Julia bundles attached to GitHub Releases.
- R-universe and Julia General distribution setup, with CI covering package-manager
  installation and versioned native downloads.
- Automated PyPI publication of the tested Python wheels from stable GitHub releases.

- Schema and semantic validation for text, category, count, amount, and note claims,
  with caller-defined field mappings, shared evidence, and record rules.
- Exact quote matching with byte and Unicode code-point spans, overlapping
  occurrences, and deterministic mismatch diagnoses.
- Text and numeric value-support checks, arbitrary-precision English count
  readings, and optional USD amount readings in integer cents.
- Per-claim evidence statuses and summaries, canonical JSON reports, SHA-256
  contract and language-table identities, and build-derived software versions.
- Population-size audits with nearest-rank deciles, missing/unparsed/zero buckets,
  distinct-item counting, and complete stage/field/bucket reports.
- Go library, JSON APIs, command-line tools with JSON Lines support, and C exports.
- JSON interface schemas and standalone validation helpers.
- Synthetic computed-report tests, cross-platform native C/CLI parity checks,
  and executable Go examples.
- User and API documentation, citation metadata, and Apache-2.0 licensing.
- Native CLI executables, shared libraries, and C headers attached to GitHub
  Releases for Linux amd64/arm64, macOS amd64/arm64, and Windows amd64.
