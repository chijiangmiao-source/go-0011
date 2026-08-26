package ingest

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode/utf8"

	"starshipbuoy/internal/config"
)

const DefaultMaxLineBytes = 4 * 1024 * 1024

func DecodeFiles(cfg config.ConfigSet, paths []string, maxLineBytes, workers int) ([]RecordEnvelope, []Issue, error) {
	if maxLineBytes <= 0 {
		maxLineBytes = DefaultMaxLineBytes
	}
	if workers <= 0 {
		workers = 1
	}
	unique, dupIssues := uniqueSortedPaths(paths)
	var records []RecordEnvelope
	var issues []Issue
	var firstErr error
	issues = append(issues, dupIssues...)
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for _, path := range unique {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			fileRecords, fileIssues, err := DecodeFile(cfg, path, maxLineBytes)
			records = append(records, fileRecords...)
			issues = append(issues, fileIssues...)
			if err != nil {
				firstErr = err
			}
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, issues, firstErr
	}
	SortIssues(issues)
	return records, issues, nil
}

func DecodeFile(cfg config.ConfigSet, path string, maxLineBytes int) ([]RecordEnvelope, []Issue, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, []Issue{FatalIssue("input_unreadable", cleanPath(path), 0, err.Error())}, err
	}
	defer f.Close()
	return DecodeReader(cfg, cleanPath(path), f, maxLineBytes)
}

func DecodeReader(cfg config.ConfigSet, name string, r io.Reader, maxLineBytes int) ([]RecordEnvelope, []Issue, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	var records []RecordEnvelope
	var issues []Issue
	for line := 1; scanner.Scan(); line++ {
		raw := append([]byte(nil), scanner.Bytes()...)
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		record, issue := decodeLine(cfg, name, line, raw)
		if issue != nil {
			issues = append(issues, *issue)
			continue
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		issues = append(issues, FatalIssue("input_read_failed", name, 0, err.Error()))
		return records, issues, err
	}
	return records, issues, nil
}

func decodeLine(cfg config.ConfigSet, file string, line int, raw []byte) (RecordEnvelope, *Issue) {
	var rec InputRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return RecordEnvelope{}, auditIssue("malformed_json", file, line, "", "", nil, "line is not valid JSON", err.Error())
	}
	seq := rec.Sequence
	if !validTextID(rec.BuoyID) || !validTextID(rec.SessionID) || rec.EventType == "" {
		return RecordEnvelope{}, auditIssue("missing_or_invalid_field", file, line, rec.BuoyID, rec.SessionID, &seq, "required identifier field is missing or invalid", "")
	}
	buoy, ok := cfg.Buoy(rec.BuoyID)
	if !ok {
		return RecordEnvelope{}, auditIssue("unknown_buoy", file, line, rec.BuoyID, rec.SessionID, &seq, "buoy is not present in config", "")
	}
	if rec.Sequence < 0 || rec.Sequence >= buoy.SequenceModulus {
		return RecordEnvelope{}, auditIssue("sequence_out_of_range", file, line, rec.BuoyID, rec.SessionID, &seq, "sequence is outside buoy modulus", "")
	}
	if _, ok := cfg.RelayRank(rec.RelaySource); !ok {
		return RecordEnvelope{}, auditIssue("invalid_relay_source", file, line, rec.BuoyID, rec.SessionID, &seq, "relay_source is not configured", "")
	}
	device, err := parseStrictTime(rec.DeviceTime)
	if err != nil {
		return RecordEnvelope{}, auditIssue("invalid_device_time", file, line, rec.BuoyID, rec.SessionID, &seq, "device_time must be strict RFC3339Nano with timezone", err.Error())
	}
	received, err := parseStrictTime(rec.ReceivedTime)
	if err != nil {
		return RecordEnvelope{}, auditIssue("invalid_received_time", file, line, rec.BuoyID, rec.SessionID, &seq, "received_time must be strict RFC3339Nano with timezone", err.Error())
	}
	if len(rec.Payload) == 0 {
		return RecordEnvelope{}, auditIssue("missing_payload", file, line, rec.BuoyID, rec.SessionID, &seq, "payload is required", "")
	}
	canon, err := CanonicalJSON(rec.Payload)
	if err != nil {
		return RecordEnvelope{}, auditIssue("invalid_payload", file, line, rec.BuoyID, rec.SessionID, &seq, "payload must be valid JSON", err.Error())
	}
	rec.DeviceTime = FormatUTC(device)
	rec.ReceivedTime = FormatUTC(received)
	payloadDigest := Digest(canon)
	contentDigest := Digest(rec.BuoyID, rec.SessionID, fmt.Sprint(rec.Sequence), rec.DeviceTime, rec.ReceivedTime, rec.RelaySource, rec.EventType, canon)
	return RecordEnvelope{
		InputRecord:      rec,
		File:             file,
		Line:             line,
		DeviceTimeUTC:    device,
		ReceivedTimeUTC:  received,
		CanonicalPayload: canon,
		PayloadDigest:    payloadDigest,
		ContentDigest:    contentDigest,
	}, nil
}

func parseStrictTime(s string) (time.Time, error) {
	if s == "" || !(bytes.Contains([]byte(s), []byte("Z")) || bytes.ContainsAny([]byte(s), "+-")) {
		return time.Time{}, fmt.Errorf("timezone offset missing")
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func FormatUTC(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func (p *jsonRawPayload) UnmarshalJSON(data []byte) error {
	*p = append((*p)[:0], data...)
	return nil
}

func (p jsonRawPayload) MarshalJSON() ([]byte, error) {
	if len(p) == 0 {
		return []byte("null"), nil
	}
	return append([]byte(nil), p...), nil
}

func validTextID(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s)
}

func cleanPath(path string) string {
	if path == "" {
		return path
	}
	if abs, err := filepath.Abs(path); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(path)
}

func auditIssue(code, file string, line int, buoyID, sessionID string, sequence *int64, message, detail string) *Issue {
	return &Issue{Code: code, Severity: SeverityAudit, File: file, Line: line, BuoyID: buoyID, SessionID: sessionID, Sequence: sequence, Message: message, Detail: detail}
}

func FatalIssue(code, file string, line int, detail string) Issue {
	return Issue{Code: code, Severity: SeverityFatal, File: file, Line: line, Message: "input is not processable", Detail: detail}
}
