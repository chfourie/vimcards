// Package web is the browser frontend for vimcards: `vimcards web` serves a
// single embedded page on localhost and opens the browser. Per ADR-0001 the
// page is a thin view — every drill action, including flipping a card,
// round-trips through this package's small JSON API, which drives the same
// core drill sessions the TUI uses. The Deck is re-assembled from the shared
// Pack files at every setup fetch and session start, so Pack edits are picked
// up with the same loading and validation as the TUI.
package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/deck"
	"github.com/chfourie/vimcards/internal/settings"
)

//go:embed page.html
var pageHTML []byte

// Run loads the Deck, seeding the vim Pack if needed (failing fast on a
// malformed Pack, like the TUI), then serves the web frontend on localhost
// and opens the browser. port 0 picks a free ephemeral port.
func Run(configDir string, port int) error {
	loaded, err := deck.Load(configDir)
	if err != nil {
		return err
	}
	if loaded.Notice != "" {
		fmt.Printf("vimcards: %s\n", loaded.Notice)
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return fmt.Errorf("could not listen on localhost: %w", err)
	}
	url := fmt.Sprintf("http://%s", ln.Addr())
	fmt.Printf("vimcards: serving on %s  (ctrl+c to quit)\n", url)

	if err := openBrowser(url); err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: could not open your browser (%v); open %s yourself\n", err, url)
	}

	s := &server{configDir: configDir}
	return http.Serve(ln, s.handler())
}

// server holds the one live drill session behind the JSON API. Exactly one
// of deckRun and endless is non-nil once a session has started; starting a
// new session abandons the old one, which loses nothing (runs are ephemeral).
type server struct {
	configDir string

	mu      sync.Mutex
	deckRun *core.DeckRun
	endless *core.EndlessRun
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.page)
	mux.HandleFunc("GET /api/setup", s.getSetup)
	mux.HandleFunc("GET /api/reference", s.getReference)
	mux.HandleFunc("POST /api/session", s.startSession)
	mux.HandleFunc("GET /api/session", s.getSession)
	mux.HandleFunc("POST /api/session/flip", s.flip)
	mux.HandleFunc("POST /api/session/advance", s.advance)
	return mux
}

func (s *server) page(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(pageHTML)
}

// categoryJSON is one entry of the setup panel's category multi-select: a
// category present in the deck and how many cards carry it.
type categoryJSON struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// lastUsedJSON mirrors settings.Settings for the page: the last-used drill
// settings the setup panel pre-fills from, shared with the TUI menu. Empty
// Categories mean the whole deck.
type lastUsedJSON struct {
	Activity   core.Activity  `json:"activity"`
	FirstSide  core.FirstSide `json:"firstSide"`
	Layout     core.Layout    `json:"layout"`
	Categories []string       `json:"categories,omitempty"`
}

// setupJSON is everything the setup panel needs: the categories derived from
// the deck (with counts) and the same last-used settings the TUI menu
// pre-fills from.
type setupJSON struct {
	PacksDir   string         `json:"packsDir"`
	DeckSize   int            `json:"deckSize"`
	Categories []categoryJSON `json:"categories"`
	LastUsed   lastUsedJSON   `json:"lastUsed"`
}

