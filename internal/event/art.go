package event

import (
	"github.com/stiffis/sidraCLI/internal/artwork"
	"github.com/stiffis/sidraCLI/internal/music"
)

const KindArtReady Kind = baseArt + iota

type ArtReady struct {
	Token uint16
	Ref   music.ArtworkRef
	Img   *artwork.Image
	Err   error
}

func (ArtReady) Kind() Kind { return KindArtReady }
