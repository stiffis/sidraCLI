package persistsvc

import (
	"context"

	"github.com/stiffis/sidraCLI/internal/persist"
)

type Deps struct {
	Ctx   context.Context
	Store *persist.Store
}
