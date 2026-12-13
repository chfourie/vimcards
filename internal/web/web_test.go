package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/settings"
)

// post sends body to path of the browser frontend serving configDir and
// returns the drill state it answers with.
func post(t *testing.T, s *server, path, body string) stateJSON {
	t.Helper()
	response := httptest.NewRecorder()
	s.handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	if response.Code != http.StatusOK {
		t.Fatalf("POST %s %s answered %d: %s", path, body, response.Code, response.Body)
	}
	var state stateJSON
	if err := json.Unmarshal(response.Body.Bytes(), &state); err != nil {
		t.Fatalf("POST %s answered %q, which is no drill state: %v", path, response.Body, err)
	}
	return state
}

func TestStartingADrillInTheBrowserKeepsTheRememberedAnswer(t *testing.T) {
	for _, answer := range []core.Answer{core.AnswerFlip, core.AnswerType} {
		configDir := t.TempDir()
		remembered := settings.Default()
		remembered.Answer = answer
		remembered.Ration = 30
		if err := settings.Save(configDir, remembered); err != nil {
			t.Fatal(err)
		}

		post(t, &server{configDir: configDir}, "/api/session", `{"activity":"endless","firstSide":"keys","categories":[]}`)

		want := remembered
		want.Activity, want.FirstSide = core.ActivityEndless, core.FirstSideKeys
		if got := settings.Load(configDir); !reflect.DeepEqual(got, want) {
			t.Errorf("starting a drill in the browser saved %+v, want %+v", got, want)
		}
	}
}

func TestTheBrowserFlipsEveryCardWhateverTheAnswerSetting(t *testing.T) {
	for _, answer := range []core.Answer{core.AnswerType, core.AnswerFlip} {
		for _, activity := range []core.Activity{core.ActivityDeckRun, core.ActivityEndless} {
			configDir := t.TempDir()
			remembered := settings.Default()
			remembered.Answer = answer
			if err := settings.Save(configDir, remembered); err != nil {
				t.Fatal(err)
			}
			s := &server{configDir: configDir}

			dealt := post(t, s, "/api/session", `{"activity":"`+string(activity)+`","firstSide":"description","categories":[]}`)
			if dealt.Flipped || dealt.VisibleSide != core.SideDescription {
				t.Fatalf("Answer %s, %s: the first card should show its description side, got %+v", answer, activity, dealt)
			}

			flipped := post(t, s, "/api/session/flip", "")
			if !flipped.Flipped || flipped.VisibleSide != core.SideKeys || flipped.Face.Keys == "" {
				t.Errorf("Answer %s, %s: flipping should show the card's keys side, got %+v", answer, activity, flipped)
			}
		}
	}
}
