package parser_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moov-io/go-connect-direct/parser"

	"github.com/stretchr/testify/require"
)

func TestParseCCode(t *testing.T) {
	cases := []struct {
		inputFilepath string
		expected      []parser.SummaryStat
	}{
		{
			inputFilepath: filepath.Join("testdata", "ccode_stats.txt"),
			expected: []parser.SummaryStat{
				{
					Type:        "E",
					ID:          parser.SubmitProcess,
					Date:        time.Date(2026, time.February, 3, 23, 28, 45, 0, time.UTC),
					Description: "Submit command issued.",
				},
				{
					Type:          "P",
					ID:            parser.ProcessStarted,
					Date:          time.Date(2026, time.February, 3, 23, 28, 45, 0, time.UTC),
					Description:   "sample",
					ProcessNumber: "14",
					Code:          0,
					MessageID:     "XSMG200I",
				},
				{
					Type:          "P",
					ID:            parser.ProcessStarted,
					Date:          time.Date(2026, time.February, 3, 23, 28, 45, 0, time.UTC),
					Description:   "sample",
					ProcessNumber: "14",
					Code:          0,
					MessageID:     "XSMG200I",
				},
				{
					Type:          "P",
					ID:            parser.CheckpointingDisabled,
					Date:          time.Date(2026, time.February, 3, 23, 28, 46, 0, time.UTC),
					Description:   "sample",
					ProcessNumber: "14",
					Code:          4,
					MessageID:     "XCPK005W",
				},
				{
					Type:          "P",
					ID:            parser.CopyTerminationRecord,
					Date:          time.Date(2026, time.February, 3, 23, 28, 52, 0, time.UTC),
					Description:   "sample",
					ProcessNumber: "14",
					StepName:      "step01",
					Code:          0,
					MessageID:     "SCPA000I",
				},
				{
					Type:          "P",
					ID:            parser.CopyTerminationRecord,
					Date:          time.Date(2026, time.February, 3, 23, 28, 52, 0, time.UTC),
					Description:   "sample",
					ProcessNumber: "14",
					StepName:      "step01",
					Code:          0,
					MessageID:     "SCPA000I",
				},
				{
					Type:          "P",
					ID:            parser.ProcessEnded,
					Date:          time.Date(2026, time.February, 3, 23, 28, 52, 0, time.UTC),
					Description:   "sample",
					ProcessNumber: "14",
					Code:          0,
					MessageID:     "XSMG252I",
				},
				{
					Type:          "P",
					ID:            parser.ProcessEnded,
					Date:          time.Date(2026, time.February, 3, 23, 28, 52, 0, time.UTC),
					Description:   "sample",
					ProcessNumber: "14",
					Code:          0,
					MessageID:     "XSMG252I",
				},
			},
		},
		{
			inputFilepath: filepath.Join("testdata", "ccode_error.txt"),
			expected: []parser.SummaryStat{
				{Type: "P", ID: parser.CommunicationErrors, Date: time.Date(2026, time.February, 5, 22, 45, 40, 0, time.UTC), Description: "SENDFILE", ProcessNumber: "21", Code: 8, MessageID: "XIPT004I"},
				{Type: "E", ID: parser.RemoteNodeConnectionFailed, Date: time.Date(2026, time.February, 5, 22, 45, 40, 0, time.UTC), Description: "Attempt to connect to remote node frbpajcd02 failed"},
				{Type: "P", ID: parser.CommunicationErrors, Date: time.Date(2026, time.February, 5, 22, 46, 10, 0, time.UTC), Description: "SENDFILE", ProcessNumber: "21", Code: 8, MessageID: "XIPT004I"},
				{Type: "E", ID: parser.RemoteNodeConnectionFailed, Date: time.Date(2026, time.February, 5, 22, 46, 10, 0, time.UTC), Description: "Attempt to connect to remote node frbpajcd02 failed"},
				{Type: "P", ID: parser.CommunicationErrors, Date: time.Date(2026, time.February, 5, 22, 46, 40, 0, time.UTC), Description: "SENDFILE", ProcessNumber: "21", Code: 8, MessageID: "XIPT004I"},
				{Type: "E", ID: parser.RemoteNodeConnectionFailed, Date: time.Date(2026, time.February, 5, 22, 46, 40, 0, time.UTC), Description: "Attempt to connect to remote node frbpajcd02 failed"},
				{Type: "P", ID: parser.CommunicationErrors, Date: time.Date(2026, time.February, 5, 22, 47, 10, 0, time.UTC), Description: "SENDFILE", ProcessNumber: "21", Code: 8, MessageID: "XIPT004I"},
				{Type: "E", ID: parser.RemoteNodeConnectionFailed, Date: time.Date(2026, time.February, 5, 22, 47, 10, 0, time.UTC), Description: "Attempt to connect to remote node frbpajcd02 failed"},
				{Type: "E", ID: parser.SubmitProcess, Date: time.Date(2026, time.February, 5, 22, 50, 40, 0, time.UTC), Description: "Submit command issued."},
				{Type: "P", ID: parser.CommunicationErrors, Date: time.Date(2026, time.February, 5, 22, 57, 10, 0, time.UTC), Description: "SENDFILE", ProcessNumber: "21", Code: 8, MessageID: "XIPT004I"},
				{Type: "E", ID: parser.RemoteNodeConnectionFailed, Date: time.Date(2026, time.February, 5, 22, 57, 10, 0, time.UTC), Description: "Attempt to connect to remote node frbpajcd02 failed"},
				{Type: "P", ID: parser.CommunicationErrors, Date: time.Date(2026, time.February, 5, 23, 7, 11, 0, time.UTC), Description: "SENDFILE", ProcessNumber: "21", Code: 8, MessageID: "XIPT004I"},
				{Type: "E", ID: parser.RemoteNodeConnectionFailed, Date: time.Date(2026, time.February, 5, 23, 7, 11, 0, time.UTC), Description: "Attempt to connect to remote node frbpajcd02 failed"},
				{Type: "P", ID: parser.CommunicationErrors, Date: time.Date(2026, time.February, 5, 23, 17, 11, 0, time.UTC), Description: "SENDFILE", ProcessNumber: "21", Code: 8, MessageID: "XIPT004I"},
				{Type: "E", ID: parser.RemoteNodeConnectionFailed, Date: time.Date(2026, time.February, 5, 23, 17, 11, 0, time.UTC), Description: "Attempt to connect to remote node frbpajcd02 failed"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.inputFilepath, func(t *testing.T) {
			bs, err := os.ReadFile(tc.inputFilepath)
			require.NoError(t, err)

			got, err := parser.ParseCCode(string(bs))
			require.NoError(t, err)
			require.Equal(t, len(tc.expected), len(got.Stats))

			for idx := range tc.expected {
				require.Equal(t, tc.expected[idx], got.Stats[idx], fmt.Sprintf("stats[%d]", idx))
			}
		})
	}
}

func TestParseCCode_ByCode(t *testing.T) {
	cases := []struct {
		inputFilepath string

		successful   int
		warnings     int
		errors       int
		catastrophic int
	}{
		{
			inputFilepath: filepath.Join("testdata", "ccode_stats.txt"),
			successful:    6,
			warnings:      1,
			errors:        0,
			catastrophic:  0,
		},
		{
			inputFilepath: filepath.Join("testdata", "ccode_error.txt"),
			successful:    0,
			warnings:      0,
			errors:        7,
			catastrophic:  0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.inputFilepath, func(t *testing.T) {
			bs, err := os.ReadFile(tc.inputFilepath)
			require.NoError(t, err)

			got, err := parser.ParseCCode(string(bs))
			require.NoError(t, err)

			filtered := got.ByCodes(parser.CompletionCodeSuccess)
			require.Equal(t, tc.successful, len(filtered))

			filtered = got.ByCodes(parser.CompletionCodeWarning)
			require.Equal(t, tc.warnings, len(filtered))

			filtered = got.ByCodes(parser.CompletionCodeError)
			require.Equal(t, tc.errors, len(filtered))

			filtered = got.ByCodes(parser.CompletionCodeCatastrophicError)
			require.Equal(t, tc.catastrophic, len(filtered))

			// combine errors and catastrophic
			filtered = got.ByCodes(parser.CompletionCodeWarning, parser.CompletionCodeError, parser.CompletionCodeCatastrophicError)
			require.Equal(t, tc.warnings+tc.errors+tc.catastrophic, len(filtered))
		})
	}
}

func TestParseCCode_ByCodesOnlyProcessRecords(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("testdata", "ccode_error.txt"))
	require.NoError(t, err)

	got, err := parser.ParseCCode(string(bs))
	require.NoError(t, err)

	// RNCF event records have Code 0 (no CCOD column) and must not appear.
	filtered := got.ByCodes(parser.CompletionCodeSuccess)
	require.Empty(t, filtered)

	filtered = got.ByCodes(parser.CompletionCodeError)
	require.Len(t, filtered, 7)
	for _, stat := range filtered {
		require.Equal(t, "P", stat.Type)
		require.Equal(t, "XIPT", stat.ID.ID)
	}
}

func TestParseCCode_ExternalRecords(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("testdata", "ccode_external.txt"))
	require.NoError(t, err)

	got, err := parser.ParseCCode(string(bs))
	require.NoError(t, err)
	require.Len(t, got.Stats, 2)

	require.Equal(t, parser.SummaryStat{
		Type:        "X",
		ID:          parser.ExternalIntegratedFileAgent,
		Date:        time.Date(2026, time.February, 5, 22, 45, 40, 0, time.UTC),
		Description: "FileAgent",
		Code:        0,
		MessageID:   "EXFA000I",
		UserID:      "cdadmin",
		NodeName:    "cdnode",
	}, got.Stats[0])
	require.Equal(t, parser.SummaryStat{
		Type:        "X",
		ID:          parser.ExternalIntegratedFileAgent,
		Date:        time.Date(2026, time.February, 5, 22, 46, 10, 0, time.UTC),
		Description: "File Agent",
		Code:        8,
		MessageID:   "EXFA001E",
		UserID:      "cdadmin",
		NodeName:    "cdnode",
	}, got.Stats[1])

	// ByCodes still returns only Type P records, even when an X record has CCOD 8.
	require.Empty(t, got.ByCodes(parser.CompletionCodeError))
	require.Empty(t, got.ByCodes(parser.CompletionCodeSuccess))
}

