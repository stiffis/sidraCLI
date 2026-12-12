package all

import (
	"github.com/stiffis/sidraCLI/internal/backend"
	"github.com/stiffis/sidraCLI/internal/backend/cider"
	"github.com/stiffis/sidraCLI/internal/backend/mpd"
	"github.com/stiffis/sidraCLI/internal/backend/mpris"
	"github.com/stiffis/sidraCLI/internal/backend/sidra"
)

func Backends(bridge *sidra.Bridge) []backend.Descriptor {
	return []backend.Descriptor{sidra.Descriptor(bridge), cider.Descriptor(), mpd.Descriptor(), mpris.Descriptor()}
}

func Lookup(descriptors []backend.Descriptor, kind string) (backend.Descriptor, bool) {
	for _, d := range descriptors {
		if d.Kind == kind {
			return d, true
		}
	}
	return backend.Descriptor{}, false
}
