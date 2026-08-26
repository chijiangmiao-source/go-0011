package rebuild

import (
	"math"
	"sort"

	"starshipbuoy/internal/config"
	"starshipbuoy/internal/ingest"
)

type sequencedCandidate struct {
	Candidate
	LogicalSequence int64
	Flags           []string
}

func ExpandSequences(cfg config.ConfigSet, candidates []Candidate) []sequencedCandidate {
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i].Record, candidates[j].Record
		if a.BuoyID != b.BuoyID {
			return a.BuoyID < b.BuoyID
		}
		if a.SessionID != b.SessionID {
			return a.SessionID < b.SessionID
		}
		if !a.ReceivedTimeUTC.Equal(b.ReceivedTimeUTC) {
			return a.ReceivedTimeUTC.Before(b.ReceivedTimeUTC)
		}
		ar, _ := cfg.RelayRank(a.RelaySource)
		br, _ := cfg.RelayRank(b.RelaySource)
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
	type state struct {
		highWater int64
		seen      bool
	}
	states := map[string]state{}
	out := make([]sequencedCandidate, 0, len(candidates))
	for _, c := range candidates {
		buoy, _ := cfg.Buoy(c.Record.BuoyID)
		key := c.Record.BuoyID + "\x00" + c.Record.SessionID
		st := states[key]
		logical := c.Record.Sequence
		flags := []string{}
		if st.seen {
			logical = nearestLogical(c.Record.Sequence, buoy.SequenceModulus, st.highWater)
			delta := logical - st.highWater
			if delta == 1 && c.Record.Sequence == 0 {
				flags = append(flags, "wrap")
			}
			if delta > 1 {
				flags = append(flags, "gap")
				if delta > buoy.MaxForwardJump {
					flags = append(flags, "jump_exceeded")
				}
			}
			if delta < -buoy.ReorderWindow {
				flags = append(flags, "late")
			}
		}
		if !st.seen || logical > st.highWater {
			st.highWater = logical
			st.seen = true
			states[key] = st
		}
		out = append(out, sequencedCandidate{Candidate: c, LogicalSequence: logical, Flags: flags})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return compareSequenced(out[i], out[j], cfg) < 0
	})
	return out
}

func nearestLogical(raw, modulus, highWater int64) int64 {
	if highWater < 0 {
		return raw
	}
	base := highWater / modulus
	best := raw
	bestDist := int64(math.MaxInt64)
	for k := base - 1; k <= base+2; k++ {
		if k < 0 {
			continue
		}
		candidate := raw + k*modulus
		dist := candidate - highWater
		if dist < 0 {
			dist = -dist
		}
		if dist < bestDist || (dist == bestDist && candidate < best) {
			best = candidate
			bestDist = dist
		}
	}
	return best
}

func compareSequenced(a, b sequencedCandidate, cfg config.ConfigSet) int {
	ar, br := a.Record, b.Record
	if ar.BuoyID != br.BuoyID {
		return compareString(ar.BuoyID, br.BuoyID)
	}
	if ar.SessionID != br.SessionID {
		return compareString(ar.SessionID, br.SessionID)
	}
	if a.LogicalSequence != b.LogicalSequence {
		if a.LogicalSequence < b.LogicalSequence {
			return -1
		}
		return 1
	}
	return compareRecord(ar, br, cfg)
}

func compareRecord(a, b ingest.RecordEnvelope, cfg config.ConfigSet) int {
	if !a.ReceivedTimeUTC.Equal(b.ReceivedTimeUTC) {
		if a.ReceivedTimeUTC.Before(b.ReceivedTimeUTC) {
			return -1
		}
		return 1
	}
	ar, _ := cfg.RelayRank(a.RelaySource)
	br, _ := cfg.RelayRank(b.RelaySource)
	if ar != br {
		if ar < br {
			return -1
		}
		return 1
	}
	if !a.DeviceTimeUTC.Equal(b.DeviceTimeUTC) {
		if a.DeviceTimeUTC.Before(b.DeviceTimeUTC) {
			return -1
		}
		return 1
	}
	if a.EventType != b.EventType {
		return compareString(a.EventType, b.EventType)
	}
	if a.PayloadDigest != b.PayloadDigest {
		return compareString(a.PayloadDigest, b.PayloadDigest)
	}
	return compareString(a.ContentDigest, b.ContentDigest)
}

func compareString(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
