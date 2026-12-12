package all

import (
	"context"
	"strings"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/caps"
	"github.com/stiffis/sidraCLI/internal/lyrics"
	"github.com/stiffis/sidraCLI/internal/music"
	"github.com/stiffis/sidraCLI/internal/text"
)

const BackendID = "backend"

func Backend() lyrics.Descriptor {
	return lyrics.Descriptor{
		ID:     BackendID,
		Synced: true,
		Needs:  caps.Lyrics,
		New:    func(env lyrics.Env) lyrics.Provider { return backendProvider{src: env.Backend} },
	}
}

type backendProvider struct{ src backend.LyricsSource }

func (p backendProvider) ID() string { return BackendID }

func (p backendProvider) Synced() bool { return true }

func (p backendProvider) Applicable(q lyrics.Query) bool {
	return p.src != nil && strings.TrimSpace(q.Track.Ref.ID) != ""
}

func (p backendProvider) Lyrics(ctx context.Context, q lyrics.Query) (music.Lyrics, error) {
	var doc music.Lyrics
	var err error
	if src, ok := p.src.(backend.LocalizedLyricsSource); ok {
		doc, err = src.LyricsIn(ctx, q.Track, q.Language)
	} else {
		doc, err = p.src.Lyrics(ctx, q.Track)
	}
	if err != nil {
		return music.Lyrics{}, err
	}
	doc.Text = lyrics.CleanText(doc.Text)
	doc.Source = text.Clean(doc.Source, text.MaxLabel)
	doc.TranslationLanguage = text.Clean(doc.TranslationLanguage, 35)
	doc.PronunciationLanguage = text.Clean(doc.PronunciationLanguage, 35)
	if len(doc.Lines) > 0 {
		lines := make([]music.LyricLine, len(doc.Lines))
		for i, l := range doc.Lines {
			l.Text = lyrics.CleanText(l.Text)
			l.Translation = lyrics.CleanText(l.Translation)
			l.Pronunciation = lyrics.CleanText(l.Pronunciation)
			lines[i] = l
		}
		doc.Lines = lines
	}
	return doc, nil
}
