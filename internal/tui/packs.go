package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/chfourie/vimcards/internal/core"
	"github.com/chfourie/vimcards/internal/deck"
)

var packsBindings = []binding{
	{"j / k", "move up and down"},
	{"gg / G", "jump to top / bottom"},
	{"space", "enable / disable the Pack"},
	{"R", "reset a shipped Pack to the shipped version"},
	{"e", "open the Pack in $EDITOR"},
	{"?", "toggle this help"},
	{"q / esc", "back to the menu"},
}

var (
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#F38BA8"})
	stateStyles = map[deck.PackState]lipgloss.Style{
		deck.PackEnabled:   lipgloss.NewStyle().Foreground(goodCol),
		deck.PackDisabled:  lipgloss.NewStyle().Foreground(subtle),
		deck.PackAvailable: lipgloss.NewStyle().Foreground(faint),
	}
)

// editorFinishedMsg reports that the editor opened on a Pack has exited.
type editorFinishedMsg struct{ err error }

// PacksModel is the Packs screen: every Pack, shipped or the user's own,
// with its origin, state and card count. The Pack rules live in the deck
// store; this view only translates keys into store calls and reloads.
type PacksModel struct {
	configDir string
	now       func() time.Time
	parent    SetupModel

	packs []deck.PackInfo
	// deck is the last Deck that loaded without error: it stays in use,
	// and goes back to the menu, until a load error is fixed.
	deck    core.Deck
	loadErr string

	cursor          int
	confirmingReset bool
	notice          string
	pendingG        bool
	showHelp        bool
	width, height   int
}

// NewPacks opens the Packs screen over configDir, returning to parent with
// the reloaded Deck when the user leaves.
func NewPacks(configDir string, parent SetupModel) PacksModel {
	m := PacksModel{configDir: configDir, now: time.Now, parent: parent, deck: parent.deck}
	m.reload()
	return m
}

func (m PacksModel) Init() tea.Cmd { return nil }

// reload re-reads the Packs from disk. A load error is kept for display and
// the last good Deck stays in use.
func (m *PacksModel) reload() {
	loaded, err := deck.Load(m.configDir)
	if loaded.Packs != nil {
		m.packs = loaded.Packs
	}
	if err != nil {
		m.loadErr = err.Error()
	} else {
		m.loadErr = ""
		m.deck = loaded.Deck
	}
	m.cursor = min(m.cursor, max(0, len(m.packs)-1))
}

func (m PacksModel) selected() deck.PackInfo {
	if len(m.packs) == 0 {
		return deck.PackInfo{}
	}
	return m.packs[m.cursor]
}

func resettable(p deck.PackInfo) bool {
	return p.Layer != core.LayerOwn && p.State != deck.PackAvailable
}

func editable(p deck.PackInfo) bool {
	return p.Name != "" && p.State != deck.PackAvailable
}

func (m PacksModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case editorFinishedMsg:
		m.notice = ""
		if msg.err != nil {
			m.notice = "the editor failed: " + msg.err.Error()
		}
		m.reload()
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.showHelp {
			switch msg.String() {
			case "?", "esc", "q", " ", "enter":
				m.showHelp = false
			}
			return m, nil
		}
		if m.confirmingReset {
			return m.answerReset(msg.String())
		}
		m.notice = ""
		wasPendingG := m.pendingG
		m.pendingG = false
		switch msg.String() {
		case "q", "esc":
			return m.leave()
		case "?":
			m.showHelp = true
		case "j", "down":
			m.cursor = min(m.cursor+1, max(0, len(m.packs)-1))
		case "k", "up":
			m.cursor = max(m.cursor-1, 0)
		case "g":
			if wasPendingG {
				m.cursor = 0
			} else {
				m.pendingG = true
			}
		case "G":
			m.cursor = max(0, len(m.packs)-1)
		case " ":
			m.toggle()
		case "R":
			if resettable(m.selected()) {
				m.confirmingReset = true
			}
		case "e":
			if editable(m.selected()) {
				return m, tea.ExecProcess(editorCommand(deck.PackPath(m.configDir, m.selected().Name)),
					func(err error) tea.Msg { return editorFinishedMsg{err} })
			}
		}
	}
	return m, nil
}

func (m PacksModel) answerReset(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y":
		m.confirmingReset = false
		name := m.selected().Name
		backup, err := deck.Reset(m.configDir, name, m.now())
		if err != nil {
			m.notice = err.Error()
		} else {
			m.notice = "reset " + name + " to the shipped version; your copy is in " + filepath.Base(backup)
		}
		m.reload()
	case "n", "esc", "q":
		m.confirmingReset = false
	}
	return m, nil
}

