package all

import "testing"

func TestLookupListsAllBackends(t *testing.T) {
	for _, kind := range []string{"sidra", "cider", "mpd", "mpris"} {
		d, ok := Lookup(Backends(nil), kind)
		if !ok || d.Kind != kind || d.Open == nil {
			t.Fatalf("Lookup(%s) = %+v, %v", kind, d, ok)
		}
	}
	seen := map[string]bool{}
	for _, d := range Backends(nil) {
		if seen[d.Kind] {
			t.Errorf("kind %q is listed twice", d.Kind)
		}
		seen[d.Kind] = true
	}
}
