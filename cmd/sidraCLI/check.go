package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/backend/sidra"
	"github.com/stiffis/sidraCLI/internal/music"
)

// checkPlayer follows the same native path used by the TUI without playing audio.
func checkPlayer(bridge *sidra.Bridge) int {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b, err := sidra.Descriptor(bridge).Open(ctx, nil, backend.Env{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer b.Close()
	f := b.Facets()
	for {
		_, err = f.Player.Status(ctx, backend.StatusRequest{Want: music.FieldsAll})
		if err == nil {
			break
		}
		if !errors.Is(err, backend.ErrDisconnected) || ctx.Err() != nil {
			fmt.Fprintln(os.Stderr, "sidraCLI: MusicKit:", err)
			return 1
		}
		select {
		case <-ctx.Done():
			fmt.Fprintln(os.Stderr, "sidraCLI: timed out waiting for Apple Music")
			return 1
		case <-time.After(500 * time.Millisecond):
		}
	}
	result, err := f.Catalog.Search(ctx, music.SearchQuery{Text: "Bach", Limit: 1})
	if err != nil || len(result.Songs) == 0 {
		fmt.Fprintln(os.Stderr, "sidraCLI: catalog search did not return a song", err)
		return 1
	}
	fmt.Printf("Sidra / MusicKit OK · %s — %s\n", result.Songs[0].Title, result.Songs[0].Artist)
	return 0
}
