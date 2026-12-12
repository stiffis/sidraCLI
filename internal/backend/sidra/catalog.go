package sidra

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/music"
	"github.com/stiffis/sidraCLI/internal/text"
)

type mediaType struct{ collection, descriptor, libraryPrefix string }

func media(kind music.Kind) mediaType {
	switch kind {
	case music.KindSong:
		return mediaType{"songs", "song", "i."}
	case music.KindAlbum:
		return mediaType{"albums", "album", "l."}
	case music.KindArtist:
		return mediaType{"artists", "artist", "r."}
	case music.KindPlaylist:
		return mediaType{"playlists", "playlist", "p."}
	case music.KindVideo:
		return mediaType{"music-videos", "musicVideo", "v."}
	default:
		return mediaType{}
	}
}

var resourceID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

type resource struct {
	song
	Type     string
	Playable bool
}

func (r resource) asTrack() music.Track {
	base := strings.TrimPrefix(r.Type, "library-")
	origin := music.OriginCatalog
	if base != r.Type {
		origin = music.OriginLibrary
	}
	t := r.track(origin)
	t.Ref.Kind = music.KindUnknown
	for _, kind := range []music.Kind{music.KindSong, music.KindAlbum, music.KindArtist, music.KindPlaylist, music.KindVideo} {
		if media(kind).collection == base {
			t.Ref.Kind = kind
			break
		}
	}
	t.Playable = r.Playable && resourceID.MatchString(t.Ref.ID)
	return t
}

func asItem(t music.Track) music.Item {
	return music.Item{Ref: t.Ref, Title: t.Title, Subtitle: t.Artist, Art: t.Art}
}

func (p *player) Search(ctx context.Context, q music.SearchQuery) (music.SearchResults, error) {
	var out music.SearchResults
	if q.Scope != music.OriginCatalog && q.Scope != music.OriginLibrary {
		return out, nil
	}
	var types []string
	for _, k := range []music.Kind{music.KindSong, music.KindArtist, music.KindAlbum, music.KindPlaylist} {
		if len(q.Kinds) == 0 || slices.Contains(q.Kinds, k) {
			types = append(types, media(k).collection)
		}
	}
	if len(types) == 0 {
		return out, nil
	}
	limit := q.Limit
	if limit < 1 {
		limit = 20
	}
	var rows []resource
	args := map[string]any{"term": text.Clean(q.Text, 256), "types": types, "library": q.Scope == music.OriginLibrary, "limit": min(limit, 25)}
	if err := p.bridge.call(ctx, "search", args, &rows); err != nil {
		return out, err
	}
	for _, row := range rows {
		t := row.asTrack()
		if !resourceID.MatchString(t.Ref.ID) {
			continue
		}
		switch t.Ref.Kind {
		case music.KindSong:
			out.Songs = append(out.Songs, t)
		case music.KindAlbum:
			out.Albums = append(out.Albums, asItem(t))
		case music.KindArtist:
			out.Artists = append(out.Artists, asItem(t))
		case music.KindPlaylist:
			out.Playlists = append(out.Playlists, asItem(t))
		}
	}
	return out, nil
}

type resourcePage struct {
	Info        resource
	Items       []resource
	Next, Total int
}

func (p *player) page(ctx context.Context, op string, args map[string]any, token music.PageToken) (resourcePage, music.PageToken, error) {
	var page resourcePage
	offset := 0
	if token != "" {
		n, err := strconv.Atoi(string(token))
		if err != nil || n < 1 {
			return page, "", backend.NewError(op, backend.KindProtocol, 0, "invalid page token")
		}
		offset = n
	}
	args["offset"] = offset
	if err := p.bridge.call(ctx, op, args, &page); err != nil {
		return page, "", err
	}
	if page.Next == 0 {
		return page, "", nil
	}
	if page.Next <= offset || len(page.Items) == 0 {
		return page, "", backend.NewError(op, backend.KindProtocol, 0, "invalid continuation")
	}
	return page, music.PageToken(strconv.Itoa(page.Next)), nil
}

