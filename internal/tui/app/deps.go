package app

import (
	"github.com/muesli/termenv"

	"github.com/stiffis/sidraCLI/internal/artwork"
	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/clock"
	"github.com/stiffis/sidraCLI/internal/config"
	"github.com/stiffis/sidraCLI/internal/lyrics"
	"github.com/stiffis/sidraCLI/internal/persist"
	"github.com/stiffis/sidraCLI/internal/secret"
	"github.com/stiffis/sidraCLI/internal/term/probe"
	"github.com/stiffis/sidraCLI/internal/ui/image"
)

type Deps struct {
	Backend        backend.Backend
	Backends       []backend.Descriptor
	Config         *config.Effective
	Store          *config.Store
	Secrets        *secret.Store
	Lyrics         *lyrics.Chain
	Artwork        *artwork.Store
	Image          image.Renderer
	Probe          probe.Result
	Profile        termenv.Profile
	State          *persist.Store
	StateOpenError error
	Clock          clock.Clock
	Rand           func() float64
	Version        string
	Strict         bool
	Clipboard      func(string)
}
