package spool

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

func FileSummary(path string) (InputSummary, error) {
	f, err := os.Open(path)
	if err != nil {
		return InputSummary{}, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return InputSummary{}, err
	}
	return InputSummary{Path: path, Size: n, SHA256: hex.EncodeToString(h.Sum(nil))}, nil
}

func BytesSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
