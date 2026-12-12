package pages

import (
	"github.com/stiffis/sidraCLI/internal/caps"
	"github.com/stiffis/sidraCLI/internal/clock"
	"github.com/stiffis/sidraCLI/internal/i18n"
	"github.com/stiffis/sidraCLI/internal/intent"
	"github.com/stiffis/sidraCLI/internal/tui/comp"
)

type Section uint8

const (
	SecAppleMusic Section = iota
	SecLibrary
	SecPins
	SecAppleMusicPlaylists
	SecPlaylists
	SecNone
)

type Deps struct {
	Env   *comp.Env
	Clock clock.Clock
}

type Spec struct {
	ID    intent.PageID
	Sec   Section
	Title i18n.Key
	Needs caps.Set
	New   func(d Deps, r intent.Route) comp.Component
}
