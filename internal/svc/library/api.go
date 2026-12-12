package library

import (
	"context"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/clock"
)

type Deps struct {
	Ctx     context.Context
	Backend backend.Backend
	Clock   clock.Clock
}
