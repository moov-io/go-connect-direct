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

Example:

```go
package main

import (
	"fmt"
	"github.com/moov-io/go-connect-direct/parser"
)

func main() {
	input := `
	------ ... ------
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

### Supported Record IDs

The package defines numerous `RecordID` values based on IBM Connect:Direct documentation. Examples include:

- `CopyTerminationRecord` ("CTRC"): Copy Termination Record (Process category)
- `ProcessStarted` ("PSTR"): Process started (Event category)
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
	Type          string    // "P" (process), "E" (event), or "X" (external)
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
	Category    RecordCategory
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

`ParseCCode` returns an error when no summary records are parsed, when a date cannot be parsed, or when a completion or feedback code is not an integer. A short process line is skipped. Continuation lines are skipped. The detail form of `sel stat` is not supported and returns the "no statistics records parsed" error.

The input must include a hyphen separator line (`------`) before the records, as in standard `sel stat` summary output.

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