func TestParseCCode_ExternalRecordsWithoutHeader(t *testing.T) {
	input := "------\nX EXFA  02/05/2026 22:45:40 File Agent cdadmin cdnode 0 EXFA000I\n======\n"
	got, err := parser.ParseCCode(input)
	require.NoError(t, err)
	require.Len(t, got.Stats, 1)
	require.Equal(t, "File Agent", got.Stats[0].Description)
	require.Equal(t, "cdadmin", got.Stats[0].UserID)
	require.Equal(t, "cdnode", got.Stats[0].NodeName)
	require.Equal(t, 0, got.Stats[0].Code)
	require.Equal(t, "EXFA000I", got.Stats[0].MessageID)
}

func TestParseCCode_FeedbackColumn(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("testdata", "ccode_feedback.txt"))
	require.NoError(t, err)

	got, err := parser.ParseCCode(string(bs))
	require.NoError(t, err)
	require.Len(t, got.Stats, 3)

	require.Equal(t, parser.SummaryStat{
		Type:          "P",
		ID:            parser.ProcessStarted,
		Date:          time.Date(2026, time.February, 3, 23, 28, 45, 0, time.UTC),
		Description:   "sample",
		ProcessNumber: "14",
		Code:          0,
		MessageID:     "XSMG200I",
	}, got.Stats[0])
	require.Equal(t, parser.SummaryStat{
		Type:          "P",
		ID:            parser.CopyTerminationRecord,
		Date:          time.Date(2026, time.February, 3, 23, 28, 52, 0, time.UTC),
		Description:   "sample",
		ProcessNumber: "14",
		StepName:      "step01",
		Code:          0,
		MessageID:     "SCPA000I",
	}, got.Stats[1])
	require.Equal(t, parser.SummaryStat{
		Type:          "P",
		ID:            parser.CopyTerminationRecord,
		Date:          time.Date(2026, time.February, 3, 23, 28, 52, 0, time.UTC),
		Description:   "sample",
		ProcessNumber: "14",
		StepName:      "step01",
		Code:          8,
		Feedback:      2,
		MessageID:     "SCPA001E",
	}, got.Stats[2])

	require.Len(t, got.ByCodes(parser.CompletionCodeError), 1)
	require.Equal(t, 2, got.ByCodes(parser.CompletionCodeError)[0].Feedback)
}