func (m *PacksModel) toggle() {
	p := m.selected()
	if p.Name == "" {
		return
	}
	var err error
	if p.State == deck.PackEnabled {
		err = deck.Disable(m.configDir, p.Name)
	} else {
		err = deck.Enable(m.configDir, p.Name)
	}
	if err != nil {
		m.notice = err.Error()
	}
	m.reload()
}

// leave returns to the menu with the last good Deck, so its categories,
// counts and gauge reflect what changed here.
func (m PacksModel) leave() (tea.Model, tea.Cmd) {
	parent := m.parent.withDeck(m.deck)
	parent.width, parent.height = m.width, m.height
	return backToMenu(parent)
}

// editorCommand opens path in $EDITOR, which may carry arguments (e.g.
// "code -w"), falling back to vi.
func editorCommand(path string) *exec.Cmd {
	editor := strings.Fields(os.Getenv("EDITOR"))
	if len(editor) == 0 {
		editor = []string{"vi"}
	}
	return exec.Command(editor[0], append(editor[1:], path)...)
}

func (m PacksModel) View() string {
	var view string
	if m.showHelp {
		view = helpView("packs", packsBindings)
	} else {
		view = m.listView()
	}
	if m.width == 0 || m.height == 0 {
		return view
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view)
}

func (m PacksModel) listView() string {
	header := titleStyle.Render("vimcards") + dimStyle.Render("  ·  packs")

	nameWidth := 0
	for _, p := range m.packs {
		nameWidth = max(nameWidth, lipgloss.Width(p.Name))
	}
	rows := make([]string, len(m.packs))
	for i, p := range m.packs {
		marker := "  "
		if i == m.cursor {
			marker = cursorStyle.Render("❯ ")
		}
		name := lipgloss.NewStyle().Foreground(text).Width(nameWidth + 3).Render(p.Name)
		origin := dimStyle.Width(10).Render(packOrigin(p))
		state := stateStyles[p.State].Width(11).Render(string(p.State))
		cards := faintStyle.Render(cardCount(p.Cards))
		rows[i] = marker + name + origin + state + cards
	}

	sections := []string{header, "", lipgloss.JoinVertical(lipgloss.Left, rows...), ""}
	if m.loadErr != "" {
		sections = append(sections,
			errorStyle.Width(min(max(m.width-4, 40), 100)).Render(m.loadErr),
			faintStyle.Render("the last good Deck stays in use until this is fixed"), "")
	}
	switch {
	case m.confirmingReset:
		sections = append(sections, noticeStyle.Render(
			"reset "+m.selected().Name+" to the shipped version? your copy is backed up first  (y/n)"))
	case m.notice != "":
		sections = append(sections, noticeStyle.Render(m.notice))
	default:
		sections = append(sections, m.hints())
	}
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func cardCount(n int) string {
	if n == 1 {
		return "1 card"
	}
	return itoa(n) + " cards"
}

func packOrigin(p deck.PackInfo) string {
	if p.Layer == core.LayerOwn {
		return "own"
	}
	return "shipped"
}

// hints offers only the keys that apply to the selected Pack.
func (m PacksModel) hints() string {
	sep := faintStyle.Render("   ·   ")
	p := m.selected()
	toggle := "enable"
	if p.State == deck.PackEnabled {
		toggle = "disable"
	}
	hints := []string{keyHint("j/k", "move"), keyHint("space", toggle)}
	if resettable(p) {
		hints = append(hints, keyHint("R", "reset"))
	}
	if editable(p) {
		hints = append(hints, keyHint("e", "edit"))
	}
	hints = append(hints, keyHint("?", "help"), keyHint("q/esc", "menu"))
	return strings.Join(hints, sep)
}

// withDeck swaps in a reloaded Deck, rebuilding the category picker.
// Categories still present keep their selection; when everything was
// selected, or nothing selected survives, the whole new Deck is selected.
func (m SetupModel) withDeck(d core.Deck) SetupModel {
	wholeDeck := m.allSelected()
	previous := m.selected

	m.deck = d
	m.cats = core.Categories(d)
	m.counts = make(map[string]int, len(m.cats))
	for _, card := range d {
		for _, c := range card.Categories {
			m.counts[c]++
		}
	}
	m.selected = make(map[string]bool, len(m.cats))
	survivors := 0
	for _, c := range m.cats {
		if !wholeDeck && previous[c] {
			m.selected[c] = true
			survivors++
		}
	}
	if survivors == 0 {
		for _, c := range m.cats {
			m.selected[c] = true
		}
	}
	m.cursor = min(m.cursor, m.lastItem())
	return m
}
