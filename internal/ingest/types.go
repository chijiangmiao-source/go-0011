package ingest

import "time"

type Severity string

const (
	SeverityAudit Severity = "audit"
	SeverityFatal Severity = "fatal"
)

type Issue struct {
	Code      string   `json:"code"`
	Severity  Severity `json:"severity"`
	File      string   `json:"file"`
	Line      int      `json:"line"`
	BuoyID    string   `json:"buoy_id,omitempty"`
	SessionID string   `json:"session_id,omitempty"`
	Sequence  *int64   `json:"sequence,omitempty"`
	Message   string   `json:"message"`
	Detail    string   `json:"detail,omitempty"`
	Digest    string   `json:"-"`
}

type InputRecord struct {
	BuoyID       string         `json:"buoy_id"`
	SessionID    string         `json:"session_id"`
	Sequence     int64          `json:"sequence"`
	DeviceTime   string         `json:"device_time"`
	ReceivedTime string         `json:"received_time"`
	RelaySource  string         `json:"relay_source"`
	EventType    string         `json:"event_type"`
	Payload      jsonRawPayload `json:"payload"`
}

type jsonRawPayload []byte

type RecordEnvelope struct {
	InputRecord
	File             string
	Line             int
	DeviceTimeUTC    time.Time
	ReceivedTimeUTC  time.Time
	CanonicalPayload string
	PayloadDigest    string
	ContentDigest    string
}

type Origin struct {
	File string `json:"file"`
	Line int    `json:"line"`
}
