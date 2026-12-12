package sidra

import (
	"context"
	"regexp"
	"sync"
	"sync/atomic"
	"time"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/caps"
	"github.com/stiffis/sidraCLI/internal/clock"
	"github.com/stiffis/sidraCLI/internal/music"
	"github.com/stiffis/sidraCLI/internal/text"
)

type player struct {
	desktopMu     sync.Mutex
	updateDesktop func(music.Status)
	closeDesktop  func()
	retryDesktop  time.Time
	closed        bool
	lastEdit      atomic.Value // MusicKit edit token, set by the serialized playback lane
	bridge        *Bridge
	clock         clock.Clock
}

func Descriptor(bridge *Bridge) backend.Descriptor {
	return backend.Descriptor{
		Kind: "sidra", Name: "Sidra", Static: (&player{}).Caps(),
		Open: func(_ context.Context, _ map[string]string, env backend.Env) (backend.Backend, error) {
			if bridge == nil {
				return nil, backend.NewError("open", backend.KindRejectedConfig, 0, "start the bundled ./sidraCLI launcher")
			}
			if env.Clock == nil {
				env.Clock = clock.Real{}
			}
			return &player{bridge: bridge, clock: env.Clock}, nil
		},
	}
}

func (p *player) Info() backend.Info {
	return backend.Info{Kind: "sidra", Name: "Sidra", Endpoint: "Apple Music"}
}
func (p *player) Close() error {
	p.desktopMu.Lock()
	defer p.desktopMu.Unlock()
	p.closed = true
	if p.closeDesktop != nil {
		p.closeDesktop()
	}
	return nil
}
func (p *player) publish(s music.Status) {
	if p.bridge.Publish == nil {
		return
	}
	p.desktopMu.Lock()
	defer p.desktopMu.Unlock()
	if p.closed {
		return
	}
	if p.updateDesktop != nil {
		p.updateDesktop(s)
		return
	}
	if !s.ObservedAt.Before(p.retryDesktop) {
		p.updateDesktop, p.closeDesktop = p.bridge.Publish(p.bridge.call, s)
		p.retryDesktop = s.ObservedAt.Add(10 * time.Second)
	}
}
func (p *player) Facets() backend.Facets {
	return backend.Facets{Player: p, Volume: p, Seeker: p, Modes: p, Starter: p, Queue: p, Catalog: p, History: p, Library: p, Sections: p, Enqueuer: p, QueueEd: p, Lyrics: p, Browse: p, SongLibrary: p}
}
func (p *player) Caps() caps.Set {
	return p.Facets().Caps() &^ (caps.Quality | caps.EditorialPlaylists | caps.Browse)
}

type song struct {
	ID, CatalogID, Title, Artist, Album, Artwork string
	DurationMS                                   int64
}

func (s song) track(origin music.Origin) music.Track {
	return music.Track{
		CatalogID: text.Clean(s.CatalogID, 24),
		Ref:       music.ItemRef{Kind: music.KindSong, Origin: origin, ID: text.Clean(s.ID, 128)},
		Title:     text.Clean(s.Title, text.MaxName), Artist: text.Clean(s.Artist, text.MaxName),
		Album: text.Clean(s.Album, text.MaxName), Duration: milliseconds(s.DurationMS),
		Art:      music.ArtworkRef{URL: text.Clean(s.Artwork, 2048), Backend: "sidra", Origin: music.ArtUntrusted},
		Playable: true,
	}
}

func milliseconds(ms int64) time.Duration {
	return time.Duration(max(0, min(ms, 86400000))) * time.Millisecond
}

func (p *player) Status(ctx context.Context, r backend.StatusRequest) (music.Status, error) {
	var s struct {
		Track            *song
		Stopped, Playing bool
		Rate             float64
		PositionMS       int64
		Volume           int
		Shuffle          bool
		Repeat           music.RepeatMode
	}
	if err := p.bridge.call(ctx, "status", nil, &s); err != nil {
		return music.Status{}, err
	}
	const fields = music.FieldTrack | music.FieldPosition | music.FieldState | music.FieldVolume | music.FieldShuffle | music.FieldRepeat
	out := music.Status{
		ObservedAt: p.clock.Now(), Position: milliseconds(s.PositionMS), Rate: s.Rate,
		Volume: s.Volume, Shuffle: s.Shuffle, Repeat: s.Repeat, Known: fields,
	}
	if s.Track != nil {
		out.HasTrack = true
		out.Track = s.Track.track(music.OriginLocal)
		out.Duration = out.Track.Duration
		out.State = music.StatePaused
	}
	if s.Playing {
		out.State = music.StatePlaying
	}
	if s.Stopped {
		out.State = music.StateStopped
	}
	p.publish(out)
	out.Known = r.Want & fields
	return out, nil
}

