package ingest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"starshipbuoy/internal/ingest"
)

func TestModel_DecodeFilesPreservesEveryRecordInNormalizedPathOrder(t *testing.T) {
	dir := t.TempDir()
	firstPath := filepath.Join(dir, "a-large.jsonl")
	lastPath := filepath.Join(dir, "z-small.jsonl")

	const firstCount = 50000
	var large strings.Builder
	for line := 1; line <= firstCount; line++ {
		large.WriteString(validLine("b1", fmt.Sprintf("session-%05d", line), line%10, "satellite", fmt.Sprintf(`{"record":%d}`, line)))
		large.WriteByte('\n')
	}
	if err := os.WriteFile(firstPath, []byte(large.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lastPath, []byte(validLine("b1", "last-session", 1, "satellite", `{"record":"last"}`)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		workers int
	}{
		{name: "single worker baseline", workers: 1},
		{name: "eight workers", workers: 8},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records, issues, err := ingest.DecodeFiles(testConfig(), []string{lastPath, firstPath}, ingest.DefaultMaxLineBytes, tc.workers)
			if err != nil {
				t.Fatalf("DecodeFiles() error = %v", err)
			}
			if len(issues) != 0 {
				t.Fatalf("DecodeFiles() issues = %+v, want none for valid inputs", issues)
			}
			if got, want := len(records), firstCount+1; got != want {
				t.Fatalf("DecodeFiles() returned %d records, want %d", got, want)
			}

			cleanFirst, err := filepath.Abs(firstPath)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < firstCount; i++ {
				if records[i].File != cleanFirst || records[i].Line != i+1 {
					t.Fatalf("record[%d] origin = %q:%d, want %q:%d", i, records[i].File, records[i].Line, cleanFirst, i+1)
				}
			}
			cleanLast, err := filepath.Abs(lastPath)
			if err != nil {
				t.Fatal(err)
			}
			if got := records[firstCount]; got.File != cleanLast || got.Line != 1 {
				t.Fatalf("last record origin = %q:%d, want %q:1", got.File, got.Line, cleanLast)
			}
		})
	}
}
