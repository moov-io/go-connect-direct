## Unreleased

BUG FIXES

- Parse all reports in the input. Before, the parser stopped at the first end separator and dropped the records of later reports. Text between reports is ignored. Header rows apply only to the next report
- Read header rows and records from trimmed lines. Before, uniformly indented input gave incorrect fields, and a warning code became 0
- Return an error for an incomplete Type "P" record, with and without a header row. Before, the parser skipped the record or returned it with code 0. STEPNAME and FDBK can be blank
- Return an error for an incomplete Type "X" record. Before, the parser skipped the record
- Match only full separator lines. A start separator has six or more hyphens only. An end separator has six or more equals signs only. A message that contains `------` or `======` stays part of its record

DOCUMENTATION

- State that the input must include the full header lines. Add the header lines and the expected output to the example
- Explain the difference between `Type` and `ID.Category`
- Add a shell command that saves `sel stat` output in a file

## v0.3.0 (Released 2026-12-02)

IMPROVEMENTS

- Parse Type "X" (external) summary records from the `APP DESC USID NODENAME CCOD MSGID` header
- Parse process fields from the `PNAME PNUMBER STEPNAME CCOD FDBK MSGID` header positions, and add `StepName` and `Feedback`
- Add `ParseCCodeIn` so callers can apply the node's time location
- Add record IDs `XIPT`, `RNCF`, `FIOX`, `XCPS`, `SCPA`, `XSMG` and `LSMI`
- Add the `RecordCategory` type alias for `RecordCategoy`. The old name remains
- Make the completion code values constants

BUG FIXES

- Return an error when no summary records are parsed, including detail-format input
- `LookupRecordID` returns a copy, including for codes that start with `QC`

BUILD

- Replace the makefile with `build`, `test` and `check` targets. `make check` no longer uses wasm or the ach module
- Update the Go dependencies to their latest versions

DOCUMENTATION

- Document `ByCodes`, including that it returns only Type "P" records
- Document field meanings, continuation lines, `sel stat` capture, and "Go 1.25+". Add this changelog

## v0.2.1 (Released 2026-02-05)

IMPROVEMENTS

- Parse Type "E" event records in summary statistics
- Add a Type field on `SummaryStat`
- `ByCodes` returns only Type "P" records

## v0.2.0 (Released 2026-02-05)

IMPROVEMENTS

- Rename `ByCode` to `ByCodes` and accept more than one completion code

## v0.1.0 (Released 2026-02-05)

This is the initial release of `go-connect-direct`. It parses Connect:Direct `sel stat` summary output and looks up record IDs.
