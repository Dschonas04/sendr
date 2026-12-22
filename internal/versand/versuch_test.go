package versand

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Dschonas04/sendr/internal/tagebuch"
)

// Nach einem Fehlversuch muss der Eintrag warten, statt beim nächsten Takt sofort wieder
// dran zu sein.
func TestWartezeitGreift(t *testing.T) {
	v, err := Neu(t.TempDir(), "ich", nil)
	if err != nil {
		t.Fatal(err)
	}
	e, err := v.Einreihen(Ziel{Adresse: "127.0.0.1:1"}, strings.NewReader("x"), "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.faellig()) != 1 {
		t.Fatal("neuer Eintrag ist nicht fällig")
	}
	v.versuchen(t.Context(), e.Id)
	if v.auftraege[e.Id].Versuche != 1 {
		t.Fatal("Fehlversuch nicht gezählt")
	}
	if len(v.faellig()) != 0 {
		t.Fatal("nach einem Fehlversuch sofort wieder fällig")
	}
}

func TestVersandKommtAn(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "0123456789abcdef", "versatz": 1, "zustand": tagebuch.Laeuft})
	}))
	defer s.Close()
	v, err := Neu(t.TempDir(), "ich", nil)
	if err != nil {
		t.Fatal(err)
	}
	e, err := v.Einreihen(Ziel{Adresse: s.Listener.Addr().String()}, strings.NewReader("x"), "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	v.versuchen(t.Context(), e.Id)
	if z := v.auftraege[e.Id]; z.Zustand != tagebuch.Fertig {
		t.Fatalf("Zustand %s: %s", z.Zustand, z.Meldung)
	}
}
