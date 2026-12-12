package sidra

import (
	"context"
	"strings"

	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/music"
)

type descriptor struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

func descriptorFor(ref music.ItemRef) (descriptor, bool) {
	if !resourceID.MatchString(ref.ID) {
		return descriptor{}, false
	}
	t := media(ref.Kind)
	if t.descriptor == "" {
		return descriptor{}, false
	}
	var ok bool
	switch ref.Origin {
	case music.OriginCatalog:
		if ref.Kind == music.KindPlaylist {
			ok = strings.HasPrefix(ref.ID, "pl.")
		} else {
			ok = catalogID.MatchString(ref.ID)
		}
	case music.OriginLibrary:
		ok = strings.HasPrefix(ref.ID, t.libraryPrefix) && len(ref.ID) > 2
	default:
		ok = false
	}
	return descriptor{Kind: t.descriptor, ID: ref.ID}, ok
}

func (p *player) PlayNext(ctx context.Context, refs []music.ItemRef) error {
	return p.enqueue(ctx, refs, true)
}

func (p *player) PlayLater(ctx context.Context, refs []music.ItemRef) error {
	return p.enqueue(ctx, refs, false)
}

func (p *player) enqueue(ctx context.Context, refs []music.ItemRef, next bool) error {
	if len(refs) == 0 {
		p.lastEdit.Store("")
		return nil
	}
	items := make([]descriptor, 0, len(refs))
	for _, r := range refs {
		if r.Origin == music.OriginLocal && p.CanPlay(r) {
			items = append(items, descriptor{Kind: "occurrence", ID: r.ID})
			continue
		}
		d, ok := descriptorFor(r)
		if !ok {
			return backend.ErrUnsupported
		}
		items = append(items, d)
	}
	return p.applyEdit(ctx, "enqueue", map[string]any{"next": next, "items": items})
}

func (p *player) Clear(ctx context.Context) error {
	return p.applyEdit(ctx, "editQueue", map[string]string{"action": "clear"})
}

func (p *player) RemoveItems(ctx context.Context, refs []music.ItemRef) error {
	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		if ref.Origin != music.OriginLocal || !occurrenceID.MatchString(ref.ID) {
			return backend.ErrUnsupported
		}
		ids = append(ids, ref.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	return p.applyEdit(ctx, "editQueue", map[string]any{"action": "remove", "ids": ids})
}

func (p *player) MoveItem(ctx context.Context, ref, dest music.ItemRef) error {
	if ref.Origin != music.OriginLocal || dest.Origin != music.OriginLocal || !occurrenceID.MatchString(ref.ID) || !occurrenceID.MatchString(dest.ID) {
		return backend.ErrUnsupported
	}
	return p.applyEdit(ctx, "editQueue", map[string]any{"action": "move", "ids": []string{ref.ID}, "destination": dest.ID})
}

func (p *player) Remove(ctx context.Context, index int) error {
	q, err := p.Queue(ctx)
	if err != nil {
		return err
	}
	if index <= q.Current || index >= len(q.Items) {
		return backend.ErrUnsupported
	}
	return p.RemoveItems(ctx, []music.ItemRef{q.Items[index].Ref})
}

func (p *player) Move(ctx context.Context, from, to int) error {
	q, err := p.Queue(ctx)
	if err != nil {
		return err
	}
	if from <= q.Current || to <= q.Current || from >= len(q.Items) || to >= len(q.Items) {
		return backend.ErrUnsupported
	}
	return p.MoveItem(ctx, q.Items[from].Ref, q.Items[to].Ref)
}

// LastEdit identifies the exact successful mutation, even if it expanded an album.
func (p *player) LastEdit() string {
	token, _ := p.lastEdit.Load().(string)
	return token
}

func (p *player) applyEdit(ctx context.Context, op string, args any) error {
	var token string
	err := p.bridge.call(ctx, op, args, &token)
	p.lastEdit.Store(token)
	return err
}

func (p *player) ReplayEdit(ctx context.Context, token string, redo bool) error {
	return p.bridge.call(ctx, "replayEdit", map[string]any{"token": token, "redo": redo}, nil)
}
