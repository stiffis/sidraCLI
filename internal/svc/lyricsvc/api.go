package lyricsvc

import (
	"context"

	"github.com/stiffis/sidraCLI/internal/clock"
	"github.com/stiffis/sidraCLI/internal/lyrics"
)

type Deps struct {
	Ctx   context.Context
	Chain *lyrics.Chain
	Clock clock.Clock
}