func (p *player) PlayPause(ctx context.Context) error {
	return p.bridge.call(ctx, "playPause", nil, nil)
}
func (p *player) Next(ctx context.Context) error     { return p.bridge.call(ctx, "next", nil, nil) }
func (p *player) Previous(ctx context.Context) error { return p.bridge.call(ctx, "previous", nil, nil) }
func (p *player) Seek(ctx context.Context, pos time.Duration) error {
	return p.bridge.call(ctx, "seek", max(0, pos.Seconds()), nil)
}
func (p *player) ToggleShuffle(ctx context.Context) error {
	return p.bridge.call(ctx, "shuffle", nil, nil)
}
func (p *player) CycleRepeat(ctx context.Context) error {
	return p.bridge.call(ctx, "repeat", nil, nil)
}
func (p *player) volume(ctx context.Context, op string, v int) (int, error) {
	var volume int
	err := p.bridge.call(ctx, op, v, &volume)
	return volume, err
}
func (p *player) AdjustVolume(ctx context.Context, delta int) (int, error) {
	return p.volume(ctx, "adjustVolume", delta)
}
func (p *player) SetVolume(ctx context.Context, percent int) (int, error) {
	return p.volume(ctx, "setVolume", percent)
}

func (p *player) Queue(ctx context.Context) (music.Queue, error) {
	var q music.Queue
	q.Current = -1
	var token string
	for offset := 0; ; {
		var page struct {
			Items          []song
			Current, Token string
			Next           int
		}
		if err := p.bridge.call(ctx, "queuePage", map[string]any{"offset": offset, "token": token}, &page); err != nil {
			return music.Queue{}, err
		}
		for _, item := range page.Items {
			q.Items = append(q.Items, item.track(music.OriginLocal))
		}
		if page.Next == 0 {
			return q.ResolveCurrent(page.Current), nil
		}
		if page.Next != offset+len(page.Items) || page.Next <= offset || page.Token == "" {
			return music.Queue{}, backend.ErrBusy
		}
		offset, token = page.Next, page.Token
	}
}

var catalogID = regexp.MustCompile(`^[0-9]{1,24}$`)
var occurrenceID = regexp.MustCompile(`^d[0-9]+_i[0-9]+_o[0-9]+$`)

func (p *player) CanPlay(r music.ItemRef) bool {
	if r.Origin == music.OriginLocal {
		return r.Kind == music.KindSong && occurrenceID.MatchString(r.ID)
	}
	_, ok := descriptorFor(r)
	return ok
}

func (p *player) Play(ctx context.Context, r music.PlayRequest) error {
	ref, index := r.Item, 0
	if r.Container.Kind == music.KindPlaylist || r.Container.Kind == music.KindAlbum || (ref.IsZero() && r.Container.Kind == music.KindArtist) {
		ref, index = r.Container, max(0, r.Index)
	}
	if ref.Origin == music.OriginLocal && p.CanPlay(ref) {
		return p.bridge.call(ctx, "goTo", ref.ID, nil)
	}
	d, ok := descriptorFor(ref)
	if !ok {
		return backend.ErrUnsupported
	}
	return p.bridge.call(ctx, "start", map[string]any{"kind": d.Kind, "id": d.ID, "index": index}, nil)
}

func (p *player) RecentlyPlayed(ctx context.Context, limit int) ([]music.Item, error) {
	var songs []song
	if err := p.bridge.call(ctx, "recent", max(1, min(limit, 30)), &songs); err != nil {
		return nil, err
	}
	items := make([]music.Item, 0, len(songs))
	for _, s := range songs {
		t := s.track(music.OriginCatalog)
		if p.CanPlay(t.Ref) {
			items = append(items, music.Item{Ref: t.Ref, Title: t.Title, Subtitle: t.Artist, Art: t.Art})
		}
	}
	return items, nil
}
