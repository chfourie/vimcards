// vimcards is a flashcard drill tool for learning Vim & Neovim keys.
// Running it with no flags opens the TUI setup menu, pre-filled from the
// last-used settings; drill-configuring flags, -reference and -daily bypass
// the menu. The `web` subcommand serves the browser frontend on localhost
// instead.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/deck"
	"github.com/chfourie/vimcards/internal/progress"
	"github.com/chfourie/vimcards/internal/settings"
	"github.com/chfourie/vimcards/internal/tui"
	"github.com/chfourie/vimcards/internal/web"
)

// version is the build version, stamped in by the release build via
// -ldflags "-X main.version=..."; it stays "dev" for local builds.
var version = "dev"

// categoryFlags collects a repeatable -cat flag into a category scope, e.g.
// -cat "visual mode" -cat "windows/panes".
type categoryFlags []string

func (c *categoryFlags) String() string { return fmt.Sprint([]string(*c)) }

func (c *categoryFlags) Set(value string) error {
	*c = append(*c, value)
	return nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "web" {
		runWeb(os.Args[2:])
		return
	}

	firstFlag := flag.String("first", "",
		"first side to present each card on: description, keys, or random (default: last used)")
	endlessFlag := flag.Bool("endless", false,
		"run Endless Mode: a random card forever, with repeats, instead of a Deck Run")
	referenceFlag := flag.Bool("reference", false,
		"open the Reference (a read-only cheat sheet of the deck) instead of a drill, bypassing the setup menu; combine with -cat to scope it")
	dailyFlag := flag.Bool("daily", false,
		"open the Daily Review (every Due card plus the day's New cards) directly, bypassing the setup menu")
	var catFlags categoryFlags
	flag.Var(&catFlags, "cat",
		"restrict the drill to a category; repeatable to union categories (default: last used)")
	versionFlag := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("vimcards %s\n", version)
		return
	}

	configDir, err := deck.ConfigDir()
	if err != nil {
		fail(err)
	}

	loaded, err := deck.Load(configDir)
	if loaded.Notice != "" {
		fmt.Printf("vimcards: %s\n", loaded.Notice)
	}
	if err != nil {
		fail(err)
	}
	d := loaded.Deck

	// Pre-fill from the last-used settings, degrading a saved scope that
	// names categories no longer in the deck back towards the whole deck.
	lastUsed := settings.Load(configDir)
	lastUsed.Categories = lastUsed.ScopeWithin(core.Categories(d))

	// Any drill-configuring flag bypasses the menu and takes precedence;
	// aspects not flagged fall back to the last-used settings.
	flagged := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { flagged[f.Name] = true })

	// The Daily Review takes no configuration: it always covers the whole
	// Deck, description side first.
	daily := flagged["daily"] && *dailyFlag
	if daily {
		for _, conflict := range []struct{ flag, why string }{
			{"first", "the Daily Review always shows the description side first"},
			{"endless", "-endless selects a drill, but the Daily Review is not a drill"},
			{"reference", "each opens a different activity"},
			{"cat", "the Daily Review always covers the whole Deck"},
		} {
			if flagged[conflict.flag] {
				fail(fmt.Errorf("-daily cannot be combined with -%s: %s", conflict.flag, conflict.why))
			}
		}
	}

	// The Reference is a drill-free activity, so it contradicts the drill-only
	// flags; a contradictory invocation fails fast rather than silently
	// ignoring a flag.
	if flagged["reference"] && *referenceFlag {
		if flagged["first"] {
			fail(fmt.Errorf("-reference cannot be combined with -first: -first chooses which side a drill shows and has no effect on the Reference"))
		}
		if flagged["endless"] {
			fail(fmt.Errorf("-reference cannot be combined with -endless: -endless selects a drill, but the Reference is not a drill"))
		}
	}

	chosen := lastUsed
	if flagged["reference"] && *referenceFlag {
		chosen.Activity = core.ActivityReference
	}
	if flagged["endless"] {
		chosen.Activity = core.ActivityDeckRun
		if *endlessFlag {
			chosen.Activity = core.ActivityEndless
		}
	}
	if flagged["first"] {
		chosen.FirstSide, err = core.ParseFirstSide(*firstFlag)
		if err != nil {
			fail(err)
		}
	}
	if flagged["cat"] {
		chosen.Categories = catFlags
	}
	// Only -daily opens the Daily Review directly. Any other flag configures
	// a drill or the Reference, so a last-used Daily Review gives way to the
	// default drill rather than silently ignoring the flag.
	if daily {
		chosen.Activity = core.ActivityDailyReview
	} else {
		chosen.Activity = chosen.Activity.WithoutProgress()
	}

	dailyIO := tui.DailyReviewIO{
		Today:        func() core.Date { return core.DateOf(time.Now()) },
		LoadProgress: func() (core.Progress, error) { return progress.Load(configDir) },
		SaveProgress: func(p core.Progress) error { return progress.Save(configDir, p) },
	}

	src := rand.NewPCG(rand.Uint64(), rand.Uint64())

	var screen tui.Screen
	if len(flagged) > 0 {
		screen, err = directScreen(d, chosen, configDir, dailyIO, src)
		if err != nil {
			fail(err)
		}
		saveLastUsed(configDir, chosen)
	} else {
		screen = menuScreen(d, lastUsed, configDir, dailyIO, src, loaded.Notice)
	}

	if err := tui.Run(screen); err != nil {
		fail(err)
	}
}

