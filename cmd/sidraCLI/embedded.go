//go:build embedded

package main

/*
#include <stddef.h>
#include <stdint.h>
extern int sidra_dispatch(const void *data, size_t size);
*/
import "C"

import (
	"os"
	"runtime/cgo"
	"sync"
	"unsafe"

	"github.com/stiffis/sidraCLI/internal/backend/mpris"
	"github.com/stiffis/sidraCLI/internal/backend/sidra"
)

//export SidraNew
func SidraNew() C.uintptr_t { return C.uintptr_t(cgo.NewHandle(&sidra.Bridge{})) }

//export SidraFree
func SidraFree(id C.uintptr_t) { cgo.Handle(id).Delete() }

//export SidraRun
func SidraRun(id C.uintptr_t) C.int {
	bridge := cgo.Handle(id).Value().(*sidra.Bridge)
	var lifecycle sync.RWMutex
	active := true
	defer func() { lifecycle.Lock(); active = false; lifecycle.Unlock() }()
	bridge.Attach(func(data []byte) bool {
		lifecycle.RLock()
		defer lifecycle.RUnlock()
		if !active {
			return false
		}
		// The addon copies the buffer before returning to Go.
		return C.sidra_dispatch(unsafe.Pointer(&data[0]), C.size_t(len(data))) != 0
	})
	if os.Getenv("SIDRACLI_ENGINE_CHECK") == "1" {
		return C.int(checkPlayer(bridge))
	}
	bridge.Publish = mpris.Publish
	return C.int(run(bridge))
}

//export SidraReply
func SidraReply(id C.uintptr_t, data unsafe.Pointer, size C.int) {
	if size > 0 && size <= 1<<20 {
		cgo.Handle(id).Value().(*sidra.Bridge).Reply(C.GoBytes(data, size))
	}
}
