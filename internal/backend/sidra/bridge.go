// Package sidra drives the MusicKit instance owned by this application.
package sidra

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/music"
)

type response struct {
	ID    uint64
	Value json.RawMessage
	Error string
}

// Bridge correlates calls from concurrent TUI services with replies on the JS event loop.
type Bridge struct {
	// Publish connects the embedded player to desktop media controls when available.
	Publish func(func(context.Context, string, any, any) error, music.Status) (func(music.Status), func())
	mu      sync.Mutex
	next    uint64
	send    func([]byte) bool
	pending map[uint64]chan response
}

func (b *Bridge) Attach(send func([]byte) bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.send = send
	b.pending = make(map[uint64]chan response)
}

func (b *Bridge) Reply(data []byte) {
	var r response
	if json.Unmarshal(data, &r) != nil {
		return
	}
	b.mu.Lock()
	ch := b.pending[r.ID]
	delete(b.pending, r.ID)
	b.mu.Unlock()
	if ch != nil {
		ch <- r
	}
}

func (b *Bridge) call(ctx context.Context, op string, args, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	send := b.send
	if send == nil {
		b.mu.Unlock()
		return backend.NewError(op, backend.KindUnreachable, 0, "start the bundled sidraCLI launcher")
	}
	b.next++
	id := b.next
	ch := make(chan response, 1)
	b.pending[id] = ch
	b.mu.Unlock()
	defer func() { b.mu.Lock(); delete(b.pending, id); b.mu.Unlock() }()
	msg, err := json.Marshal(struct {
		ID   uint64 `json:"id"`
		Op   string `json:"op"`
		Args any    `json:"args"`
	}{id, op, args})
	if err != nil {
		return err
	}
	if !send(msg) {
		return backend.ErrBusy
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case r := <-ch:
		switch r.Error {
		case "":
		case "loading":
			return backend.NewError(op, backend.KindUnreachable, 0, "waiting for Apple Music")
		case "auth":
			return backend.NewError(op, backend.KindAuth, 0, "open sidraCLI --login")
		case "busy":
			return backend.ErrBusy
		case "timeout":
			return backend.NewError(op, backend.KindTimeout, 0, "MusicKit timed out")
		case "unsupported":
			return backend.ErrUnsupported
		case "limited":
			return backend.NewError(op, backend.KindRateLimited, 429, "try again later")
		case "missing":
			return backend.NewError(op, backend.KindNotFound, 0, "item is no longer available")
		default:
			return backend.NewError(op, backend.KindProtocol, 0, "Apple Music could not complete this operation")
		}
		if out == nil {
			return nil
		}
		return json.Unmarshal(r.Value, out)
	}
}