func TestParseCCode_NothingParsed(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		got, err := parser.ParseCCode("")
		require.EqualError(t, err, "no statistics records parsed")
		require.Empty(t, got.Stats)
	})
	t.Run("no separator", func(t *testing.T) {
		got, err := parser.ParseCCode("P PSTR  02/03/2026 23:28:45 sample 14 0 XSMG200I\n")
		require.EqualError(t, err, "no statistics records parsed")
		require.Empty(t, got.Stats)
	})
	t.Run("headers only", func(t *testing.T) {
		input := `===============================================================================
P RECID LOG TIME            PNAME        PNUMBER  STEPNAME   CCOD FDBK MSGID
E RECID LOG TIME            MESSAGE TEXT
X RECID LOG TIME            APP DESC     USID     NODENAME   CCOD MSGID
-------------------------------------------------------------------------------
===============================================================================
`
		got, err := parser.ParseCCode(input)
		require.EqualError(t, err, "no statistics records parsed")
		require.Empty(t, got.Stats)
	})
	t.Run("detail format", func(t *testing.T) {
		bs, err := os.ReadFile(filepath.Join("testdata", "pnumber13_stats.txt"))
		require.NoError(t, err)

		got, err := parser.ParseCCode(string(bs))
		require.EqualError(t, err, "no statistics records parsed")
		require.Empty(t, got.Stats)
	})
}

