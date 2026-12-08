package journal

import (
	"crypto/rand"
	"encoding/hex"
)

// NewRunID returns a short random id shared by every entry of one run.
func NewRunID() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return "r-" + hex.EncodeToString(b)
}
