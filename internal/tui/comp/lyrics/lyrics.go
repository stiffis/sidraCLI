package lyrics

import (
	"strings"
	"time"

	"github.com/stiffis/sidraCLI/internal/caps"
	"github.com/stiffis/sidraCLI/internal/event"
	"github.com/stiffis/sidraCLI/internal/i18n"
	"github.com/stiffis/sidraCLI/internal/intent"
	"github.com/stiffis/sidraCLI/internal/music"
	"github.com/stiffis/sidraCLI/internal/tui/comp"
	"github.com/stiffis/sidraCLI/internal/tui/comp/tracklist/pane"
	"github.com/stiffis/sidraCLI/internal/ui/keymap"
	"github.com/stiffis/sidraCLI/internal/ui/listview"
	"github.com/stiffis/sidraCLI/internal/ui/text"
	"github.com/stiffis/sidraCLI/internal/ui/theme"
)

type State uint8

const (
	StateNoSong State = iota
	StateLoading
	StateNone
	StateOff
	StatePlain
	StateSynced
)

const intro = -1

type rowKey struct {
	env    uint64
	rev    uint64
	w      int
	active bool
}

type Model struct {
	rev                        uint64
	state                      State
	track                      music.ItemRef
	doc                        music.Lyrics
	docRev                     uint64
	tried                      []string
	asking                     string
	follow                     bool
	top                        int
	active                     int
	selected                   int
	status                     music.Status
	h, w                       int
	enabled                    bool
	wrap                       wrapCache
	rows                       []string
	act                        []string
	rowsKey                    rowKey
	header                     string
	headKey                    [4]uint64
	scrolled                   bool
	translation, pronunciation bool
	layerNotice                i18n.Key
	footer                     string
	footKey                    [3]uint64
}

func New(env *comp.Env) *Model {
	return &Model{rev: 1, follow: true, active: intro, enabled: true}
}

func (m *Model) Rev() uint64 { return m.rev }

func (m *Model) State() State { return m.state }

func (m *Model) Following() bool { return m.follow }

func (m *Model) Active() int { return m.active }

func (m *Model) Context() keymap.Context { return keymap.CtxLyrics }

func (m *Model) Kinds() []event.Kind {
	return []event.Kind{event.KindLyricsLoading, event.KindLyricsReady, event.KindPlaybackChanged, event.KindLyricsProvidersChanged}
}

func (m *Model) Wraps() (builds, cues int) { return m.wrap.builds, m.wrap.cues }

func wrapWidth(w int) int { return max(0, w-4) }

func (m *Model) Resize(env *comp.Env, box comp.Box) {
	if box.W == m.w && box.H == m.h {
		return
	}
	m.w, m.h = box.W, box.H
	m.rev++
}

func (m *Model) Handle(env *comp.Env, ev event.Event) comp.Effect {
	switch e := ev.(type) {
	case event.PlaybackChanged:
		m.onPlayback(env, e)
	case event.LyricsLoading:
		if e.Track != m.track && !m.track.IsZero() {
			return comp.Effect{}
		}
		if m.state != StateLoading || m.asking != e.Provider {
			m.track, m.asking = e.Track, e.Provider
			if m.enabled {
				m.state = StateLoading
			}
			m.rev++
		}
	case event.LyricsReady:
		if e.Track != m.track && !m.track.IsZero() {
			return comp.Effect{}
		}
		m.track = e.Track
		m.tried = append(m.tried[:0:0], e.Tried...)
		m.doc = e.Doc
		m.layerNotice = 0
		if m.translation && e.Doc.TranslationLanguage == "" {
			m.layerNotice = i18n.ContentLyricNoTranslation
		}
		m.docRev++
		m.top, m.follow, m.scrolled = 0, true, false
		switch {
		case !m.enabled:
			m.state = StateOff
		case e.Err == nil && len(e.Doc.Lines) > 0 && !e.Doc.Untimed:
			m.state = StateSynced
		case e.Err == nil && strings.TrimSpace(e.Doc.Text) != "":
			m.state = StatePlain
		default:
			m.state = StateNone
		}
		m.active = m.activeAt(env.Clock.Now())
		m.rev++
	case event.LyricsProvidersChanged:
		on := false
		for _, b := range e.Enabled {
			on = on || b
		}
		if on != m.enabled {
			m.enabled = on
			if !on {
				m.state = StateOff
			} else if m.state == StateOff {
				m.state = StateLoading
			}
			m.rev++
		}
	}
	return comp.Effect{}
}

