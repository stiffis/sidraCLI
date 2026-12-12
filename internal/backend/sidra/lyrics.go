package sidra

import (
	"context"
	"errors"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/music"
)

func (p *player) Lyrics(ctx context.Context, track music.Track) (music.Lyrics, error) {
	return p.LyricsIn(ctx, track, "es")
}

func (p *player) LyricsIn(ctx context.Context, track music.Track, language string) (music.Lyrics, error) {
	id := track.CatalogID
	if id == "" {
		id = track.Ref.ID
	}
	if id == "" {
		return music.Lyrics{}, music.ErrNoLyrics
	}
	var reply struct{ Language, TTML string }
	if err := p.bridge.call(ctx, "lyrics", map[string]string{"id": id, "language": language}, &reply); err != nil {
		var be *backend.Error
		if errors.As(err, &be) && be.Kind == backend.KindNotFound {
			return music.Lyrics{}, music.ErrNoLyrics
		}
		return music.Lyrics{}, err
	}
	return music.ParseAppleLyrics(reply.TTML, reply.Language)
}