func (s *server) getSetup(w http.ResponseWriter, _ *http.Request) {
	loaded, err := deck.Load(s.configDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	d := loaded.Deck

	cats := core.Categories(d)
	counts := make(map[string]int, len(cats))
	for _, card := range d {
		for _, c := range card.Categories {
			counts[c]++
		}
	}
	catList := make([]categoryJSON, len(cats))
	for i, c := range cats {
		catList[i] = categoryJSON{Name: c, Count: counts[c]}
	}

	lastUsed := settings.Load(s.configDir)
	// The web frontend has no Daily Review, so a last-used one falls back to
	// the default drill.
	if lastUsed.Activity == core.ActivityDailyReview {
		lastUsed.Activity = core.ActivityDeckRun
	}

	writeJSON(w, setupJSON{
		PacksDir: loaded.PacksDir, DeckSize: len(d),
		Categories: catList,
		LastUsed: lastUsedJSON{
			Activity:   lastUsed.Activity,
			FirstSide:  lastUsed.FirstSide,
			Layout:     lastUsed.Layout,
			Categories: lastUsed.ScopeWithin(cats),
		},
	})
}

// referenceCardJSON is one card line of the Reference: the shared card-line
// rule (keys then description, a mode badge only for informative modes,
// alternates as secondary text) is applied by the page, so all four fields
// are sent verbatim.
type referenceCardJSON struct {
	Mode        core.Mode `json:"mode"`
	Description string    `json:"description"`
	Keys        string    `json:"keys"`
	Alternates  []string  `json:"alternates,omitempty"`
}

// referenceSectionJSON is one category section of the Reference: the category
// and its in-scope cards, in deck order, as grouped by core.Reference.
type referenceSectionJSON struct {
	Category string              `json:"category"`
	Cards    []referenceCardJSON `json:"cards"`
}

// referenceJSON is the whole scoped, category-grouped Reference: a pure
// read-only projection of the deck, categories in sorted order. No session or
// server-side state is involved.
type referenceJSON struct {
	Sections []referenceSectionJSON `json:"sections"`
}

// getReference returns the scoped, category-grouped Reference built by
// core.Reference — the same function the TUI uses (per ADR-0001 the web layer
// never groups cards itself). Repeated `cat` query params scope it; omitting
// them (or selecting every category) returns the whole deck. The endpoint is
// strictly read-only: no session is touched and nothing is persisted.
func (s *server) getReference(w http.ResponseWriter, r *http.Request) {
	loaded, err := deck.Load(s.configDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	d := loaded.Deck

	// Like the setup panel, an all-selected scope means "whole deck".
	scope := r.URL.Query()["cat"]
	if coversAll(scope, core.Categories(d)) {
		scope = nil
	}

	var out referenceJSON
	for _, sec := range core.Reference(d, scope) {
		cards := make([]referenceCardJSON, len(sec.Cards))
		for i, c := range sec.Cards {
			cards[i] = referenceCardJSON{
				Mode: c.Mode, Description: c.Description,
				Keys: c.Keys, Alternates: c.Alternates,
			}
		}
		out.Sections = append(out.Sections, referenceSectionJSON{Category: sec.Category, Cards: cards})
	}
	writeJSON(w, out)
}

// startRequest is the drill the user configured in the setup panel. Empty
// Categories mean the whole deck.
type startRequest struct {
	Activity   string   `json:"activity"`
	FirstSide  string   `json:"firstSide"`
	Categories []string `json:"categories"`
}

func (s *server) startSession(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body: %w", err))
		return
	}
	activity, err := core.ParseActivity(req.Activity)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if activity == core.ActivityDailyReview {
		writeError(w, http.StatusBadRequest, fmt.Errorf("the Daily Review is not available in the web frontend"))
		return
	}
	first, err := core.ParseFirstSide(req.FirstSide)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	// Re-assemble the Deck so Pack edits since the last session are picked
	// up, with the same validation (and error messages) as the TUI.
	loaded, err := deck.Load(s.configDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	d := loaded.Deck

	// Like the TUI menu, an all-selected scope is persisted as "whole deck"
	// so categories added to the deck later stay in scope by default.
	scope := req.Categories
	if coversAll(scope, core.Categories(d)) {
		scope = nil
	}
	scoped, err := core.Scope(d, scope)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	// Persist the chosen settings as the next launch's defaults — shared
	// with the TUI. Settings are a convenience: failure warns, never blocks.
	saved := settings.Load(s.configDir)
	saved.Activity, saved.FirstSide, saved.Categories = activity, first, scope
	if err := settings.Save(s.configDir, saved); err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: could not save settings: %v\n", err)
	}

	src := newRandSource()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.deckRun, s.endless = nil, nil
	if activity == core.ActivityEndless {
		s.endless = core.NewEndlessRun(scoped, src, first)
	} else {
		s.deckRun = core.NewDeckRun(scoped, src, first)
	}
	writeJSON(w, s.state())
}

func (s *server) getSession(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.deckRun == nil && s.endless == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("no drill session started"))
		return
	}
	writeJSON(w, s.state())
}