func (m *Model) onPlayback(env *comp.Env, e event.PlaybackChanged) {
	if e.Changed&music.FieldTrack != 0 {
		ref := music.ItemRef{}
		if e.Status.HasTrack {
			ref = e.Status.Track.Ref
		}
		if ref != m.track {
			m.track = ref
			m.layerNotice = 0
			m.doc, m.tried, m.asking = music.Lyrics{}, nil, ""
			m.docRev++
			m.top, m.follow, m.scrolled = 0, true, false
			switch {
			case ref.IsZero():
				m.state = StateNoSong
			case !m.enabled:
				m.state = StateOff
			default:
				m.state = StateLoading
			}
			m.rev++
		}
	}
	// The snapshot includes the sampled playhead even when only the state changed.
	m.status = e.Status
	m.Tick(env, env.Clock.Now())
}

func (m *Model) activeAt(now time.Time) int {
	if m.state != StateSynced {
		return intro
	}
	return m.doc.ActiveLine(m.status.PositionAt(now).Milliseconds())
}

func (m *Model) Deadline() (time.Time, bool) {
	if m.state != StateSynced || !m.follow || m.status.State != music.StatePlaying || m.status.ObservedAt.IsZero() {
		return time.Time{}, false
	}
	if m.status.PlaybackRate() < 0 {
		if m.active < 0 {
			return time.Time{}, false
		}
		return m.status.TimeAtPosition(time.Duration(m.doc.Lines[m.active].StartMS)*time.Millisecond - time.Nanosecond)
	}
	if m.active+1 >= len(m.doc.Lines) {
		return time.Time{}, false
	}
	return m.status.TimeAtPosition(time.Duration(m.doc.Lines[m.active+1].StartMS) * time.Millisecond)
}

func (m *Model) Tick(env *comp.Env, now time.Time) {
	if a := m.activeAt(now); a != m.active {
		m.active = a
		m.rev++
	}
}