func TestParseCCodeIn(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("testdata", "ccode_stats.txt"))
	require.NoError(t, err)
	input := string(bs)

	utc, err := parser.ParseCCode(input)
	require.NoError(t, err)
	require.Equal(t, time.UTC, utc.Stats[0].Date.Location())
	require.Equal(t, time.Date(2026, time.February, 3, 23, 28, 45, 0, time.UTC), utc.Stats[0].Date)

	loc, err := time.LoadLocation("America/Chicago")
	require.NoError(t, err)

	local, err := parser.ParseCCodeIn(input, loc)
	require.NoError(t, err)
	require.Equal(t, loc, local.Stats[0].Date.Location())
	require.Equal(t, time.Date(2026, time.February, 3, 23, 28, 45, 0, loc), local.Stats[0].Date)
	require.True(t, utc.Stats[0].Date.Equal(local.Stats[0].Date.In(time.UTC)) || utc.Stats[0].Date.Format("2006-01-02 15:04:05") == local.Stats[0].Date.Format("2006-01-02 15:04:05"))
	require.Equal(t, "2026-02-03 23:28:45", local.Stats[0].Date.Format("2006-01-02 15:04:05"))
	// ParseCCode must keep UTC values.
	require.Equal(t, time.UTC, utc.Stats[0].Date.Location())

	nilLoc, err := parser.ParseCCodeIn(input, nil)
	require.NoError(t, err)
	require.Equal(t, utc.Stats[0].Date, nilLoc.Stats[0].Date)
}

func TestParseCCode_NoHeaderFallback(t *testing.T) {
	input := `
------
E SUBP  02/03/2026 23:28:45 Submit command issued.
P PSTR  02/03/2026 23:28:45 sample            14                0      XSMG200I
P CTRC  02/03/2026 23:28:52 sample            14  step01        0      SCPA000I
======
`
	got, err := parser.ParseCCode(input)
	require.NoError(t, err)
	require.Len(t, got.Stats, 3)
	require.Equal(t, "sample", got.Stats[1].Description)
	require.Equal(t, "14", got.Stats[1].ProcessNumber)
	require.Equal(t, 0, got.Stats[1].Code)
	require.Equal(t, "XSMG200I", got.Stats[1].MessageID)
	require.Equal(t, "step01", got.Stats[2].StepName)
	require.Equal(t, 0, got.Stats[2].Feedback)
}

