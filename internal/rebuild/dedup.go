package rebuild

import (
	"sort"

	"starshipbuoy/internal/ingest"
)

func FoldDuplicates(records []ingest.RecordEnvelope) []Candidate {
	byDigest := make(map[string]*Candidate, len(records))
	for _, record := range records {
		origin := ingest.Origin{File: record.File, Line: record.Line}
		if existing := byDigest[record.ContentDigest]; existing != nil {
			existing.Origins = append(existing.Origins, origin)
			existing.DuplicateCount++
			continue
		}
		byDigest[record.ContentDigest] = &Candidate{
			Record:         record,
			Origins:        []ingest.Origin{origin},
			DuplicateCount: 1,
		}
	}
	out := make([]Candidate, 0, len(byDigest))
	for _, candidate := range byDigest {
		sort.Slice(candidate.Origins, func(i, j int) bool {
			if candidate.Origins[i].File != candidate.Origins[j].File {
				return candidate.Origins[i].File < candidate.Origins[j].File
			}
			return candidate.Origins[i].Line < candidate.Origins[j].Line
		})
		out = append(out, *candidate)
	}
	return out
}
