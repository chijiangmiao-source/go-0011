package spool_test

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"

	"starshipbuoy/internal/spool"
)

func TestModel_MergeArtifactsStreamsWithinResourceLimits(t *testing.T) {
	tests := []struct {
		name      string
		blocks    int
		perBlock  int
		maxOpen   int
		maxBytes  uint64
		corruptAt int
	}{
		{
			name:      "fan-in does not retain every block and a copied output",
			blocks:    8,
			perBlock:  10000,
			maxOpen:   8,
			maxBytes:  64 << 20,
			corruptAt: -1,
		},
		{
			name:      "a read error in a cursor is propagated",
			blocks:    2,
			perBlock:  2,
			maxOpen:   2,
			corruptAt: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			line := []byte("{}\n")
			contents := bytes.Repeat(line, tc.perBlock)
			artifacts := make([]spool.ArtifactSummary, 0, tc.blocks)
			for i := 0; i < tc.blocks; i++ {
				path := filepath.Join(dir, "block-"+string(rune('a'+i))+".jsonl")
				blockContents := contents
				if i == tc.corruptAt {
					blockContents = append(append([]byte(nil), contents...), []byte("{not-json\n")...)
				}
				if err := os.WriteFile(path, blockContents, 0o644); err != nil {
					t.Fatal(err)
				}
				artifacts = append(artifacts, spool.ArtifactSummary{Path: filepath.ToSlash(path), Count: tc.perBlock})
			}

			runtime.GC()
			oldGC := debug.SetGCPercent(20)
			defer debug.SetGCPercent(oldGC)
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			records, _, err := spool.MergeArtifacts(dir, artifacts, func(string) (int, bool) { return 0, true }, tc.maxOpen)
			runtime.ReadMemStats(&after)
			if tc.corruptAt >= 0 {
				if err == nil {
					t.Fatal("MergeArtifacts returned nil error for malformed JSON in an input cursor")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if want := tc.blocks * tc.perBlock; len(records) != want {
				t.Fatalf("merged records = %d, want %d", len(records), want)
			}
			if allocated := after.HeapSys - before.HeapSys; allocated > tc.maxBytes {
				t.Fatalf("merge allocated %d bytes, want at most %d; fan-in must use record cursors and bounded buffers", allocated, tc.maxBytes)
			}
		})
	}
}
