package proxy

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

type Proxy struct {
	ID            string
	Address       string
	FailureCount  int
	CooldownUntil time.Time
	LastUsedAt    time.Time
}

func (p Proxy) IsAvailable(now time.Time) bool {
	return !now.Before(p.CooldownUntil)
}

func generateID(address string) string {
	hash := sha256.Sum256([]byte(address))

	return hex.EncodeToString(hash[:])
}
