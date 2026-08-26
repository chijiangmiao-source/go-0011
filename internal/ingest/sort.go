package ingest

import (
	"path/filepath"
	"sort"
)

func SortIssues(issues []Issue) {
	sort.SliceStable(issues, func(i, j int) bool {
		a, b := issues[i], issues[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Digest < b.Digest
	})
}

func SortEnvelopes(records []RecordEnvelope, relayRank func(string) (int, bool)) {
	sort.SliceStable(records, func(i, j int) bool {
		a, b := records[i], records[j]
		if a.BuoyID != b.BuoyID {
			return a.BuoyID < b.BuoyID
		}
		if a.SessionID != b.SessionID {
			return a.SessionID < b.SessionID
		}
		if !a.ReceivedTimeUTC.Equal(b.ReceivedTimeUTC) {
			return a.ReceivedTimeUTC.Before(b.ReceivedTimeUTC)
		}
		ar, _ := relayRank(a.RelaySource)
		br, _ := relayRank(b.RelaySource)
		if ar != br {
			return ar < br
		}
		if !a.DeviceTimeUTC.Equal(b.DeviceTimeUTC) {
			return a.DeviceTimeUTC.Before(b.DeviceTimeUTC)
		}
		if a.Sequence != b.Sequence {
			return a.Sequence < b.Sequence
		}
		if a.EventType != b.EventType {
			return a.EventType < b.EventType
		}
		if a.PayloadDigest != b.PayloadDigest {
			return a.PayloadDigest < b.PayloadDigest
		}
		return a.ContentDigest < b.ContentDigest
	})
}

func uniqueSortedPaths(paths []string) ([]string, []Issue) {
	seen := make(map[string]bool, len(paths))
	var unique []string
	var issues []Issue
	for _, path := range paths {
		clean := cleanPath(path)
		if seen[clean] {
			issues = append(issues, Issue{Code: "duplicate_input_argument", Severity: SeverityAudit, File: clean, Line: 0, Message: "input path was supplied more than once"})
			continue
		}
		seen[clean] = true
		unique = append(unique, clean)
	}
	sort.Slice(unique, func(i, j int) bool {
		return filepath.ToSlash(unique[i]) < filepath.ToSlash(unique[j])
	})
	return unique, issues
}

func NormalizeInputPaths(paths []string) ([]string, []Issue) {
	return uniqueSortedPaths(paths)
}
