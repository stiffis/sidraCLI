package artsvc

import (
	"context"

	"github.com/stiffis/sidraCLI/internal/artwork"
	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/music"
)

type Deps struct {
	Ctx     context.Context
	Store   *artwork.Store
	Backend backend.Backend
}

type Request struct {
	Token uint16
	Ref   music.ArtworkRef
	Px    int
}