func TestParseCCode_FeedbackWithoutHeader(t *testing.T) {
	input := "------\nP CTRC  02/03/2026 23:28:52 sample 14 step01 8 2 SCPA001E\n======\n"
	got, err := parser.ParseCCode(input)
	require.NoError(t, err)
	require.Len(t, got.Stats, 1)
	require.Equal(t, "sample", got.Stats[0].Description)
	require.Equal(t, "14", got.Stats[0].ProcessNumber)
	require.Equal(t, "step01", got.Stats[0].StepName)
	require.Equal(t, 8, got.Stats[0].Code)
	require.Equal(t, 2, got.Stats[0].Feedback)
	require.Equal(t, "SCPA001E", got.Stats[0].MessageID)
}

func TestParseCCode_BadCompletionCode(t *testing.T) {
	input := "------\nP PSTR  02/03/2026 23:28:45 sample 14 not-a-code XSMG200I\n======\n"
	_, err := parser.ParseCCode(input)
	require.Error(t, err)
	require.Contains(t, err.Error(), "CCOD")
}

func TestParseCCode_UnknownRecordIDFallback(t *testing.T) {
	input := "------\nP ZZZZ  02/03/2026 23:28:45 sample            14                0      XSMG200I\n======\n"
	got, err := parser.ParseCCode(input)
	require.NoError(t, err)
	require.Len(t, got.Stats, 1)
	require.Equal(t, "ZZZZ", got.Stats[0].ID.ID)
	require.Equal(t, parser.RecordCategoy(""), got.Stats[0].ID.Category)
	require.Empty(t, got.Stats[0].ID.Description)
}

func TestParseCCode_CRLF(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("testdata", "ccode_stats.txt"))
	require.NoError(t, err)

	unix, err := parser.ParseCCode(string(bs))
	require.NoError(t, err)

	crlf := string(bs)
	if !containsCRLF(crlf) {
		crlf = toCRLF(crlf)
	}
	got, err := parser.ParseCCode(crlf)
	require.NoError(t, err)
	require.Equal(t, unix.Stats, got.Stats)
}

func containsCRLF(s string) bool {
	return len(s) > 0 && (len(s) != len(toCRLF(s)) || (len(s) >= 2 && s[len(s)-2] == '\r'))
}

func toCRLF(s string) string {
	out := make([]byte, 0, len(s)+16)
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			if i == 0 || s[i-1] != '\r' {
				out = append(out, '\r', '\n')
				continue
			}
		}
		out = append(out, s[i])
	}
	return string(out)
}

func TestParseCCode_BadDate(t *testing.T) {
	input := "------\nP PSTR  99/99/2026 23:28:45 sample            14                0      XSMG200I\n======\n"
	_, err := parser.ParseCCode(input)
	require.Error(t, err)
	require.Contains(t, err.Error(), "date")
}

func TestLookupRecordID_ReturnsCopy(t *testing.T) {
	r := parser.LookupRecordID("QCEX")
	require.NotNil(t, r)
	require.Equal(t, parser.TcqChange, *r)
	r.Description = "mutated"
	require.NotEqual(t, "mutated", parser.TcqChange.Description)

	r = parser.LookupRecordID("CTRC")
	require.NotNil(t, r)
	r.Description = "mutated"
	require.NotEqual(t, "mutated", parser.CopyTerminationRecord.Description)
}

func TestLookupRecordID_NewIDs(t *testing.T) {
	cases := map[string]parser.RecordID{
		"XIPT": parser.CommunicationErrors,
		"RNCF": parser.RemoteNodeConnectionFailed,
		"FIOX": parser.FileIO,
		"XCPS": parser.SourceFileOperation,
		"SCPA": parser.CopyOperation,
		"XSMG": parser.SystemMessage,
		"LSMI": parser.SessionMessage,
	}
	for code, want := range cases {
		t.Run(code, func(t *testing.T) {
			got := parser.LookupRecordID(code)
			require.NotNil(t, got)
			require.Equal(t, want, *got)
		})
	}
	require.Nil(t, parser.LookupRecordID("NOPE"))
}

