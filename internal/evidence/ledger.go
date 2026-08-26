package evidence

import (
	"encoding/json"
	"errors"
	"io"

	"starshipbuoy/internal/rebuild"
)

func WriteLedger(w io.Writer, entries []rebuild.DecisionLedgerEntry) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, entry := range entries {
		if err := enc.Encode(entry); err != nil {
			return err
		}
	}
	return nil
}

func ReadLedger(r io.Reader) ([]rebuild.DecisionLedgerEntry, error) {
	dec := json.NewDecoder(r)
	var entries []rebuild.DecisionLedgerEntry
	for {
		var entry rebuild.DecisionLedgerEntry
		if err := dec.Decode(&entry); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