func (m *Model) Act(env *comp.Env, inv keymap.Invocation) comp.Outcome {
	switch inv.Action {
	case keymap.ActLyricTranslation, keymap.ActLyricPronunciation:
		if m.state != StateSynced && m.state != StatePlain {
			return comp.Outcome{Handled: true}
		}
		m.layerNotice = 0
		if inv.Action == keymap.ActLyricTranslation {
			if m.doc.TranslationLanguage != "" {
				m.translation = !m.translation
			} else {
				m.layerNotice = i18n.ContentLyricNoTranslation
			}
		} else {
			if m.doc.PronunciationLanguage != "" {
				m.pronunciation = !m.pronunciation
			} else {
				m.layerNotice = i18n.ContentLyricNoPronunciation
			}
		}
		m.docRev++
		m.rev++
		return comp.Outcome{Handled: true}
	case keymap.ActUp, keymap.ActDown:
		if m.state == StateSynced {
			if m.follow || !m.scrolled {
				m.selected = m.active
			}
			step := max(1, inv.Count)
			if inv.Action == keymap.ActUp {
				step = -step
			}
			m.selected = min(len(m.doc.Lines)-1, max(0, m.selected+step))
			m.ensure()
			m.wrap.ensureCue(&m.doc, m.selected)
			m.top = max(0, m.wrap.first[m.selected]-m.body()/3)
			m.follow, m.scrolled = false, true
			m.rev++
			return comp.Outcome{Handled: true}
		}
	case keymap.ActOpen:
		if m.state == StateSynced && !m.follow && m.scrolled && env.Caps.Has(caps.Seek) {
			pos := time.Duration(m.doc.Lines[m.selected].StartMS) * time.Millisecond
			m.follow, m.scrolled = true, false
			m.rev++
			return comp.Outcome{Handled: true, Effect: comp.Effect{Intent: intent.Transport{Op: intent.OpSeek, Pos: pos}}}
		}
	case keymap.ActRefresh:
		return comp.Outcome{Handled: true, Effect: comp.Effect{Intent: intent.RefreshLyrics{}}}
	case keymap.ActCurrent, keymap.ActFollowOn:
		if !m.follow {
			m.follow, m.scrolled = true, false
			m.active = m.activeAt(env.Clock.Now())
			m.rev++
		}
		return comp.Outcome{Handled: true}
	case keymap.ActFollowOff:
		m.ensure()
		if m.follow {
			m.top, m.follow = m.anchorTop(m.body()), false
			m.rev++
		}
		return comp.Outcome{Handled: true}
	case keymap.ActToggleFollow:
		m.ensure()
		if m.follow {
			m.top = m.anchorTop(m.body())
		} else {
			m.active = m.activeAt(env.Clock.Now())
		}
		m.follow = !m.follow
		m.rev++
		return comp.Outcome{Handled: true}
	}
	if m.state != StateSynced && m.state != StatePlain {
		return comp.Outcome{}
	}
	m.ensure()
	body := m.body()
	if m.follow {
		m.top = m.anchorTop(body)
	}
	total := m.totalLines()
	v := listview.View{Top: max(0, m.top), Cursor: max(0, m.top), Len: max(total, 1), Height: max(1, body)}
	switch inv.Action {
	case keymap.ActDown, keymap.ActScrollDown:
		v.ScrollDown(inv.Count)
	case keymap.ActUp, keymap.ActScrollUp:
		v.ScrollUp(inv.Count)
	case keymap.ActHalfDown:
		v.Top += v.Height / 2 * max(1, inv.Count)
	case keymap.ActHalfUp:
		v.Top -= v.Height / 2 * max(1, inv.Count)
	case keymap.ActPageDown:
		v.Top += max(1, v.Height-2) * max(1, inv.Count)
	case keymap.ActPageUp:
		v.Top -= max(1, v.Height-2) * max(1, inv.Count)
	case keymap.ActFirst:
		v.Top = 0
	case keymap.ActLast:
		v.Top = total
	default:
		return comp.Outcome{}
	}
	top := max(0, min(v.Top, total-body))
	if top != m.top || m.follow {
		m.top, m.follow, m.scrolled = top, false, true
		if m.state == StateSynced && total > 0 {
			i := min(total-1, top+body/3)
			for i+1 < total && m.wrap.lines[i].cue < 0 {
				i++
			}
			m.selected = max(0, m.wrap.lines[i].cue)
		}
		m.rev++
	}
	return comp.Outcome{Handled: true}
}

func (m *Model) body() int {
	if m.h >= 3 && (m.state == StateSynced || m.state == StatePlain) &&
		(m.layerNotice != 0 || m.doc.TranslationLanguage != "" || m.doc.PronunciationLanguage != "") {
		return m.h - 2
	}
	return max(0, m.h-1)
}

