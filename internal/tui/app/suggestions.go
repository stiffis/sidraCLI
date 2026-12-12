package app

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/stiffis/sidraCLI/internal/backend"
)

type catalogHints struct {
	generation  uint64
	cancel      context.CancelFunc
	items       []string
	query, hint string
}

func (h *catalogHints) Complete(query string) []string {
	if query != h.query {
		return nil
	}
	return h.items
}
func (h *catalogHints) reset() {
	if h.cancel != nil {
		h.cancel()
		h.cancel = nil
	}
	h.generation++
	h.query, h.hint = "", ""
	h.items = nil
}

type hintsMsg struct {
	generation uint64
	query      string
	items      []string
}

func (a *App) updateSuggestions() {
	h := &a.suggest
	if selected, _ := a.input.Candidates(); selected != nil {
		return
	}
	query := a.input.Value()
	if query == h.query {
		return
	}
	h.reset()
	if a.deps.Backend == nil || len([]rune(strings.TrimSpace(query))) < 2 {
		return
	}
	src, ok := a.deps.Backend.Facets().Catalog.(backend.SearchSuggester)
	if !ok {
		return
	}
	ctx, cancel := context.WithCancel(a.ctx)
	h.cancel, h.query = cancel, query
	generation := h.generation
	a.cmds = append(a.cmds, func() tea.Msg {
		timer := time.NewTimer(220 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
		}
		items, err := src.Suggest(ctx, query)
		if err != nil || ctx.Err() != nil {
			return nil
		}
		return hintsMsg{generation, query, items}
	})
}
