package parser

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type SummaryStats struct {
	Stats []SummaryStat
}

// ByCodes returns process records (Type "P") whose completion code is in codes.
// Event records (Type "E") and external records (Type "X") are not returned.
// Event records have no completion-code column.
func (ss SummaryStats) ByCodes(codes ...int) []SummaryStat {
	var out []SummaryStat
	for _, stat := range ss.Stats {
		if stat.Type != "P" {
			continue
		}

		for _, c := range codes {
			if stat.Code == c {
				out = append(out, stat)
			}
		}
	}
	return out
}

type SummaryStat struct {
	// Type is the record type
	//
	// P: Process records (related to process activities, e.g., CAPR category)
	// E: Event records (related to system events, e.g., CAEV category). Note that these are not necessarily errors—many are informational or lifecycle events (e.g., process started or session ended).
	// X: External records (related to external component statistics, e.g., CAEX category, such as stats from an Integrated File Agent).
	//
	// Type is the first field of the summary line.
	// Type and RecordID.Category have different meanings.
	// RecordID.Category comes from the IBM record ID table.
	// An E SUBP line has Type "E" and Category "Process".
	// Use Type to determine which type of record the summary line contains.
	Type string

	ID RecordID
	// Date is the statistics log time. ParseCCode sets the location to UTC.
	// The summary line has no time zone. Use ParseCCodeIn with the node's
	// location when you need local times.
	Date time.Time
	// Description is the process name (PNAME) for Type "P" records, the
	// message text for Type "E" records, and the application description
	// (APP DESC) for Type "X" records.
	Description string
	// ProcessNumber is the Connect:Direct process number for Type "P" records.
	ProcessNumber string
	// StepName is the process step name for Type "P" records. It is empty when
	// the STEPNAME column is blank.
	StepName string
	// Code is the completion code (CCOD) for Type "P" and Type "X" records.
	Code int
	// Feedback is the feedback code (FDBK) for Type "P" records. It is 0 when
	// the FDBK column is blank.
	Feedback int
	// MessageID is the message ID for Type "P" and Type "X" records.
	MessageID string
	// UserID is the USID value for Type "X" records.
	UserID string
	// NodeName is the NODENAME value for Type "X" records.
	NodeName string
}

const (
	// CompletionCodeSuccess is defined to be a "numeric code returned from a
	// completed Process that indicates failure or success."
	//
	// The following are the standard return codes:
	//  - 0 indicates successful completion
	//  - 4 indicates a warning
	//  - 8 indicates an error
	//  - 16 indicates a catastrophic error
	//
	// Source: https://public.dhe.ibm.com/software/commerce/doc/mft/scc/53/ReportsGuide.pdf
	CompletionCodeSuccess           = 0
	CompletionCodeWarning           = 4
	CompletionCodeError             = 8
	CompletionCodeCatastrophicError = 16
)

// ParseCCode parses the summary output from an IBM Connect:Direct "select statistics" command into structured SummaryStats.
//
// Dates are parsed with location UTC. The summary line has no time zone. Use
// ParseCCodeIn and pass the node's location when you need local times.
//
// ParseCCode supports the summary form (detail=no, the default). It does not
// parse the detail form. When the input has no summary records, it returns an
// error.
//
// The input must include the full header lines to get a correct result.
// The full header lines are the P, E, and X header lines.
// The parser uses the positions in the P and X header lines to read the fields
// of P and X records.
// When the headers are absent, the parser uses a fallback.
// The parser still reads that input.
// The fallback can read completion code 8 and feedback code 2 as completion
// code 2. A blank step name can cause that result.
//
// It processes the input string, identifying lines after a hyphen separator (------) and before an equals separator (======),
// parsing each valid line into a SummaryStat. Lines are expected in formats like:
//
//	P RECID LOG TIME            PNAME        PNUMBER  STEPNAME   CCOD FDBK MSGID
//	E RECID LOG TIME            MESSAGE TEXT
//	X RECID LOG TIME            APP DESC     USID     NODENAME   CCOD MSGID
//	-------------------------------------------------------------------------------
//	E SUBP  02/03/2026 23:28:45 Submit command issued.
//	P PSTR  02/03/2026 23:28:45 sample            14                0      XSMG200I
//	X EXFA  02/05/2026 22:45:40 FileAgent    cdadmin  cdnode     0    EXFA000I
//
// When LookupRecordID does not know a record ID, the parser stores that ID and
// leaves Category and Description empty.
//
// Continuation lines, such as " . FRWL=N" under an event message, are ignored.
//
// Statistics can be viewed in Connect:Direct with commands like:
//
//	sel stat ccode(ge,0) pnumber=18;
//
// If a date or completion code cannot be parsed, or if no statistics records
// are parsed, an error is returned.
func ParseCCode(input string) (SummaryStats, error) {
	return ParseCCodeIn(input, time.UTC)
}

