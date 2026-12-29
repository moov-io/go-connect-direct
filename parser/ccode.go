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
// It reads the records after a start separator line and before an end
// separator line. After surrounding whitespace is removed, a start separator
// line has six or more hyphens (------) and nothing else. An end separator
// line has six or more equals signs (======) and nothing else. A message
// that contains ------ or ====== stays part of its record.
//
// The input can hold more than one report, for example two concatenated
// captures. ParseCCode returns the records of all reports in input order. It
// ignores text between reports. Column headers apply only to the next report.
// A later report without headers does not use the headers of an earlier
// report.
//
// Header columns and records are read from trimmed lines, so uniformly
// indented input is parsed the same as input without indentation.
//
// Each record line is parsed into a SummaryStat. Lines are expected in formats like:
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
// If a date or completion code cannot be parsed, if a Type "P" or Type "X"
// record is incomplete, or if no statistics records are parsed, an error is
// returned. A Type "P" record is incomplete when PNAME, PNUMBER, CCOD or MSGID
// is missing. STEPNAME and FDBK can be blank. A Type "X" record is incomplete
// when CCOD or MSGID is missing, or, without a header row, when it has fewer
// than nine fields.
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

	// inReport is true between a start separator (------) and an end
	// separator (======). The input can hold more than one report.
	var inReport bool
	for _, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		// Header positions and record fields both come from the trimmed
		// line, so uniformly indented input gives the same fields.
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

		if isStartSeparator(trimmed) {
			inReport = true
			continue
		}
		if isEndSeparator(trimmed) {
			if inReport {
				// The report ended. Clear its headers so that a later
				// report without headers does not use them.
				inReport = false
				processCols = nil
				extraCols = nil
			}
			continue
		}

		// Skip lines outside of a report, such as text between reports.
		if !inReport {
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
				rec, err := parseSummaryProcessRecord(cols, trimmed, processCols, loc)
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
				rec, err := parseSummaryExtraRecord(cols, trimmed, extraCols, loc)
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

	//
	// An incomplete record returns an error. Without a header row, the line
	// needs PNAME, PNUMBER, CCOD and MSGID tokens. With a header row, the
	// PNAME, PNUMBER, CCOD and MSGID columns must not be blank. STEPNAME and
	// FDBK can be blank.

	if len(cols) < 4 || (layout == nil && len(cols) < 8) {
		return nil, incompleteRecordError(cols[1], "")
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
		for _, name := range []string{"PNAME", "PNUMBER", "CCOD", "MSGID"} {
			if layout.value(line, name) == "" {
				return rec, incompleteRecordError(cols[1], name)
			}
		}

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
		return rec, incompleteRecordError(rec.ID.ID, "")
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
	//
	// An incomplete record returns an error. Without a header row, the line
	// needs APP DESC, USID, NODENAME, CCOD and MSGID tokens. With a header
	// row, the CCOD and MSGID columns must not be blank.

	if len(cols) < 4 || (layout == nil && len(cols) < 9) {
		return nil, incompleteRecordError(cols[1], "")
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
		for _, name := range []string{"CCOD", "MSGID"} {
			if layout.value(line, name) == "" {
				return rec, incompleteRecordError(cols[1], name)
			}
		}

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

// incompleteRecordError reports a record that does not have all of its
// required fields. column is the blank header column, or "" when the line has
// too few fields.
func incompleteRecordError(code, column string) error {
	code = strings.ToUpper(code)
	if column == "" {
		return fmt.Errorf("incomplete %s record: too few fields", code)
	}
	return fmt.Errorf("incomplete %s record: %s is blank", code, column)
}

// isStartSeparator reports whether line is a full start separator line: six
// or more hyphens and nothing else. line must be trimmed.
func isStartSeparator(line string) bool {
	return isSeparator(line, '-')
}

// isEndSeparator reports whether line is a full end separator line: six or
// more equals signs and nothing else. line must be trimmed.
func isEndSeparator(line string) bool {
	return isSeparator(line, '=')
}

func isSeparator(line string, c byte) bool {
	if len(line) < 6 {
		return false
	}
	for i := 0; i < len(line); i++ {
		if line[i] != c {
			return false
		}
	}
	return true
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
