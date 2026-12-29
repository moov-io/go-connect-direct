## moov-io/go-connect-direct

[![GoDoc](https://pkg.go.dev/badge/github.com/moov-io/go-connect-direct?status.svg)](https://pkg.go.dev/github.com/moov-io/go-connect-direct)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/go-connect-direct)](https://goreportcard.com/report/github.com/moov-io/go-connect-direct)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Overview

`go-connect-direct` is a Go library that parses the summary output of the IBM Sterling Connect:Direct `sel stat` command. It does not submit processes, transfer files, or talk to a Connect:Direct node.

The `parser` package reads summary statistics text and returns structured records. Each record includes a record ID, a log time, a description, a process number when present, a completion code when present, and a message ID when present.

Use this package to inspect captured `sel stat` output and to find failed sends (completion codes 8 and 16).

Key features:

- Parses summary log lines into a `SummaryStats` value
- Looks up record IDs for Connect:Direct events and processes
- Handles completion codes: Success (0), Warning (4), Error (8), Catastrophic Error (16)
- Categorizes records as Event, Process, or External Source

The module requires Go 1.25 or later.

## Installation

To install the package, use Go modules:

```bash
go get github.com/moov-io/go-connect-direct
```

## Capture of `sel stat` output

The parser accepts the summary form of `sel stat` (`detail=no`, the default). It does not parse the detail form (`sel stat ... detail` or `detail=yes`). When the input contains no summary records, `ParseCCode` returns an error.

On a UNIX node, run the `direct` CLI and capture the command output:

```bash
echo "sel stat ccode(ge,0) pnumber=18;" | direct
```

Save the command output in a file:

```bash
echo "sel stat ccode(ge,0) pnumber=18;" | direct > stats.txt
```

Or use the interactive CLI:

```
Direct> sel stat ccode(ge,0) pnumber=18;
```

Pass the captured text to `ParseCCode` or `ParseCCodeIn`.

## Usage

Import the package in your Go code:

```go
import "github.com/moov-io/go-connect-direct/parser"
```

### Parsing Log Input

The primary function is `ParseCCode(input string) (SummaryStats, error)`. Dates are parsed in UTC. The summary line has no time zone. If you need the node's local time, call `ParseCCodeIn(input, loc)` and pass the node's location.

You must include the full header lines to get a correct result. The full header lines are the P, E, and X header lines. The parser uses the positions in the P and X header lines to read the fields of P and X records. Each input line in the example starts at column 0. The record columns then align with the header columns.

When the headers are absent, the parser uses a fallback. The parser still reads that input. The fallback can read completion code 8 and feedback code 2 as completion code 2. A blank step name can cause that result.

Example:

```go
package main

import (
	"fmt"
	"github.com/moov-io/go-connect-direct/parser"
)

func main() {
	input := `
P RECID LOG TIME            PNAME        PNUMBER  STEPNAME   CCOD FDBK MSGID
E RECID LOG TIME            MESSAGE TEXT
X RECID LOG TIME            APP DESC     USID     NODENAME   CCOD MSGID
-------------------------------------------------------------------------------
E SUBP  02/03/2026 23:28:45 Submit command issued.
P PSTR  02/03/2026 23:28:45 sample            14                0      XSMG200I
======
	`

	stats, err := parser.ParseCCode(input)
	if err != nil {
		fmt.Printf("Error parsing: %v\n", err)
		return
	}

	for _, stat := range stats.Stats {
		fmt.Printf("Type: %s, ID: %s, Date: %s, Description: %s, Code: %d\n",
			stat.Type, stat.ID.ID, stat.Date.Format("2006-01-02 15:04:05"), stat.Description, stat.Code)
	}
}
```

The program writes these lines:

```
Type: E, ID: SUBP, Date: 2026-02-03 23:28:45, Description: Submit command issued., Code: 0
Type: P, ID: PSTR, Date: 2026-02-03 23:28:45, Description: sample, Code: 0
```

### Looking Up Record IDs

Use `LookupRecordID(code string) *RecordID` to retrieve details for a given record code. The function returns a copy. If the code is unknown, it returns nil. In that case the parser stores the ID and leaves `Category` and `Description` empty.

Example:

```go
rid := parser.LookupRecordID("CTRC")
if rid != nil {
	fmt.Printf("Record: %s - %s (%s)\n", rid.ID, rid.Description, rid.Category)
}
```

### Completion Codes

Predefined constants for completion codes:

- `CompletionCodeSuccess = 0`
- `CompletionCodeWarning = 4`
- `CompletionCodeError = 8`
- `CompletionCodeCatastrophicError = 16`

You can filter process records by completion code with `SummaryStats.ByCodes(codes ...int)`. `ByCodes` returns only Type "P" records. Event records (Type "E") have no completion-code column and are not returned. External records (Type "X") also are not returned.

### Type and record category

`Type` and `ID.Category` have different meanings.

`Type` is the first field of the summary line. The value is `P`, `E`, or `X`. The parser uses `Type` to select the line format. The exception is `SUBP`: the parser reads every `SUBP` record as message text. `ByCodes` returns a record only when `Type` is `P`.

`ID.Category` is the category for the record ID in the lookup table. The category values come from the IBM record ID table. IBM lists `SUBP` under Process. The IBM table is in the [statistics report output](https://www.ibm.com/docs/en/connect-direct/6.2.0?topic=processes-statistics-report-output).

A summary line can start with `E SUBP`. Then `Type` is `E` and `ID.Category` is `Process`. A summary line can start with `P PSTR`. Then `Type` is `P` and `ID.Category` is `Event`.

Use `Type` to determine which type of record the summary line contains.

### Supported Record IDs

The package defines numerous `RecordID` values based on IBM Connect:Direct documentation. The category in parentheses is `ID.Category`. Examples include:

- `CopyTerminationRecord` ("CTRC"): Copy Termination Record (Process category)
- `ProcessStarted` ("PSTR"): Process started (Event category)
- `SubmitProcess` ("SUBP"): Submit process (Process category)
- `SessionStarted` ("SSTR"): Session started (Event category)
- `CheckpointingDisabled` ("XCPK"): Checkpointing was disabled for the copy step (Process category)
- `CommunicationErrors` ("XIPT"): Communication errors (Process category)
- `RemoteNodeConnectionFailed` ("RNCF"): Remote Connect:Direct server call failed (Event category)

For a full list, refer to the source code or GoDoc.

## Data Structures

### SummaryStats
```go
type SummaryStats struct {
	Stats []SummaryStat
}
```
- `ByCodes(codes ...int) []SummaryStat`: Returns Type "P" records whose completion code is in `codes`.

### SummaryStat
```go
type SummaryStat struct {
	Type          string    // "P" (process), "E" (event), or "X" (external); first field of the summary line
	ID            RecordID
	Date          time.Time // UTC from ParseCCode; node's location from ParseCCodeIn
	Description   string    // PNAME for Type "P", message text for Type "E", APP DESC for Type "X"
	ProcessNumber string    // process number for Type "P"
	StepName      string    // STEPNAME for Type "P"; empty when the column is blank
	Code          int       // CCOD for Type "P" and Type "X"
	Feedback      int       // FDBK for Type "P"; 0 when the column is blank
	MessageID     string    // MSGID for Type "P" and Type "X"
	UserID        string    // USID for Type "X"
	NodeName      string    // NODENAME for Type "X"
}
```

Event continuation lines, such as `. FRWL=N` under a Type "E" message, are ignored.

### RecordID
```go
type RecordID struct {
	ID          string
	Category    RecordCategory // category from the IBM record ID table
	Description string
}
```

### RecordCategory
```go
type RecordCategory = RecordCategoy
type RecordCategoy string
```

`RecordCategory` is an alias of `RecordCategoy`. The original name remains.

- `CategoryEvent = "Event"`
- `CategoryProcess = "Process"`
- `CategoryExternalSource = "External Source"`

## Error Handling

`ParseCCode` returns an error in these conditions:

- No summary records are parsed.
- A date cannot be parsed.
- A completion or feedback code is not an integer.
- A Type "P" or Type "X" record is incomplete.

A Type "P" record is incomplete when PNAME, PNUMBER, CCOD or MSGID is missing. This applies with and without a header row. STEPNAME and FDBK can be blank. A Type "X" record is incomplete when CCOD or MSGID is missing. Without a header row, a Type "X" record must have all of its fields. The parser does not skip an incomplete record. It returns an error, so a failure is not lost.

Continuation lines are skipped. The detail form of `sel stat` is not supported and returns an error.

The input must include a start separator line before the records and an end separator line after the records, as in standard `sel stat` summary output. The parser removes the spaces around each line. Then a start separator line must contain six or more hyphens (`------`) and nothing else. An end separator line must contain six or more equals signs (`======`) and nothing else. When a message contains `------` or `======`, the message stays part of its record.

The input can contain more than one report, for example two captures in one file. `ParseCCode` returns the records of all reports in input order. It ignores text between reports. A header row applies only to the report that follows it. A later report without a header row does not use the header row of an earlier report.

The parser removes the same indentation from header rows and records. Input with uniform indentation gives the same result as input without indentation.

Include the full header lines to get a correct result. See [Parsing Log Input](#parsing-log-input).

## Contributing

Contributions are welcome! Please submit a pull request or open an issue for bugs, features, or improvements.

1. Fork the repository.
2. Create a feature branch (`git checkout -b feature/YourFeature`).
3. Commit your changes (`git commit -am 'Add some feature'`).
4. Push to the branch (`git push origin feature/YourFeature`).
5. Open a pull request.

## License

This package is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

See [CHANGELOG.md](CHANGELOG.md) and the git tags for the release history.

## Acknowledgments

- Based on IBM Connect:Direct documentation (e.g., [Process Submission](https://www.ibm.com/docs/en/connect-direct/6.3.0?topic=processes-submitting-process)).
- Includes fixes referenced from APARs like IT41867.

For questions or support, open an issue on the GitHub repository.
