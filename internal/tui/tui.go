package tui

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/stiffis/sidraCLI/internal/artwork"
	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/backend/cider"
	"github.com/stiffis/sidraCLI/internal/clock"
	"github.com/stiffis/sidraCLI/internal/config"
	"github.com/stiffis/sidraCLI/internal/i18n"
	"github.com/stiffis/sidraCLI/internal/lyrics"
	lyricsall "github.com/stiffis/sidraCLI/internal/lyrics/all"
	"github.com/stiffis/sidraCLI/internal/persist"
	"github.com/stiffis/sidraCLI/internal/tui/app"
	"github.com/stiffis/sidraCLI/internal/ui/image"
)

func New(d app.Deps) app.Model { return app.New(d) }

func constantRand() float64 { return 0.5 }

func NewModelWithClient(c *cider.Client) tea.Model {
	if c == nil {
		c = cider.NewFromEnv()
	}
	clk := clock.Real{}
	adapter := cider.NewAdapter(c, clk)
	info := adapter.Info()
	cfg := config.Defaults()
	cfg.Language = i18n.Detect(cfg.Language, os.Getenv)
	state, stateErr := persist.Open()
	store, err := artwork.NewStore(artwork.StoreOptions{Clock: clk})
	if err != nil {
		store = nil
	}
	chain := lyrics.NewChain(lyricsall.Providers(), lyrics.Env{Backend: adapter.Facets().Lyrics, Name: info.Name, Clock: clk}, lyricsall.Defaults(info.Kind))
	return app.New(app.Deps{
		Backend:        adapter,
		Backends:       []backend.Descriptor{cider.Descriptor()},
		Config:         cfg,
		Lyrics:         chain,
		Artwork:        store,
		Image:          image.NewRenderer(image.ModeBlocks, image.Caps{}),
		Profile:        lipgloss.ColorProfile(),
		State:          state,
		StateOpenError: stateErr,
		Clock:          clk,
		Rand:           constantRand,
		Strict:         true,
	})
}
