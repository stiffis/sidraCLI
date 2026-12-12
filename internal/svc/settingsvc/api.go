package settingsvc

import (
	"context"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/clock"
	"github.com/stiffis/sidraCLI/internal/config"
	"github.com/stiffis/sidraCLI/internal/secret"
)

type Deps struct {
	Ctx      context.Context
	Eff      *config.Effective
	Store    *config.Store
	Secrets  *secret.Store
	Backends []backend.Descriptor
	Clock    clock.Clock
}