func (s *server) flip(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.deckRun != nil:
		s.deckRun.Flip()
	case s.endless != nil:
		s.endless.Flip()
	default:
		writeError(w, http.StatusNotFound, fmt.Errorf("no drill session started"))
		return
	}
	writeJSON(w, s.state())
}

// advanceRequest carries the self-grade for a Deck Run advance. Endless Mode
// has no grading, so gotIt is ignored there.
type advanceRequest struct {
	GotIt *bool `json:"gotIt"`
}

func (s *server) advance(w http.ResponseWriter, r *http.Request) {
	var req advanceRequest
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body: %w", err))
			return
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.deckRun != nil:
		if req.GotIt == nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("a Deck Run advance needs a self-grade: gotIt true or false"))
			return
		}
		s.deckRun.Grade(*req.GotIt)
	case s.endless != nil:
		s.endless.Advance()
	default:
		writeError(w, http.StatusNotFound, fmt.Errorf("no drill session started"))
		return
	}
	writeJSON(w, s.state())
}

// faceJSON is the card face currently on display — only the visible side's
// content is ever sent, so the page cannot hold (or leak) the hidden answer
// and flipping genuinely round-trips per ADR-0001.
type faceJSON struct {
	Mode        core.Mode `json:"mode"`
	Description string    `json:"description,omitempty"`
	Keys        string    `json:"keys,omitempty"`
	Alternates  []string  `json:"alternates,omitempty"`
}

// progressJSON mirrors what the TUI's progress row shows for a Deck Run.
type progressJSON struct {
	Pos       int `json:"pos"`
	Total     int `json:"total"`
	Remaining int `json:"remaining"`
	Requeued  int `json:"requeued"`
}

// stateJSON is the full drill state after any action; the page renders it
// verbatim. Face is nil once a Deck Run is done. Progress is nil in Endless
// Mode, which has no position and no end.
type stateJSON struct {
	Activity    core.Activity `json:"activity"`
	Done        bool          `json:"done"`
	Flipped     bool          `json:"flipped"`
	VisibleSide core.Side     `json:"visibleSide,omitempty"`
	Face        *faceJSON     `json:"face,omitempty"`
	Progress    *progressJSON `json:"progress,omitempty"`
}

// state snapshots the live session for the page. Callers must hold s.mu.
func (s *server) state() stateJSON {
	if s.endless != nil {
		r := s.endless
		return stateJSON{
			Activity:    core.ActivityEndless,
			Flipped:     r.Flipped(),
			VisibleSide: r.VisibleSide(),
			Face:        face(r.Current(), r.VisibleSide()),
		}
	}

	r := s.deckRun
	pos, total := r.Progress()
	st := stateJSON{
		Activity: core.ActivityDeckRun,
		Done:     r.Done(),
		Flipped:  r.Flipped(),
		Progress: &progressJSON{Pos: pos, Total: total, Remaining: r.Remaining(), Requeued: r.Requeued()},
	}
	if card, ok := r.Current(); ok {
		st.VisibleSide = r.VisibleSide()
		st.Face = face(card, r.VisibleSide())
	}
	return st
}

// face renders the given side of a card: the description side carries the
// mode and description; the keys side the canonical combination and any
// alternates.
func face(card core.Card, side core.Side) *faceJSON {
	if side == core.SideKeys {
		return &faceJSON{Mode: card.Mode, Keys: card.Keys, Alternates: card.Alternates}
	}
	return &faceJSON{Mode: card.Mode, Description: card.Description}
}

// coversAll reports whether the selected categories include every category
// present in the deck.
func coversAll(selected, all []string) bool {
	if len(all) == 0 {
		return true
	}
	have := make(map[string]bool, len(selected))
	for _, c := range selected {
		have[c] = true
	}
	for _, c := range all {
		if !have[c] {
			return false
		}
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}