// menuScreen is the setup menu, pre-filled from lastUsed and saving what the
// user chooses there as the next launch's defaults.
func menuScreen(d core.Deck, lastUsed settings.Settings, configDir string, dailyIO tui.DailyReviewIO, src rand.Source, notice string) tui.Screen {
	onStart := func(activity core.Activity, first core.FirstSide, layout core.Layout, scope []string) {
		updateLastUsed(configDir, func(s *settings.Settings) {
			s.Activity, s.FirstSide, s.Layout, s.Categories = activity, first, layout, scope
		})
	}
	onRation := func(ration int) {
		updateLastUsed(configDir, func(s *settings.Settings) { s.Ration = ration })
	}
	onAnswer := func(answer core.Answer) {
		updateLastUsed(configDir, func(s *settings.Settings) { s.Answer = answer })
	}
	return tui.NewSetup(d, src, lastUsed.Activity, lastUsed.FirstSide, lastUsed.Layout, lastUsed.Categories, onStart).
		WithAnswer(lastUsed.Answer, onAnswer).
		WithDailyReview(dailyIO, lastUsed.Ration, onRation).
		WithPacks(configDir).
		WithNotice(notice)
}

// directScreen is the screen a launch that bypasses the menu opens: the
// Activity of chosen, set up per the rest of chosen.
func directScreen(d core.Deck, chosen settings.Settings, configDir string, dailyIO tui.DailyReviewIO, src rand.Source) (tui.Screen, error) {
	scoped, err := core.Scope(d, chosen.Categories)
	if err != nil {
		return nil, err
	}
	switch chosen.Activity {
	case core.ActivityDailyReview:
		return tui.StartDailyReview(d, dailyIO, chosen.Ration, chosen.Answer, src)
	case core.ActivityReference:
		// Persist the layout whenever it is toggled inside the Reference,
		// so it reopens the way it was left.
		onLayout := func(layout core.Layout) {
			chosen.Layout = layout
			saveLastUsed(configDir, chosen)
		}
		return tui.NewReference(core.Reference(d, chosen.Categories), chosen.Layout, onLayout), nil
	case core.ActivityEndless:
		return tui.NewEndless(core.NewEndlessRun(scoped, src, chosen.FirstSide, chosen.Answer)), nil
	default:
		return tui.New(core.NewDeckRun(scoped, src, chosen.FirstSide, chosen.Answer)), nil
	}
}

// runWeb is the `vimcards web` subcommand: it serves the browser frontend
// over the same Packs and settings as the TUI, and opens the browser.
func runWeb(args []string) {
	fs := flag.NewFlagSet("vimcards web", flag.ExitOnError)
	port := fs.Int("port", 0, "port to serve on (default: a free ephemeral port)")
	fs.Parse(args)

	configDir, err := deck.ConfigDir()
	if err != nil {
		fail(err)
	}
	if err := web.Run(configDir, *port); err != nil {
		fail(err)
	}
}

// saveLastUsed persists the settings a drill starts with as the next
// launch's menu defaults. Settings are a convenience, so failure to save
// warns rather than blocking the drill.
func saveLastUsed(configDir string, s settings.Settings) {
	if err := settings.Save(configDir, s); err != nil {
		fmt.Fprintf(os.Stderr, "vimcards: could not save settings: %v\n", err)
	}
}

// updateLastUsed rereads the settings file before applying update and saving,
// so settings the Packs screen saved meanwhile (the disabled Packs) are kept.
func updateLastUsed(configDir string, update func(*settings.Settings)) {
	s := settings.Load(configDir)
	update(&s)
	saveLastUsed(configDir, s)
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "vimcards: %v\n", err)
	os.Exit(1)
}
