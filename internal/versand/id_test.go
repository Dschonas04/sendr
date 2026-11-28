package versand

import "testing"

func TestNeueIdEindeutig(t *testing.T) {
	gesehen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		id := neueId()
		if len(id) != 16 {
			t.Fatalf("Kennung %q hat nicht 16 Zeichen", id)
		}
		if gesehen[id] {
			t.Fatalf("Kennung %q doppelt", id)
		}
		gesehen[id] = true
	}
}
