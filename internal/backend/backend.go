package backend

import (
	"github.com/stiffis/sidraCLI/internal/caps"
	"github.com/stiffis/sidraCLI/internal/music"
)

type Info struct {
	Kind     string
	Name     string
	Endpoint string
}

type StatusRequest struct {
	Want   music.FieldMask
	Expect *music.Expectation
}

type Backend interface {
	Info() Info
	Facets() Facets
	Caps() caps.Set
	Close() error
}