// ParseCCodeIn is like ParseCCode, but it applies loc to each Date value.
// The summary line has no time zone, so callers must pass the node's location.
// If loc is nil, UTC is used.
func ParseCCodeIn(input string, loc *time.Location) (SummaryStats, error) {
	var out SummaryStats

	if loc == nil {
		loc = time.UTC
	}

	lines := strings.Split(input, "\n")

	var processCols *headerColumns
	var extraCols *headerColumns

	// Find the row with a bunch of hyphens
	var shouldParseLine bool
	for _, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(line)

		if cols, ok := parseProcessHeader(trimmed); ok {
			processCols = cols
			continue
		}
		if cols, ok := parseExtraHeader(trimmed); ok {
			extraCols = cols
			continue
		}
		if isEventHeader(trimmed) {
			continue
		}

		if strings.Contains(trimmed, "------") {
			shouldParseLine = true
			continue
		}
		// Stop when we see a line of equals again
		if shouldParseLine && strings.Contains(trimmed, "======") {
			break
		}

		// Skip lines when we aren't actively parsing
		if !shouldParseLine {
			continue
		}

		// Parse the line
		// We've seen lines like the following:
		//   E SUBP  02/03/2026 23:28:45 Submit command issued.
		//   P PSTR  02/03/2026 23:28:45 sample            14                0      XSMG200I
		//   X EXFA  02/05/2026 22:45:40 FileAgent        cdadmin  cdnode      0      EXFA000I

		cols := strings.Fields(trimmed)
		if len(cols) < 2 {
			continue // invalid line
		}

		switch strings.ToUpper(cols[1]) {
		case SubmitProcess.ID:
			rec, err := parseSubmitProcessRecord(cols, loc)
			if err != nil {
				return out, err
			}
			if rec != nil {
				out.Stats = append(out.Stats, *rec)
			}

		default:
			// Parse a line which looks like:
			// P RECID LOG TIME            PNAME        PNUMBER  STEPNAME   CCOD FDBK MSGID
			// E RECID LOG TIME            MESSAGE TEXT
			// X RECID LOG TIME            APP DESC     USID     NODENAME   CCOD MSGID

			switch cols[0] {
			case "P": // process
				rec, err := parseSummaryProcessRecord(cols, line, processCols, loc)
				if err != nil {
					return out, fmt.Errorf("parsing process record: %v", err)
				}
				if rec != nil {
					out.Stats = append(out.Stats, *rec)
				}

			case "E": // event
				rec, err := parseSummaryErrorRecord(cols, loc)
				if err != nil {
					return out, fmt.Errorf("parsing error record: %v", err)
				}
				if rec != nil {
					out.Stats = append(out.Stats, *rec)
				}

			case "X": // external records
				rec, err := parseSummaryExtraRecord(cols, line, extraCols, loc)
				if err != nil {
					return out, fmt.Errorf("parsing extra record: %v", err)
				}
				if rec != nil {
					out.Stats = append(out.Stats, *rec)
				}

			}

		}
	}

	if len(out.Stats) == 0 {
		return out, fmt.Errorf("no statistics records parsed")
	}

	return out, nil
}

func parseSubmitProcessRecord(cols []string, loc *time.Location) (*SummaryStat, error) {
	if len(cols) < 4 {
		return nil, nil
	}

	rec := &SummaryStat{
		Type:        cols[0],
		ID:          SubmitProcess,
		Description: strings.Join(cols[4:], " "),
	}
	date, err := parseSummaryDate(cols[2:4], loc)
	if err != nil {
		return nil, fmt.Errorf("parsing %s date: %v", SubmitProcess.ID, err)
	}
	rec.Date = date
	return rec, nil
}

