package sidra

import (
	"context"
	"regexp"
	"slices"
	"time"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/caps"
	"github.com/stiffis/sidraCLI/internal/clock"
	"github.com/stiffis/sidraCLI/internal/music"
	"github.com/stiffis/sidraCLI/internal/text"
)

type player struct {
	bridge *Bridge
	clock  clock.Clock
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
func (p *player) Close() error { return nil }
func (p *player) Facets() backend.Facets {
	return backend.Facets{Player: p, Volume: p, Seeker: p, Modes: p, Starter: p, Queue: p, Catalog: p, History: p, Library: p}
}
func (p *player) Caps() caps.Set {
	return p.Facets().Caps() &^ (caps.Quality | caps.EditorialPlaylists)
}

type song struct {
	ID, Title, Artist, Album, Artwork string
	DurationMS                        int64
}

func (s song) track(origin music.Origin) music.Track {
	return music.Track{
		Ref:   music.ItemRef{Kind: music.KindSong, Origin: origin, ID: text.Clean(s.ID, 128)},
		Title: text.Clean(s.Title, text.MaxName), Artist: text.Clean(s.Artist, text.MaxName),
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
		Track      *song
		Playing    bool
		PositionMS int64
		Volume     int
		Shuffle    bool
		Repeat     music.RepeatMode
	}
	if err := p.bridge.call(ctx, "status", nil, &s); err != nil {
		return music.Status{}, err
	}
	const fields = music.FieldTrack | music.FieldPosition | music.FieldState | music.FieldVolume | music.FieldShuffle | music.FieldRepeat
	out := music.Status{
		ObservedAt: p.clock.Now(), Position: milliseconds(s.PositionMS),
		Volume: s.Volume, Shuffle: s.Shuffle, Repeat: s.Repeat, Known: r.Want & fields,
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
	var s struct {
		Items   []song
		Current string
	}
	if err := p.bridge.call(ctx, "queue", nil, &s); err != nil {
		return music.Queue{}, err
	}
	q := music.Queue{Current: -1}
	for _, s := range s.Items {
		q.Items = append(q.Items, s.track(music.OriginLocal))
	}
	return q.ResolveCurrent(s.Current), nil
}

var catalogID = regexp.MustCompile(`^[0-9]{1,24}$`)
var occurrenceID = regexp.MustCompile(`^d[0-9]+_i[0-9]+_o[0-9]+$`)

func (p *player) CanPlay(r music.ItemRef) bool {
	if r.Origin == music.OriginLibrary {
		return libraryPlaylist(r) || r.Kind == music.KindSong && librarySongID.MatchString(r.ID)
	}
	return r.Kind == music.KindSong && (r.Origin == music.OriginCatalog && catalogID.MatchString(r.ID) || r.Origin == music.OriginLocal && occurrenceID.MatchString(r.ID))
}
func (p *player) Play(ctx context.Context, r music.PlayRequest) error {
	if libraryPlaylist(r.Container) {
		return p.bridge.call(ctx, "playPlaylist", map[string]any{"id": r.Container.ID, "index": max(0, r.Index)}, nil)
	}
	if libraryPlaylist(r.Item) {
		return p.bridge.call(ctx, "playPlaylist", map[string]any{"id": r.Item.ID, "index": 0}, nil)
	}
	if !p.CanPlay(r.Item) {
		return backend.ErrUnsupported
	}
	if r.Item.Origin == music.OriginLocal {
		return p.bridge.call(ctx, "goTo", r.Item.ID, nil)
	}
	return p.bridge.call(ctx, "play", r.Item.ID, nil)
}
func (p *player) Search(ctx context.Context, q music.SearchQuery) (music.SearchResults, error) {
	var out music.SearchResults
	if q.Scope != music.OriginCatalog || len(q.Kinds) > 0 && !slices.Contains(q.Kinds, music.KindSong) {
		return out, nil
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	var songs []song
	err := p.bridge.call(ctx, "search", map[string]any{"term": text.Clean(q.Text, 256), "limit": min(limit, 25)}, &songs)
	for _, s := range songs {
		if catalogID.MatchString(s.ID) {
			out.Songs = append(out.Songs, s.track(music.OriginCatalog))
		}
	}
	return out, err
}
func (p *player) Detail(context.Context, music.ItemRef) (music.Detail, error) {
	return music.Detail{}, backend.ErrUnsupported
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
