package evidence

import (
	"fmt"
	"os"
	"path/filepath"

	"starshipbuoy/internal/rebuild"
)

func Publish(timelinePath, reportPath, evidenceDir string, result rebuild.Result) error {
	if err := os.MkdirAll(filepath.Dir(timelinePath), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(reportPath), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(evidenceDir, 0o755); err != nil {
		return err
	}
	if err := writeFile(timelinePath, func(f *os.File) error { return WriteTimeline(f, result.Timeline) }); err != nil {
		return fmt.Errorf("publish timeline: %w", err)
	}
	if err := writeFile(reportPath, func(f *os.File) error { return WriteReport(f, result.Report) }); err != nil {
		return fmt.Errorf("publish report: %w", err)
	}
	decorated := decorateLedger(result.Ledger)
	index := BuildIndex(decorated)
	if err := writeFile(filepath.Join(evidenceDir, "metadata.json"), func(f *os.File) error {
		return WriteStoreMetadata(f, BuildMetadata(rebuild.Result{Ledger: decorated, Report: result.Report}))
	}); err != nil {
		return fmt.Errorf("publish metadata: %w", err)
	}
	if err := writeFile(filepath.Join(evidenceDir, "index.json"), func(f *os.File) error { return WriteIndex(f, index) }); err != nil {
		return fmt.Errorf("publish index: %w", err)
	}
	ledgerPath := filepath.Join(evidenceDir, "ledger.jsonl")
	if err := writeFile(ledgerPath, func(f *os.File) error { return WriteLedger(f, decorated) }); err != nil {
		return fmt.Errorf("publish ledger: %w", err)
	}
	return nil
}

func writeFile(path string, write func(*os.File) error) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := write(f); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