func parseSummaryProcessRecord(cols []string, line string, layout *headerColumns, loc *time.Location) (*SummaryStat, error) {
	// example records
	//
	//   P PSTR  02/03/2026 23:28:45 sample            14                0      XSMG200I
	//
	//   P XIPT  02/05/2026 22:45:40 SENDFILE          21                8      XIPT004I
	//
	//   P CTRC  02/03/2026 23:28:52 sample            14  step01        8  2   SCPA001E

	if layout == nil && len(cols) < 8 {
		return nil, nil
	}
	if len(cols) < 4 {
		return nil, nil
	}

	rec := &SummaryStat{
		Type: cols[0],
		ID:   recordIDFromCode(cols[1]),
	}

	date, err := parseSummaryDate(cols[2:4], loc)
	if err != nil {
		return rec, fmt.Errorf("parsing %s date: %v", rec.ID, err)
	}
	rec.Date = date

	if layout != nil {
		rec.Description = layout.value(line, "PNAME")
		rec.ProcessNumber = layout.value(line, "PNUMBER")
		rec.StepName = layout.value(line, "STEPNAME")
		rec.MessageID = layout.value(line, "MSGID")

		rec.Code, err = parseOptionalInt(layout.value(line, "CCOD"), "CCOD")
		if err != nil {
			return rec, err
		}
		rec.Feedback, err = parseOptionalInt(layout.value(line, "FDBK"), "FDBK")
		if err != nil {
			return rec, err
		}
		return rec, nil
	}

	return parseProcessRecordFields(rec, cols[4:])
}

func parseProcessRecordFields(rec *SummaryStat, rest []string) (*SummaryStat, error) {
	// Fallback when the input has no header row. A 5-token tail is treated as
	// PNAME PNUMBER STEPNAME CCOD MSGID (blank FDBK), which matches the
	// UNIX summary fixtures. A populated FDBK with a blank STEPNAME needs
	// the header row so the columns can be read by position.
	// For example, the parser can read completion code 8 and feedback code 2
	// as completion code 2.
	if len(rest) < 4 {
		return nil, nil
	}

	rec.MessageID = rest[len(rest)-1]

	switch {
	case len(rest) == 4:
		rec.Description = rest[0]
		rec.ProcessNumber = rest[1]
		code, err := parseOptionalInt(rest[2], "CCOD")
		if err != nil {
			return rec, err
		}
		rec.Code = code
	case len(rest) == 5:
		rec.Description = rest[0]
		rec.ProcessNumber = rest[1]
		rec.StepName = rest[2]
		code, err := parseOptionalInt(rest[3], "CCOD")
		if err != nil {
			return rec, err
		}
		rec.Code = code
	default:
		// 6 or more tokens: PNAME [PNAME...] PNUMBER STEPNAME CCOD FDBK MSGID
		feedback, err := parseOptionalInt(rest[len(rest)-2], "FDBK")
		if err != nil {
			return rec, err
		}
		rec.Feedback = feedback
		code, err := parseOptionalInt(rest[len(rest)-3], "CCOD")
		if err != nil {
			return rec, err
		}
		rec.Code = code
		rec.StepName = rest[len(rest)-4]
		rec.ProcessNumber = rest[len(rest)-5]
		rec.Description = strings.Join(rest[:len(rest)-5], " ")
	}

	return rec, nil
}

func parseSummaryErrorRecord(cols []string, loc *time.Location) (*SummaryStat, error) {
	// example records
	//
	//    E RNCF  02/05/2026 22:45:40 Attempt to connect to remote node frbpajcd02 failed

	if len(cols) < 4 {
		return nil, nil
	}

	rec := &SummaryStat{
		Type: cols[0],
		ID:   recordIDFromCode(cols[1]),
	}

	date, err := parseSummaryDate(cols[2:4], loc)
	if err != nil {
		return rec, fmt.Errorf("parsing %s date: %v", rec.ID, err)
	}
	rec.Date = date

	if len(cols) > 4 {
		rec.Description = strings.Join(cols[4:], " ")
	}

	return rec, nil
}

