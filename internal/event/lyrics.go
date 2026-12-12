package event

import "github.com/stiffis/sidraCLI/internal/music"

const (
	KindLyricsLoading Kind = baseLyrics + iota
	KindLyricsReady
)

type LyricsLoading struct {
	Track    music.ItemRef
	Provider string
}

type LyricsReady struct {
	Track music.ItemRef
	Doc   music.Lyrics
	Tried []string
	Err   error
}

func (LyricsLoading) Kind() Kind { return KindLyricsLoading }
func (LyricsReady) Kind() Kind   { return KindLyricsReady }
