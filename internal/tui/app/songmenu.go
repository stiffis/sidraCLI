package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/event"
	"github.com/stiffis/sidraCLI/internal/i18n"
	"github.com/stiffis/sidraCLI/internal/intent"
	"github.com/stiffis/sidraCLI/internal/music"
	"github.com/stiffis/sidraCLI/internal/tui/comp"
	"github.com/stiffis/sidraCLI/internal/ui/keymap"
	"github.com/stiffis/sidraCLI/internal/ui/layout"
	"github.com/stiffis/sidraCLI/internal/ui/lineinput"
	"github.com/stiffis/sidraCLI/internal/ui/text"
	"github.com/stiffis/sidraCLI/internal/ui/theme"
)

type menuEntry struct{ label, action, playlist string }
type songMenu struct {
	song   music.ItemRef
	title  string
	rows   []menuEntry
	cursor int
	name   *lineinput.Model
	rev    uint64
}
type songSavedMsg struct {
	owner            backend.Backend
	action, playlist string
	err              error
}

func (m *songMenu) Rev() uint64 { return m.rev }
func (m *songMenu) View(env *comp.Env, box comp.Box) []string {
	rows := make([]string, box.H)
	blank := text.Pad("", box.W)
	for i := range rows {
		rows[i] = blank
	}
	if box.H == 0 {
		return rows
	}
	rows[0] = env.Theme.Paint(theme.TextStrong, text.Pad(" "+m.title, box.W))
	if m.name != nil {
		if box.H > 1 {
			value, caret := m.name.View(max(0, box.W-4))
			before := ansi.Cut(value, 0, caret)
			rows[1] = text.Pad(" › "+before+"▏"+strings.TrimPrefix(value, before), box.W)
		}
		return rows
	}
	start := max(0, m.cursor-box.H+2)
	for i := start; i < len(m.rows) && i-start+1 < box.H; i++ {
		prefix := "   "
		role := theme.Text
		if i == m.cursor {
			prefix = " › "
			role = theme.Selection
		}
		rows[i-start+1] = env.Theme.Paint(role, text.Pad(prefix+m.rows[i].label, box.W))
	}
	return rows
}
func (a *App) openSongMenu() {
	if a.savingSong || a.songMenu != nil || a.deps.Backend == nil || a.deps.Backend.Facets().SongLibrary == nil {
		return
	}
	actor, ctx := a.actor()
	var ref music.ItemRef
	var title string
	if src, ok := actor.(interface{ SelectedSong() music.Track }); ok {
		song := src.SelectedSong()
		ref, title = song.Ref, song.Title
	} else if sel, v := a.selection(actor); v != nil {
		refs := sel.Refs(v.Cursor, v.Cursor)
		labels := sel.Labels(v.Cursor, v.Cursor)
		if len(refs) > 0 {
			ref = refs[0]
		}
		if len(labels) > 0 {
			title = labels[0]
		}
	} else if grid, ok := actor.(interface{ Current() music.Item }); ok {
		item := grid.Current()
		ref, title = item.Ref, item.Title
	} else if ctx == keymap.CtxNowPlaying || ctx == keymap.CtxLyrics {
		song := a.play.Status().Track
		ref, title = song.Ref, song.Title
	}
	if ref.Kind != music.KindSong || ref.IsZero() {
		a.notice(event.SevInfo, i18n.ContentChooseSong)
		return
	}
	t := a.env.Text.T
	a.songMenu = &songMenu{song: ref, title: t(i18n.ContentSongActions) + " · " + title, rev: 1, rows: []menuEntry{
		{label: t(i18n.ContentFavorite), action: "favorite"}, {label: t(i18n.ContentSaveLibrary), action: "library"},
		{label: t(i18n.ContentAddPlaylist), action: "pick"}, {label: t(i18n.ContentNewPlaylist), action: "create"},
	}}
	a.keys.Reset()
	a.setRegion(int(layout.RegOverlay), a.songMenu)
	a.setMode(keymap.ModeOverlay)
	a.relayoutInput()
}
func (a *App) closeSongMenu() {
	if a.songMenu == nil {
		return
	}
	a.songMenu = nil
	a.setRegion(int(layout.RegOverlay), nil)
	a.setMode(keymap.ModeNormal)
	a.relayoutInput()
}
func (a *App) editPlaylistName(key tea.KeyMsg) {
	m := a.songMenu
	if key.Type == tea.KeyEsc {
		a.closeSongMenu()
		return
	}
	res := m.name.Update(key)
	m.rev++
	if res.Event == lineinput.EventSubmit && strings.TrimSpace(res.Value) != "" {
		a.saveSong("create", "", res.Value)
	}
}
func (a *App) songMenuKey(key keymap.Key) {
	m := a.songMenu
	switch key {
	case keymap.T(tea.KeyEsc):
		a.closeSongMenu()
		return
	case keymap.R('j'):
		m.cursor = min(m.cursor+1, len(m.rows)-1)
	case keymap.R('k'):
		m.cursor = max(m.cursor-1, 0)
	case keymap.T(tea.KeyEnter):
		if m.cursor < 0 || m.cursor >= len(m.rows) {
			return
		}
		row := m.rows[m.cursor]
		switch row.action {
		case "pick":
			m.rows = []menuEntry{{label: a.env.Text.T(i18n.ContentNewPlaylist), action: "create"}}
			for _, p := range a.lib.Playlists() {
				m.rows = append(m.rows, menuEntry{label: p.Name, action: "playlist", playlist: p.Ref.ID})
			}
			m.cursor = 0
			m.title = row.label
		case "create":
			m.name = lineinput.New()
			m.name.Reset("", lineinput.Options{Max: 128})
			m.title = a.env.Text.T(i18n.ContentPlaylistName)
		default:
			a.saveSong(row.action, row.playlist, "")
		}
	}
	m.rev++
}
func (a *App) saveSong(action, playlist, name string) {
	owner, ref, ctx := a.deps.Backend, a.songMenu.song, a.ctx
	src := owner.Facets().SongLibrary
	a.closeSongMenu()
	if src == nil {
		return
	}
	a.savingSong = true
	a.cmds = append(a.cmds, func() tea.Msg {
		return songSavedMsg{owner: owner, action: action, playlist: playlist, err: src.SaveSong(ctx, ref, action, playlist, name)}
	})
}

func (a *App) refreshSongLibrary(msg songSavedMsg) {
	switch msg.action {
	case "playlist":
		a.pump(a.lib.PlaylistChanged(music.ItemRef{Kind: music.KindPlaylist, Origin: music.OriginLibrary, ID: msg.playlist}))
	case "create":
		a.pump(a.lib.PlaylistChanged(music.ItemRef{}))
	}
	route, _ := a.router.Current()
	switch route.Page {
	case intent.PageSongs, intent.PageRecentlyAdded, intent.PageAlbums, intent.PageArtists:
		a.load(route)
	}
}