func parseSummaryExtraRecord(cols []string, line string, layout *headerColumns, loc *time.Location) (*SummaryStat, error) {
	// The X header is:
	//   X RECID LOG TIME            APP DESC     USID     NODENAME   CCOD MSGID
	//
	// The repository has no real Integrated File Agent output. Samples used
	// in tests follow this header. It is not verified whether APP DESC can
	// contain spaces, or whether USID or NODENAME can be blank.

	if layout == nil && len(cols) < 9 {
		return nil, nil
	}
	if len(cols) < 4 {
		return nil, nil
	}

	rec := &SummaryStat{
		Type: cols[0],
		ID:   recordIDFromCode(cols[1]),
	}

	date, err := parseSummaryDate(cols[2:4], loc)
	if err != nil {
		return rec, fmt.Errorf("parsing %s date: %v", rec.ID, err)
	}
	rec.Date = date

	if layout != nil {
		rec.Description = layout.value(line, "APP DESC")
		rec.UserID = layout.value(line, "USID")
		rec.NodeName = layout.value(line, "NODENAME")
		rec.MessageID = layout.value(line, "MSGID")
		rec.Code, err = parseOptionalInt(layout.value(line, "CCOD"), "CCOD")
		if err != nil {
			return rec, err
		}
		return rec, nil
	}

	// Fallback: read MSGID, CCOD, NODENAME and USID from the right, and treat
	// the remaining tokens as APP DESC.
	rec.MessageID = cols[len(cols)-1]
	rec.Code, err = parseOptionalInt(cols[len(cols)-2], "CCOD")
	if err != nil {
		return rec, err
	}
	rec.NodeName = cols[len(cols)-3]
	rec.UserID = cols[len(cols)-4]
	if len(cols) > 8 {
		rec.Description = strings.Join(cols[4:len(cols)-4], " ")
	}
	return rec, nil
}

func parseSummaryDate(fields []string, loc *time.Location) (time.Time, error) {
	if loc == nil {
		loc = time.UTC
	}
	return time.ParseInLocation("01/02/2006 15:04:05", strings.Join(fields, " "), loc)
}

func parseOptionalInt(value, field string) (int, error) {
	if value == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(value, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("parsing %s %q: %w", field, value, err)
	}
	return int(n), nil
}

func recordIDFromCode(code string) RecordID {
	if id := LookupRecordID(code); id != nil {
		return *id
	}
	return RecordID{ID: strings.ToUpper(code)}
}

// headerColumns holds character positions of named columns in a sel stat header.
type headerColumns struct {
	names []string
	start []int
}

func parseProcessHeader(line string) (*headerColumns, bool) {
	if !strings.HasPrefix(line, "P RECID") || !strings.Contains(line, "PNAME") || !strings.Contains(line, "FDBK") {
		return nil, false
	}
	return newHeaderColumns(line, []string{"PNAME", "PNUMBER", "STEPNAME", "CCOD", "FDBK", "MSGID"})
}

func parseExtraHeader(line string) (*headerColumns, bool) {
	if !strings.HasPrefix(line, "X RECID") || !strings.Contains(line, "APP DESC") {
		return nil, false
	}
	return newHeaderColumns(line, []string{"APP DESC", "USID", "NODENAME", "CCOD", "MSGID"})
}

func isEventHeader(line string) bool {
	return strings.HasPrefix(line, "E RECID") && strings.Contains(line, "MESSAGE")
}

func newHeaderColumns(line string, names []string) (*headerColumns, bool) {
	start := make([]int, len(names))
	from := 0
	for i, name := range names {
		idx := strings.Index(line[from:], name)
		if idx < 0 {
			return nil, false
		}
		start[i] = from + idx
		from = start[i] + len(name)
	}
	return &headerColumns{names: names, start: start}, true
}

func (h *headerColumns) value(line, name string) string {
	if h == nil {
		return ""
	}
	for i, n := range h.names {
		if n != name {
			continue
		}
		begin := h.start[i]
		end := len(line)
		if i+1 < len(h.start) {
			end = h.start[i+1]
		}
		if begin >= len(line) {
			return ""
		}
		if end > len(line) {
			end = len(line)
		}
		if end < begin {
			return ""
		}
		return strings.TrimSpace(line[begin:end])
	}
	return ""
}
