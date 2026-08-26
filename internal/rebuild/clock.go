package rebuild

import (
	"bytes"
	"encoding/json"
	"math"
	"sort"
	"time"

	"starshipbuoy/internal/config"
	"starshipbuoy/internal/ingest"
)

type clockResult struct {
	Corrected  *string
	Confidence string
	Method     string
	Anchors    []int64
	Flags      []string
}

func BuildAnchors(cfg config.ConfigSet, groups []CandidateGroup) map[string][]ClockAnchor {
	anchors := map[string][]ClockAnchor{}
	lastDevice := map[string]time.Time{}
	for _, group := range groups {
		record := group.Winner.Record
		if record.EventType != "time_sync" {
			continue
		}
		buoy, _ := cfg.Buoy(record.BuoyID)
		key := record.BuoyID + "\x00" + record.SessionID
		anchor := parseAnchorPayload(record, group.LogicalSequence)
		if anchor.Valid && anchor.UncertaintyNS > buoy.MaxSyncUncertaintyNS {
			anchor.Valid = false
			anchor.Reason = "uncertainty_exceeded"
		}
		if anchor.Valid {
			if prev, ok := lastDevice[key]; ok && !record.DeviceTimeUTC.After(prev) {
				anchor.Valid = false
				anchor.Reason = "device_time_not_increasing"
			} else {
				lastDevice[key] = record.DeviceTimeUTC
			}
		}
		anchors[key] = append(anchors[key], anchor)
	}
	for key := range anchors {
		sort.Slice(anchors[key], func(i, j int) bool {
			return anchors[key][i].DeviceTime.Before(anchors[key][j].DeviceTime)
		})
	}
	return anchors
}

func CorrectClock(cfg config.ConfigSet, group CandidateGroup, anchors []ClockAnchor) clockResult {
	record := group.Winner.Record
	buoy, _ := cfg.Buoy(record.BuoyID)
	valid := make([]ClockAnchor, 0, len(anchors))
	for _, anchor := range anchors {
		if anchor.Valid {
			valid = append(valid, anchor)
		}
	}
	if len(valid) == 0 {
		return clockResult{Confidence: "untrusted", Method: "none", Flags: []string{"no_valid_anchor"}}
	}
	var left *ClockAnchor
	var right *ClockAnchor
	for i := range valid {
		a := valid[i]
		if !a.DeviceTime.After(record.DeviceTimeUTC) {
			left = &valid[i]
		}
		if !a.DeviceTime.Before(record.DeviceTimeUTC) {
			right = &valid[i]
			break
		}
	}
	if left != nil && right != nil {
		return interpolateClock(record.DeviceTimeUTC, *left, *right, buoy, group.Conflict)
	}
	nearest := left
	if nearest == nil {
		nearest = right
	}
	distance := absDuration(record.DeviceTimeUTC.Sub(nearest.DeviceTime))
	if distance <= time.Duration(buoy.MaxAnchorDistanceNS) {
		corrected := ingest.FormatUTC(record.DeviceTimeUTC.Add(nearest.Offset))
		return clockResult{Corrected: &corrected, Confidence: "medium", Method: "constant_extrapolation", Anchors: []int64{nearest.LogicalSequence}, Flags: []string{"extrapolated"}}
	}
	return clockResult{Confidence: "untrusted", Method: "none", Flags: []string{"no_valid_anchor"}}
}

func interpolateClock(device time.Time, left, right ClockAnchor, buoy config.BuoyConfig, syncConflict bool) clockResult {
	if left.LogicalSequence == right.LogicalSequence {
		corrected := ingest.FormatUTC(device.Add(left.Offset))
		return clockResult{Corrected: &corrected, Confidence: "high", Method: "anchor", Anchors: []int64{left.LogicalSequence}}
	}
	span := right.DeviceTime.Sub(left.DeviceTime).Nanoseconds()
	pos := device.Sub(left.DeviceTime).Nanoseconds()
	delta := right.Offset.Nanoseconds() - left.Offset.Nanoseconds()
	offset := left.Offset.Nanoseconds() + (delta*pos)/span
	corrected := ingest.FormatUTC(device.Add(time.Duration(offset)))
	flags := []string{}
	confidence := "high"
	method := "linear_interpolation"
	if math.Abs(float64(delta)/float64(span)*1_000_000) > buoy.AllowedDriftPPM {
		flags = append(flags, "drift_exceeded")
		confidence = "low"
	}
	if span > buoy.MaxAnchorGapNS {
		flags = append(flags, "anchor_gap_exceeded")
		confidence = "low"
	}
	if syncConflict {
		confidence = "low"
	}
	return clockResult{Corrected: &corrected, Confidence: confidence, Method: method, Anchors: []int64{left.LogicalSequence, right.LogicalSequence}, Flags: flags}
}

func parseAnchorPayload(record ingest.RecordEnvelope, logical int64) ClockAnchor {
	var payload struct {
		ReferenceTime string `json:"reference_time"`
		UncertaintyNS int64  `json:"uncertainty_ns"`
	}
	dec := json.NewDecoder(bytes.NewBufferString(record.CanonicalPayload))
	if err := dec.Decode(&payload); err != nil {
		return ClockAnchor{LogicalSequence: logical, DeviceTime: record.DeviceTimeUTC, Valid: false, Reason: "invalid_sync_payload"}
	}
	ref, err := time.Parse(time.RFC3339Nano, payload.ReferenceTime)
	if err != nil {
		return ClockAnchor{LogicalSequence: logical, DeviceTime: record.DeviceTimeUTC, Valid: false, Reason: "invalid_reference_time"}
	}
	return ClockAnchor{
		LogicalSequence: logical,
		DeviceTime:      record.DeviceTimeUTC,
		ReferenceTime:   ref.UTC(),
		Offset:          ref.UTC().Sub(record.DeviceTimeUTC),
		UncertaintyNS:   payload.UncertaintyNS,
		Valid:           true,
	}
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
