package sidra

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

// An expired search may return after the next one. Neither Go request may
// receive the other one's result, even if the JS event loop replies in reverse.
func TestCorrelatedRepliesAndCancellation(t *testing.T) {
	type request struct {
		ID uint64
		Op string
	}
	sent := make(chan request, 3)
	b := &Bridge{}
	b.Attach(func(data []byte) bool {
		var req request
		if err := json.Unmarshal(data, &req); err != nil {
			t.Error(err)
			return false
		}
		sent <- req
		return true
	})
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	old, cancel := context.WithCancel(ctx)
	first := make(chan error, 1)
	go func() { first <- b.call(old, "search", nil, nil) }()
	expired := <-sent
	cancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled search: %v", err)
	}

	type result struct {
		op    string
		value int
		err   error
	}
	results := make(chan result, 2)
	for _, op := range []string{"setVolume", "status"} {
		go func() { var value int; err := b.call(ctx, op, nil, &value); results <- result{op, value, err} }()
	}
	reply := func(id uint64, v int) {
		data, err := json.Marshal(map[string]any{"id": id, "value": v})
		if err != nil {
			t.Fatal(err)
		}
		b.Reply(data)
	}
	a, c := <-sent, <-sent
	reply(c.ID, 2)
	reply(expired.ID, 99)
	reply(a.ID, 1)
	want := map[string]int{a.Op: 1, c.Op: 2}
	for range 2 {
		got := <-results
		if got.err != nil || got.value != want[got.op] {
			t.Fatalf("unexpected result: %+v", got)
		}
	}
}