func (p *player) Detail(ctx context.Context, ref music.ItemRef) (music.Detail, error) {
	return p.DetailPage(ctx, ref, "")
}

func (p *player) DetailPage(ctx context.Context, ref music.ItemRef, token music.PageToken) (music.Detail, error) {
	d := music.Detail{Ref: ref}
	if !resourceID.MatchString(ref.ID) || ref.Origin == music.OriginLocal || media(ref.Kind).collection == "" {
		return d, backend.ErrUnsupported
	}
	page, next, err := p.page(ctx, "detail", map[string]any{"type": media(ref.Kind).collection, "id": ref.ID, "library": ref.Origin == music.OriginLibrary}, token)
	if err != nil {
		return d, err
	}
	info := page.Info.asTrack()
	d.Title, d.Subtitle, d.Art, d.Next = info.Title, info.Artist, info.Art, next
	if ref.Kind == music.KindArtist {
		shelf := music.Shelf{ID: "albums", Title: "Albums"}
		for _, row := range page.Items {
			shelf.Items = append(shelf.Items, asItem(row.asTrack()))
		}
		if len(shelf.Items) > 0 {
			d.Shelves = []music.Shelf{shelf}
		}
	} else {
		for _, row := range page.Items {
			d.Tracks = append(d.Tracks, row.asTrack())
		}
	}
	return d, nil
}

func (p *player) Songs(ctx context.Context, token music.PageToken) (music.TrackPage, error) {
	return p.trackPage(ctx, "section", map[string]any{"section": "songs"}, token)
}

func (p *player) trackPage(ctx context.Context, op string, args map[string]any, token music.PageToken) (music.TrackPage, error) {
	page, next, err := p.page(ctx, op, args, token)
	out := music.TrackPage{Next: next, Total: page.Total}
	for _, row := range page.Items {
		out.Tracks = append(out.Tracks, row.asTrack())
	}
	if out.Total == 0 && next == "" {
		offset, _ := strconv.Atoi(string(token))
		out.Total = offset + len(out.Tracks)
	}
	return out, err
}

func (p *player) Section(ctx context.Context, section music.Section, token music.PageToken) (music.ItemPage, error) {
	names := map[music.Section]string{music.SectionAlbums: "albums", music.SectionArtists: "artists", music.SectionRecentlyAdded: "recently-added"}
	name, ok := names[section]
	if !ok {
		return music.ItemPage{}, backend.ErrUnsupported
	}
	page, next, err := p.page(ctx, "section", map[string]any{"section": name}, token)
	out := music.ItemPage{Next: next, Total: page.Total}
	for _, row := range page.Items {
		t := row.asTrack()
		if t.Ref.Kind != music.KindUnknown {
			out.Items = append(out.Items, asItem(t))
		}
	}
	return out, err
}

func (p *player) Pages() []music.BrowsePage { return []music.BrowsePage{music.BrowseHome} }

func (p *player) Browse(ctx context.Context, page music.BrowsePage) (music.Page, error) {
	out := music.Page{Kind: page}
	if page != music.BrowseHome {
		return out, backend.ErrUnsupported
	}
	var shelves []struct {
		Title, Kind string
		Items       []resource
	}
	if err := p.bridge.call(ctx, "discover", nil, &shelves); err != nil {
		return out, err
	}
	for _, row := range shelves {
		sh := music.Shelf{ID: row.Kind, Title: text.Clean(row.Title, text.MaxName)}
		for _, item := range row.Items {
			track := item.asTrack()
			if track.Ref.Kind != music.KindUnknown {
				sh.Items = append(sh.Items, asItem(track))
			}
		}
		if len(sh.Items) > 0 {
			out.Shelves = append(out.Shelves, sh)
		}
	}
	return out, nil
}

func (p *player) Suggest(ctx context.Context, term string) ([]string, error) {
	var items []string
	err := p.bridge.call(ctx, "suggest", map[string]string{"term": text.Clean(term, 256)}, &items)
	for i, item := range items {
		items[i] = text.Clean(item, 128)
	}
	return items, err
}
