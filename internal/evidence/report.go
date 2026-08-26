package evidence

import (
	"encoding/json"
	"io"

	"starshipbuoy/internal/rebuild"
)

func WriteReport(w io.Writer, report rebuild.SummaryReport) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(report)
}

func WriteTimeline(w io.Writer, entries []rebuild.TimelineEntry) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, entry := range entries {
		if err := enc.Encode(entry); err != nil {
			return err
		}
	}
	return nil
}
