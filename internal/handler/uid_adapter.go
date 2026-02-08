package handler

import "github.com/jurabek/kvmd/internal/uid"

// uidAdapter wraps uid.Generator to implement uidGenerator interface
type uidAdapter struct {
	gen uid.Generator
}

func newUIDAdapter() *uidAdapter {
	return &uidAdapter{gen: uid.Generator{}}
}

func (a *uidAdapter) New() string {
	return a.gen.New()
}
