package uid

import (
	"crypto/rand"
	"encoding/hex"
)

type Generator struct{}

func (Generator) New() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