func (m *Model) layerFooter(env *comp.Env, width int) string {
	key := [3]uint64{env.Rev, m.docRev, uint64(width)}
	if key == m.footKey && m.footer != "" {
		return m.footer
	}
	m.footKey = key
	var label string
	role := theme.TextMuted
	if m.layerNotice != 0 {
		label = env.Text.T(m.layerNotice)
		if m.layerNotice == i18n.ContentLyricNoTranslation && m.doc.RequestedLanguage != "" {
			label += " · " + m.doc.RequestedLanguage
		}
	} else {
		role = theme.KeyHint
		var full, short []string
		add := func(action keymap.Action, name i18n.Key, lang string, on bool) {
			if lang == "" {
				return
			}
			mark := "○"
			if on {
				mark = "●"
			}
			long := pane.Hint(env, keymap.CtxLyrics, action, mark+" "+env.Text.T(name)+" "+lang)
			if long != "" {
				full = append(full, long)
				short = append(short, pane.Hint(env, keymap.CtxLyrics, action, mark+" "+lang))
			}
		}
		add(keymap.ActLyricTranslation, i18n.ContentLyricTranslation, m.doc.TranslationLanguage, m.translation)
		add(keymap.ActLyricPronunciation, i18n.ContentLyricPronunciation, m.doc.PronunciationLanguage, m.pronunciation)
		label = strings.Join(full, "  ")
		if text.Width(label) > width-2 {
			label = strings.Join(short, "  ")
		}
	}
	m.footer = pane.LeftRight(env, width, label, role, "", theme.TextMuted)
	return m.footer
}

func (m *Model) ensure() {
	if !m.wrap.valid(m.docRev, wrapWidth(m.w)) {
		m.wrap.reset(m.docRev, wrapWidth(m.w), &m.doc)
		m.wrap.translation, m.wrap.pronunciation = m.translation, m.pronunciation
	}
}

func (m *Model) totalLines() int {
	for m.wrap.wrapNext(&m.doc) {
	}
	return len(m.wrap.lines)
}

func (m *Model) anchorTop(body int) int {
	if m.state != StateSynced {
		return m.top
	}
	if m.active < 0 {
		return -body/3 - 1
	}
	m.wrap.ensureCue(&m.doc, m.active)
	if m.active >= len(m.wrap.first) {
		return 0
	}
	return m.wrap.first[m.active] - body/3
}

func (m *Model) View(env *comp.Env, box comp.Box) []string {
	if box.H <= 0 {
		return nil
	}
	if box.W != m.w || box.H != m.h {
		m.w, m.h = box.W, box.H
	}
	m.ensure()
	out := make([]string, box.H)
	out[0] = m.headerLine(env, box)
	body := m.body()
	if body < box.H-1 {
		out[box.H-1] = m.layerFooter(env, box.W)
	}
	if body <= 0 {
		return out
	}
	switch m.state {
	case StateSynced, StatePlain:
		m.lyricRows(env, box, out[1:body+1], body)
		return out
	}
	copy(out[1:], pane.Center(env, box.W, body, m.message(env)))
	return out
}

func (m *Model) message(env *comp.Env) []pane.Line {
	t := env.Text
	switch m.state {
	case StateNoSong:
		return []pane.Line{{Text: t.T(i18n.ContentLyricsNoSong), Role: theme.LyricEmpty}}
	case StateOff:
		return []pane.Line{{Text: pane.Join(t.T(i18n.ContentLyricsOff), pane.Hint(env, keymap.CtxLyrics, keymap.ActSettings, t.T(i18n.ContentHintSettings))), Role: theme.TextMuted}}
	case StateLoading:
		lines := []pane.Line{{Text: t.T(i18n.ContentLyricsLoading), Role: theme.TextMuted}}
		if m.asking != "" {
			lines = append(lines, pane.Line{Text: t.F(i18n.ContentLyricsAsking, m.asking), Role: theme.TextMuted})
		}
		return lines
	}
	lines := []pane.Line{{Text: t.T(i18n.ContentLyricsNone), Role: theme.LyricEmpty}}
	if len(m.tried) > 0 {
		lines = append(lines, pane.Line{}, pane.Line{Text: t.F(i18n.ContentLyricsTried, strings.Join(m.tried, ", ")), Role: theme.TextMuted})
	}
	if h := pane.Hint(env, keymap.CtxLyrics, keymap.ActRefresh, t.T(i18n.ContentHintRetry)); h != "" {
		lines = append(lines, pane.Line{Text: h, Role: theme.KeyHint})
	}
	return lines
}