func TestRecordCategoryAlias(t *testing.T) {
	var category parser.RecordCategory = parser.CategoryEvent
	var legacy parser.RecordCategoy = category
	require.Equal(t, parser.CategoryEvent, legacy)
	require.Equal(t, "Event", string(category))
}

func TestParseCCode_MultipleReports(t *testing.T) {
	stats, err := os.ReadFile(filepath.Join("testdata", "ccode_stats.txt"))
	require.NoError(t, err)
	errs, err := os.ReadFile(filepath.Join("testdata", "ccode_error.txt"))
	require.NoError(t, err)

	first, err := parser.ParseCCode(string(stats))
	require.NoError(t, err)
	second, err := parser.ParseCCode(string(errs))
	require.NoError(t, err)

	got, err := parser.ParseCCode(string(stats) + string(errs))
	require.NoError(t, err)
	require.Len(t, got.Stats, 8+15)

	var want []parser.SummaryStat
	want = append(want, first.Stats...)
	want = append(want, second.Stats...)
	require.Equal(t, want, got.Stats)
	require.Len(t, got.ByCodes(parser.CompletionCodeError), 7)
}

func TestParseCCode_MultipleReportsIgnoreTextBetween(t *testing.T) {
	input := `------
P PSTR  02/03/2026 23:28:45 sample 14 0 XSMG200I
======
Select Statistics Completed Successfully.
P PSTR  02/03/2026 23:28:45 ignored 99 0 XSMG200I
some other text
------
P XIPT  02/05/2026 22:45:40 SENDFILE 21 8 XIPT004I
======
`
	got, err := parser.ParseCCode(input)
	require.NoError(t, err)
	require.Len(t, got.Stats, 2)
	require.Equal(t, "sample", got.Stats[0].Description)
	require.Equal(t, "SENDFILE", got.Stats[1].Description)
	require.Equal(t, 8, got.Stats[1].Code)
}

func TestParseCCode_HeadersResetBetweenReports(t *testing.T) {
	// The first report has headers. The second report has no headers, so
	// its lines use the token fallback. The header positions of the first
	// report would read these lines incorrectly.
	input := `P RECID LOG TIME            PNAME        PNUMBER  STEPNAME   CCOD FDBK MSGID
X RECID LOG TIME            APP DESC     USID     NODENAME   CCOD MSGID
------
P PSTR  02/03/2026 23:28:45 sample            14                0      XSMG200I
======
------
P CTRC  02/03/2026 23:28:52 x 7 s 8 2 SCPA001E
X EXFA  02/05/2026 22:45:40 Agent u n 4 EXFA000I
======
`
	got, err := parser.ParseCCode(input)
	require.NoError(t, err)
	require.Len(t, got.Stats, 3)
	require.Equal(t, parser.SummaryStat{
		Type:          "P",
		ID:            parser.CopyTerminationRecord,
		Date:          time.Date(2026, time.February, 3, 23, 28, 52, 0, time.UTC),
		Description:   "x",
		ProcessNumber: "7",
		StepName:      "s",
		Code:          8,
		Feedback:      2,
		MessageID:     "SCPA001E",
	}, got.Stats[1])
	require.Equal(t, "Agent", got.Stats[2].Description)
	require.Equal(t, "u", got.Stats[2].UserID)
	require.Equal(t, "n", got.Stats[2].NodeName)
	require.Equal(t, 4, got.Stats[2].Code)
}

