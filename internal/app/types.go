package app

import (
	"io"
)

const (
	ExitOK      = 0
	ExitAudit   = 1
	ExitInvalid = 2
)

type Command struct {
	Args   []string
	Stdout io.Writer
	Stderr io.Writer
}

type Options struct {
	ConfigPath   string
	WorkDir      string
	MemoryMiB    int
	Workers      int
	MaxLineBytes int
	MaxOpenFiles int
	Logs         []string
	TimelinePath string
	ReportPath   string
	EvidenceDir  string
	BuoyID       string
	SessionID    string
	Sequence     *int64
	RawSequence  *int64
}