func (m *Model) headerLine(env *comp.Env, box comp.Box) string {
	k := [4]uint64{env.Rev, m.docRev, uint64(box.W)<<8 | uint64(m.state), 0}
	if m.follow {
		k[3] = 1
	}
	if box.Focused {
		k[3] |= 2
	}
	if m.header != "" && k == m.headKey {
		return m.header
	}
	title := env.Text.T(i18n.ContentLyricsTitle)
	if m.doc.Source != "" && (m.state == StateSynced || m.state == StatePlain) {
		title += " · " + m.doc.Source
	}
	role := theme.TextStrong
	if box.Focused {
		role = theme.FocusMark
	}
	right, rrole := "", theme.TextMuted
	switch m.state {
	case StateSynced:
		right, rrole = env.Text.T(i18n.ContentLyricsSynced)+" ○", theme.TextMuted
		if m.follow {
			right, rrole = env.Text.T(i18n.ContentLyricsSynced)+" ●", theme.Accent
		}
	case StatePlain:
		right = env.Text.T(i18n.ContentLyricsPlain)
	}
	m.header, m.headKey = pane.LeftRight(env, box.W, title, role, right, rrole), k
	return m.header
}

func (m *Model) lyricRows(env *comp.Env, box comp.Box, out []string, body int) {
	top := m.top
	if m.follow && m.state == StateSynced {
		top = m.anchorTop(body)
	}
	k := rowKey{env: env.Rev, rev: m.docRev, w: box.W}
	if m.rowsKey != k {
		m.rows, m.act, m.rowsKey = m.rows[:0], m.act[:0], k
	}
	highlighted := m.active
	if !m.follow && m.scrolled {
		highlighted = m.selected
	}
	blank := pane.Blank(box.W)
	for r := 0; r < body; r++ {
		i := top + r
		switch {
		case i == -1 && m.state == StateSynced:
			out[r] = m.paint(env, box.W, m.active < 0, m.active < 0, pause)
			continue
		case i < 0:
			out[r] = blank
			continue
		}
		m.wrap.ensureLine(&m.doc, i)
		if i >= len(m.wrap.lines) {
			out[r] = blank
			continue
		}
		out[r] = m.cached(env, box.W, i, m.state == StateSynced && m.wrap.lines[i].cue == highlighted && highlighted >= 0)
	}
}

func (m *Model) cached(env *comp.Env, w, i int, active bool) string {
	for len(m.rows) <= i {
		m.rows = append(m.rows, "")
		m.act = append(m.act, "")
	}
	l := m.wrap.lines[i]
	if active {
		if m.act[i] == "" {
			m.act[i] = m.paint(env, w, true, m.wrap.first[l.cue] == i, l.text)
		}
		return m.act[i]
	}
	if m.rows[i] == "" {
		m.rows[i] = m.paint(env, w, false, false, l.text)
	}
	return m.rows[i]
}

func (m *Model) paint(env *comp.Env, w int, active, marker bool, s string) string {
	if w < 5 {
		return text.Pad(s, w)
	}
	role, mark := theme.LyricInactive, " "
	if m.state == StatePlain {
		role = theme.Text
	}
	var b []byte
	b = append(b, ' ')
	if active {
		role = theme.LyricActive
	}
	if marker {
		b = env.Theme.AppendPaint(b, theme.Accent, "›")
	} else {
		b = append(b, mark...)
	}
	b = append(b, ' ')
	b = env.Theme.AppendPaint(b, role, text.Pad(s, w-4))
	b = append(b, ' ')
	return string(b)
}

var _ comp.Subscriber = (*Model)(nil)
var _ comp.Actor = (*Model)(nil)
var _ comp.Ticker = (*Model)(nil)
var _ comp.Resizer = (*Model)(nil)