func TestParseCCode_IndentedInput(t *testing.T) {
	for _, name := range []string{"ccode_stats.txt", "ccode_feedback.txt", "ccode_external.txt"} {
		t.Run(name, func(t *testing.T) {
			bs, err := os.ReadFile(filepath.Join("testdata", name))
			require.NoError(t, err)

			want, err := parser.ParseCCode(string(bs))
			require.NoError(t, err)

			lines := strings.Split(string(bs), "\n")
			for i := range lines {
				if lines[i] != "" {
					lines[i] = "    " + lines[i]
				}
			}
			got, err := parser.ParseCCode(strings.Join(lines, "\n"))
			require.NoError(t, err)
			require.Equal(t, want.Stats, got.Stats)
		})
	}

	t.Run("warning code", func(t *testing.T) {
		input := `   P RECID LOG TIME            PNAME        PNUMBER  STEPNAME   CCOD FDBK MSGID
   ------------------------------------------------------------------------------
   P XCPK  02/03/2026 23:28:46 sample            14                4      XCPK005W
   ==============================================================================
`
		got, err := parser.ParseCCode(input)
		require.NoError(t, err)
		require.Len(t, got.Stats, 1)
		require.Equal(t, "sample", got.Stats[0].Description)
		require.Equal(t, "14", got.Stats[0].ProcessNumber)
		require.Equal(t, 4, got.Stats[0].Code)
		require.Equal(t, "XCPK005W", got.Stats[0].MessageID)
	})
}

func TestParseCCode_IncompleteRecords(t *testing.T) {
	const pHeader = "P RECID LOG TIME            PNAME        PNUMBER  STEPNAME   CCOD FDBK MSGID\n"
	const xHeader = "X RECID LOG TIME            APP DESC     USID     NODENAME   CCOD MSGID\n"

	cases := map[string]struct {
		input string
		want  string
	}{
		"process with header, truncated": {
			input: pHeader + "------\nP PSTR  02/03/2026 23:28:45 sample\n======\n",
			want:  "parsing process record: incomplete PSTR record: PNUMBER is blank",
		},
		"process with header, no MSGID": {
			input: pHeader + "------\nP PSTR  02/03/2026 23:28:45 sample            14                0\n======\n",
			want:  "parsing process record: incomplete PSTR record: MSGID is blank",
		},
		"process with header, no time": {
			input: pHeader + "------\nP PSTR  02/03/2026\n======\n",
			want:  "parsing process record: incomplete PSTR record: too few fields",
		},
		"process without header": {
			input: "------\nP PSTR  02/03/2026 23:28:45 sample 14 0\n======\n",
			want:  "parsing process record: incomplete PSTR record: too few fields",
		},
		"external with header": {
			input: xHeader + "------\nX EXFA  02/05/2026 22:45:40 FileAgent    cdadmin  cdnode\n======\n",
			want:  "parsing extra record: incomplete EXFA record: CCOD is blank",
		},
		"external without header": {
			input: "------\nX EXFA  02/05/2026 22:45:40 cdadmin cdnode 0 EXFA000I\n======\n",
			want:  "parsing extra record: incomplete EXFA record: too few fields",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := parser.ParseCCode(tc.input)
			require.EqualError(t, err, tc.want)
		})
	}

	t.Run("blank STEPNAME and FDBK are valid", func(t *testing.T) {
		input := pHeader + "------\nP PSTR  02/03/2026 23:28:45 sample            14                0      XSMG200I\n======\n"
		got, err := parser.ParseCCode(input)
		require.NoError(t, err)
		require.Len(t, got.Stats, 1)
		require.Empty(t, got.Stats[0].StepName)
		require.Equal(t, 0, got.Stats[0].Feedback)
	})
}

func TestParseCCode_SeparatorInMessage(t *testing.T) {
	input := "------\n" +
		"E RNCF  02/05/2026 22:45:40 Remote said ------ then ====== and more\n" +
		"P XIPT  02/05/2026 22:45:40 SENDFILE 21 8 XIPT004I\n" +
		"  ======  \n" +
		"E SUBP  02/05/2026 22:50:40 not parsed\n"
	got, err := parser.ParseCCode(input)
	require.NoError(t, err)
	require.Len(t, got.Stats, 2)
	require.Equal(t, "Remote said ------ then ====== and more", got.Stats[0].Description)
	require.Equal(t, 8, got.Stats[1].Code)

	t.Run("short or mixed lines are not separators", func(t *testing.T) {
		for _, sep := range []string{"-----", "------x", "---=---", "- - - - - -"} {
			_, err := parser.ParseCCode(sep + "\nP PSTR  02/03/2026 23:28:45 sample 14 0 XSMG200I\n======\n")
			require.EqualError(t, err, "no statistics records parsed", sep)
		}
	})
}
