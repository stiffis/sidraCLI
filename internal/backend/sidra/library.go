package sidra

import (
	"context"
	"regexp"
	"strconv"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/music"
	"github.com/stiffis/sidraCLI/internal/text"
)

var libraryPlaylistID = regexp.MustCompile(`^p\.[A-Za-z0-9-]{1,126}$`)
var librarySongID = regexp.MustCompile(`^i\.[A-Za-z0-9-]{1,126}$`)

func libraryPlaylist(ref music.ItemRef) bool {
	return ref.Kind == music.KindPlaylist && ref.Origin == music.OriginLibrary && libraryPlaylistID.MatchString(ref.ID)
}

func (p *player) Playlists(ctx context.Context) ([]music.Playlist, error) {
	var lists []music.Playlist
	seen := make(map[string]bool)
	for offset := 0; ; {
		var page struct {
			Items []struct{ ID, Name, Artwork string }
			Next  int
		}
		if err := p.bridge.call(ctx, "playlists", map[string]int{"offset": offset}, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			name := text.Clean(item.Name, text.MaxName)
			if seen[item.ID] || !libraryPlaylistID.MatchString(item.ID) || name == "" {
				continue
			}
			seen[item.ID] = true
			lists = append(lists, music.Playlist{
				Ref:  music.ItemRef{Kind: music.KindPlaylist, Origin: music.OriginLibrary, ID: item.ID},
				Name: name, Art: music.ArtworkRef{Backend: "sidra", Origin: music.ArtUntrusted, URL: text.Clean(item.Artwork, 2048)},
			})
		}
		if page.Next == 0 {
			return lists, nil
		}
		if page.Next <= offset || len(page.Items) == 0 {
			return nil, backend.NewError("playlists", backend.KindProtocol, 0, "invalid library page")
		}
		offset = page.Next
	}
}

func (p *player) Tracks(ctx context.Context, ref music.ItemRef, token music.PageToken) (music.TrackPage, error) {
	if !libraryPlaylist(ref) {
		return music.TrackPage{}, backend.ErrUnsupported
	}
	offset := 0
	if token != "" {
		n, err := strconv.Atoi(string(token))
		if err != nil || n <= 0 {
			return music.TrackPage{}, backend.NewError("tracks", backend.KindProtocol, 0, "invalid page token")
		}
		offset = n
	}
	var page struct {
		Items []struct {
			song
			Type     string
			Playable bool
		}
		Next, Total int
	}
	if err := p.bridge.call(ctx, "playlistTracks", map[string]any{"id": ref.ID, "offset": offset}, &page); err != nil {
		return music.TrackPage{}, err
	}
	out := music.TrackPage{Total: page.Total}
	for _, row := range page.Items {
		track := row.track(music.OriginLibrary)
		switch row.Type {
		case "songs", "music-videos":
			track.Ref.Origin = music.OriginCatalog
		}
		if row.Type == "music-videos" || row.Type == "library-music-videos" {
			track.Ref.Kind = music.KindVideo
		}
		track.Playable = row.Playable && track.Ref.ID != ""
		out.Tracks = append(out.Tracks, track)
	}
	if page.Next > offset {
		out.Next = music.PageToken(strconv.Itoa(page.Next))
	} else if page.Next != 0 {
		return music.TrackPage{}, backend.NewError("tracks", backend.KindProtocol, 0, "invalid library page")
	} else if out.Total == 0 {
		out.Total = offset + len(out.Tracks)
	}
	return out, nil
}
