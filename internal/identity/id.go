package identity

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

func New() string   { return hex.EncodeToString(random(16)) }
func Token() string { return hex.EncodeToString(random(32)) }
func Now() string   { return time.Now().UTC().Format(time.RFC3339Nano) }
func random(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}
