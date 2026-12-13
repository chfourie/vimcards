package tui

import (
	"math/rand/v2"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/chfourie/vimcards/internal/core"
)

// setupCatColumns is the number of columns the category picker lays its
// checkboxes out in, ordered column-major so the alphabetical flow reads
// down each column.
const setupCatColumns = 2

var (
	cursorStyle   = lipgloss.NewStyle().Bold(true).Foreground(accent)
	choiceOn      = lipgloss.NewStyle().Bold(true).Foreground(accent)
	choiceOff     = lipgloss.NewStyle().Foreground(subtle)
	fieldLabel    = lipgloss.NewStyle().Foreground(text).Width(14)
	checkOnStyle  = lipgloss.NewStyle().Foreground(goodCol)
	checkOffStyle = lipgloss.NewStyle().Foreground(faint)
	catOnStyle    = lipgloss.NewStyle().Foreground(text)
	catOffStyle   = lipgloss.NewStyle().Foreground(subtle)
	noticeStyle   = lipgloss.NewStyle().Foreground(warnCol)
)

var (
	activityOptions = []core.Activity{
		core.ActivityDeckRun, core.ActivityEndless, core.ActivityDailyReview, core.ActivityReference,
	}
	activityLabels = map[core.Activity]string{
		core.ActivityDeckRun:     "Deck Run",
		core.ActivityEndless:     "Endless Mode",
		core.ActivityDailyReview: "Daily Review",
		core.ActivityReference:   "Reference",
	}
	firstSideOptions = []core.FirstSide{core.FirstSideDescription, core.FirstSideKeys, core.FirstSideRandom}
	answerOptions    = []core.Answer{core.AnswerType, core.AnswerFlip}
)

// SetupModel is the Screen for the setup menu, the menu-first
// launch experience: activity, first side, answer, and a category
// multi-select derived from the deck, pre-filled from the last-used settings
// so the habitual path is `vimcards` + enter. Like the drill models it is a
// thin view: scope filtering and drill construction stay in core, and
// persisting the chosen settings is delegated to the injected callbacks.
type SetupModel struct {
	deck    core.Deck
	src     rand.Source
	onStart func(activity core.Activity, first core.FirstSide, layout core.Layout, scope []string)

	answer   core.Answer
	onAnswer func(answer core.Answer)
	// terminal is what the terminal can report of a key press, once known.
	terminal      core.Terminal
	terminalKnown bool

	dailyIO     DailyReviewIO
	ration      int
	onRation    func(ration int)
	gauge       core.Gauge
	progressErr error

	configDir string // where the Packs live; empty when the Packs screen is unavailable

	activity core.Activity
	first    core.FirstSide
	layout   core.Layout

	cats     []string // every category in the deck, sorted
	counts   map[string]int
	selected map[string]bool

	// cursor walks a flat item list: 0 = activity, 1 = first side,
	// 2 = answer, 3 = new per batch, then the category grid in column-major
	// order.
	cursor        int
	notice        string
	pendingG      bool // a leading g is armed, waiting for the second g of gg
	showHelp      bool
	width, height int
}

// NewSetup returns the setup menu over deck, pre-selecting the last-used
// activity, first side, and scope (nil scope = whole deck, all categories
// selected). When the user starts the drill it calls onStart with the chosen
// settings — the hook for persisting them as the next launch's defaults —
// then hands the program over to the matching drill model, built with src.
func NewSetup(deck core.Deck, src rand.Source, activity core.Activity, first core.FirstSide,
	layout core.Layout, scope []string,
	onStart func(core.Activity, core.FirstSide, core.Layout, []string)) SetupModel {

	cats := core.Categories(deck)
	counts := core.CategoryCounts(deck)

	selected := make(map[string]bool, len(cats))
	if len(scope) == 0 {
		for _, c := range cats {
			selected[c] = true
		}
	} else {
		for _, c := range scope {
			selected[c] = true
		}
	}

	if layout == "" {
		layout = core.LayoutFlat
	}
	return SetupModel{
		deck: deck, src: src, onStart: onStart,
		activity: activity, first: first, layout: layout,
		answer: core.DefaultAnswer,
		cats:   cats, counts: counts, selected: selected,
	}
}

// WithAnswer pre-selects answer, the last-used Answer setting, in place of
// the default; onAnswer is told whenever the user changes it, the hook for
// persisting it.
func (m SetupModel) WithAnswer(answer core.Answer, onAnswer func(core.Answer)) SetupModel {
	m.answer, m.onAnswer = answer, onAnswer
	return m
}

func (m SetupModel) inTerminal(terminal core.Terminal) Screen {
	m.terminal, m.terminalKnown = terminal, true
	return m
}

// WithDailyReview makes the Daily Review startable from the menu: dailyIO
// supplies today's date and the stored Progress, ration is how many New
// cards one pull introduces, and onRation is told whenever the user
// changes it, the hook for persisting it.
func (m SetupModel) WithDailyReview(dailyIO DailyReviewIO, ration int, onRation func(int)) SetupModel {
	m.dailyIO, m.ration, m.onRation = dailyIO, ration, onRation
	m.reloadProgress()
	return m
}

// WithPacks makes the Packs screen reachable from the menu with p, managing
// the Packs in configDir.
func (m SetupModel) WithPacks(configDir string) SetupModel {
	m.configDir = configDir
	return m
}

// withDeck swaps in a reloaded Deck, rebuilding the category picker.
// Categories still present keep their selection; when everything was
// selected, or nothing selected survives, the whole new Deck is selected.
func (m SetupModel) withDeck(d core.Deck) SetupModel {
	wholeDeck := m.allSelected()
	previous := m.selected

	m.deck = d
	m.cats = core.Categories(d)
	m.counts = core.CategoryCounts(d)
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

// WithNotice opens the menu showing notice, such as a one-time message from
// loading the Packs, until the first key.
func (m SetupModel) WithNotice(notice string) SetupModel {
	m.notice = notice
	return m
}

// backToMenuMsg tells the menu it is showing again after an Activity, so
// the gauge picks up the Progress that Activity wrote.
type backToMenuMsg struct{}

func backToMenu(menu Screen) (Screen, tea.Cmd) {
	return menu, func() tea.Msg { return backToMenuMsg{} }
}

func (m *SetupModel) reloadProgress() {
	if m.dailyIO.LoadProgress == nil {
		return
	}
	progress, err := m.dailyIO.LoadProgress()
	m.progressErr = err
	if err == nil {
		m.gauge = core.Summarize(m.deck, progress, m.dailyIO.Today())
	}
}

// stepAnswer cycles the Answer setting, which stays as it is while the
// selected Activity has no cards to answer.
func (m *SetupModel) stepAnswer(dir int) {
	if !m.activity.UsesAnswer() {
		return
	}
	m.answer = cycle(answerOptions, m.answer, dir)
	if m.onAnswer != nil {
		m.onAnswer(m.answer)
	}
}

func (m *SetupModel) stepRation(dir int) {
	ration := core.StepRation(m.ration, dir)
	if ration == m.ration {
		return
	}
	m.ration = ration
	if m.onRation != nil {
		m.onRation(ration)
	}
	m.reloadProgress()
}

func (m SetupModel) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case backToMenuMsg:
		m.reloadProgress()
	case tea.KeyPressMsg:
		key := controlKey(msg)
		if m.showHelp {
			switch key {
			case "ctrl+c":
				return m, tea.Quit
			case "?", "esc", "q", "space", "enter":
				m.showHelp = false
			}
			return m, nil
		}
		m.notice = ""
		jumpTop := pressedGG(&m.pendingG, key)
		switch key {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.showHelp = true
		case "j", "down":
			if m.cursor < m.lastItem() {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "g":
			if jumpTop {
				m.cursor = 0
			}
		case "G":
			m.cursor = m.lastItem()
		case "h", "left":
			m.horizontal(-1)
		case "l", "right":
			m.horizontal(+1)
		case "space":
			m.toggle()
		case "a":
			m.toggleAll()
		case "enter":
			return m.startDrill()
		case "p":
			return m.openPacks()
		}
	}
	return m, nil
}

const (
	activityItem = iota
	firstSideItem
	answerItem
	rationItem
	firstCategoryItem
)

// lastItem is the flat index of the final navigable item.
func (m SetupModel) lastItem() int { return firstCategoryItem + len(m.cats) - 1 }

// catRows is the height of the category grid.
func (m SetupModel) catRows() int {
	return (len(m.cats) + setupCatColumns - 1) / setupCatColumns
}

// horizontal moves the selection on a field row (choosing among its
// options), or jumps the cursor across category columns.
func (m *SetupModel) horizontal(dir int) {
	switch m.cursor {
	case activityItem:
		m.activity = cycle(activityOptions, m.activity, dir)
	case firstSideItem:
		m.first = cycle(firstSideOptions, m.first, dir)
	case answerItem:
		m.stepAnswer(dir)
	case rationItem:
		m.stepRation(dir)
	default:
		cat := m.cursor - firstCategoryItem + dir*m.catRows()
		if cat >= 0 && cat < len(m.cats) {
			m.cursor = cat + firstCategoryItem
		}
	}
}

// toggle flips the category under the cursor, or advances the option on a
// field row so space "does the obvious thing" everywhere.
func (m *SetupModel) toggle() {
	switch m.cursor {
	case activityItem:
		m.activity = cycle(activityOptions, m.activity, +1)
	case firstSideItem:
		m.first = cycle(firstSideOptions, m.first, +1)
	case answerItem:
		m.stepAnswer(+1)
	case rationItem:
		m.stepRation(+1)
	default:
		cat := m.cats[m.cursor-firstCategoryItem]
		m.selected[cat] = !m.selected[cat]
	}
}

// toggleAll selects every category, or clears them all when everything is
// already selected.
func (m *SetupModel) toggleAll() {
	all := true
	for _, c := range m.cats {
		if !m.selected[c] {
			all = false
			break
		}
	}
	for _, c := range m.cats {
		m.selected[c] = !all
	}
}

// startDrill confirms the menu: it reports the chosen settings through
// onStart and swaps in the drill model for the selected activity, scoped per
// the category selection.
func (m SetupModel) startDrill() (Screen, tea.Cmd) {
	if m.activity.UsesProgress() {
		return m.startDailyReview()
	}

	scope := m.scope()
	if len(scope) == 0 && !m.allSelected() {
		m.notice = "select at least one category to drill"
		return m, nil
	}

	if m.onStart != nil {
		m.onStart(m.activity, m.first, m.layout, scope)
	}

	scoped, err := core.Scope(m.deck, scope)
	if err != nil { // unreachable: scope is drawn from the deck's own categories
		m.notice = err.Error()
		return m, nil
	}

	if m.activity == core.ActivityReference {
		// Persist the layout whenever it is toggled inside the Reference, so
		// the Reference reopens the way it was left.
		onLayout := func(layout core.Layout) {
			if m.onStart != nil {
				m.onStart(m.activity, m.first, layout, scope)
			}
		}
		ref := NewReference(core.Reference(m.deck, scope), m.layout, onLayout)
		ref.width, ref.height = m.width, m.height
		ref.parent = m
		return ref, nil
	}

	if m.activity == core.ActivityEndless {
		drill := NewEndless(core.NewEndlessRun(scoped, m.src, m.first, m.answer))
		drill.width, drill.height = m.width, m.height
		drill.parent = m
		return drill, nil
	}
	drill := New(core.NewDeckRun(scoped, m.src, m.first, m.answer))
	drill.width, drill.height = m.width, m.height
	drill.parent = m
	return drill, nil
}

// startDailyReview swaps in today's Daily Review. It covers the whole deck
// description side first, so the category selection and First side are not
// consulted; they are still reported through onStart so they survive as the
// drills' last-used settings.
func (m SetupModel) startDailyReview() (Screen, tea.Cmd) {
	if m.dailyIO.LoadProgress == nil {
		m.notice = "the Daily Review is not available here"
		return m, nil
	}
	review, err := StartDailyReview(m.deck, m.dailyIO, m.ration, m.answer, m.src)
	if err != nil {
		m.notice = err.Error()
		return m, nil
	}

	if m.onStart != nil {
		m.onStart(m.activity, m.first, m.layout, m.scope())
	}
	review.width, review.height = m.width, m.height
	review.parent = m
	return review, nil
}

// openPacks swaps in the Packs screen, which hands back a menu over the
// reloaded Deck when the user leaves it.
func (m SetupModel) openPacks() (Screen, tea.Cmd) {
	if m.configDir == "" {
		m.notice = "the Packs screen is not available here"
		return m, nil
	}
	packs := NewPacks(m.configDir, m)
	packs.width, packs.height = m.width, m.height
	return packs, nil
}

// scope is the category scope the current selection stands for: nil (the
// whole deck) when everything is selected, else the selected categories.
// Persisting all-selected as "whole deck" keeps categories added to the deck
// later in scope by default.
func (m SetupModel) scope() []string {
	if m.allSelected() {
		return nil
	}
	var scope []string
	for _, c := range m.cats {
		if m.selected[c] {
			scope = append(scope, c)
		}
	}
	return scope
}

func (m SetupModel) allSelected() bool {
	for _, c := range m.cats {
		if !m.selected[c] {
			return false
		}
	}
	return true
}

// inScope is the cards the current selection would drill.
func (m SetupModel) inScope() core.Deck {
	if m.allSelected() {
		return m.deck
	}
	scope := m.scope()
	if len(scope) == 0 {
		return nil
	}
	scoped, err := core.Scope(m.deck, scope)
	if err != nil {
		return nil
	}
	return scoped
}

func (m SetupModel) View() string {
	var view string
	if m.showHelp {
		view = helpView("setup", setupBindings)
	} else {
		view = m.menuView()
	}
	if m.width == 0 || m.height == 0 {
		return view
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view)
}

func (m SetupModel) menuView() string {
	header := titleStyle.Render("vimcards") + dimStyle.Render("  ·  set up your drill")

	activityRow := m.fieldRow(activityItem, "Activity", activityChoices(m.activity))

	sections := []string{
		header,
		"",
		activityRow,
		m.firstSideRow(),
		m.answerRow(),
		m.rationRow(),
		"",
		m.categoriesHeader(),
		m.categoriesGrid(),
		"",
	}

	if m.notice != "" {
		sections = append(sections, m.noticeLine())
	} else {
		sections = append(sections, m.hints())
	}

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// noticeLine wraps a notice too long for the terminal rather than cutting
// it off.
func (m SetupModel) noticeLine() string {
	style := noticeStyle
	if wrapAt := max(m.width-4, 40); m.width > 0 && lipgloss.Width(m.notice) > wrapAt {
		style = style.Width(wrapAt)
	}
	return style.Render(m.notice)
}

// fieldRow renders a horizontal choice field ("Activity   Deck Run
// Endless Mode") with the selected option picked out and a cursor marker
// when the row is focused.
func (m SetupModel) fieldRow(index int, label, choices string) string {
	return m.cursorMarker(index) + fieldLabel.Render(label) + choices
}

var dimFieldLabel = lipgloss.NewStyle().Foreground(faint).Width(14)

// firstSideRow renders the First side field, dimmed and annotated unless a
// drill is selected: First side is a drill-only setting.
func (m SetupModel) firstSideRow() string {
	if !m.activity.UsesFirstSide() {
		return m.unusedFieldRow(firstSideItem, "First side", unusedChoices(firstSideOptions))
	}
	return m.fieldRow(firstSideItem, "First side", choices(firstSideOptions, m.first))
}

// answerRow renders the Answer field, dimmed and annotated for an Activity
// with no cards to answer.
func (m SetupModel) answerRow() string {
	if !m.activity.UsesAnswer() {
		return m.unusedFieldRow(answerItem, "Answer", unusedChoices(answerOptions))
	}
	return m.fieldRow(answerItem, "Answer", choices(answerOptions, m.answer)) + m.flipNote()
}

// flipNote says how many of the cards the selected Activity would drill
// fall back to flipping, where the Answer is type and the terminal is known
// to lack the kitty keyboard protocol. It says nothing where no card falls
// back.
func (m SetupModel) flipNote() string {
	if m.answer != core.AnswerType || !m.terminalKnown || m.terminal == core.TerminalKitty {
		return ""
	}
	cards := " cards"
	flip := core.CardsThatFlip(m.cardsToDrill(), m.terminal)
	switch flip {
	case 0:
		return ""
	case 1:
		cards = " card"
	}
	return dimStyle.Render("   (" + itoa(flip) + cards + " will flip in this terminal)")
}

// cardsToDrill is the cards the selected Activity would cover: the whole
// Deck for the Daily Review, the cards in Scope for a drill.
func (m SetupModel) cardsToDrill() core.Deck {
	if !m.activity.UsesScope() {
		return m.deck
	}
	return m.inScope()
}

// unusedFieldRow renders a choice field the selected Activity does not use:
// dimmed and annotated with the Activity that ignores it.
func (m SetupModel) unusedFieldRow(index int, label, options string) string {
	return m.cursorMarker(index) + dimFieldLabel.Render(label) +
		faintStyle.Render(options+"   (not used by "+activityLabels[m.activity]+")")
}

// unusedChoices renders the options of a field with none of them selected.
func unusedChoices[T ~string](options []T) string {
	parts := make([]string, len(options))
	for i, opt := range options {
		parts[i] = faintStyle.Render("○ " + string(opt))
	}
	return strings.Join(parts, "   ")
}

// rationRow renders the Daily Review's Ration, dimmed for other Activities.
func (m SetupModel) rationRow() string {
	value := "‹ " + itoa(m.ration) + " ›"
	if !m.activity.UsesRation() {
		return m.cursorMarker(rationItem) + dimFieldLabel.Render("New per batch") +
			faintStyle.Render(value+"   (Daily Review only)")
	}
	return m.fieldRow(rationItem, "New per batch", choiceOn.Render(value))
}

func (m SetupModel) cursorMarker(index int) string {
	if m.cursor == index {
		return cursorStyle.Render("❯ ")
	}
	return "  "
}

func activityChoices(current core.Activity) string {
	parts := make([]string, len(activityOptions))
	for i, opt := range activityOptions {
		parts[i] = renderChoice(activityLabels[opt], opt == current)
	}
	return strings.Join(parts, "   ")
}

// choices renders the options of a field whose options are their own
// labels, with current picked out.
func choices[T ~string](options []T, current T) string {
	parts := make([]string, len(options))
	for i, opt := range options {
		parts[i] = renderChoice(string(opt), opt == current)
	}
	return strings.Join(parts, "   ")
}

func renderChoice(label string, selected bool) string {
	if selected {
		return choiceOn.Render("● " + label)
	}
	return choiceOff.Render("○ " + label)
}

func (m SetupModel) categoriesHeader() string {
	selected := 0
	for _, c := range m.cats {
		if m.selected[c] {
			selected++
		}
	}
	if !m.activity.UsesScope() {
		return "  " + dimFieldLabel.Render("Categories") + m.gaugeLine()
	}
	summary := itoa(selected) + " of " + itoa(len(m.cats)) + " selected  ·  " +
		itoa(len(m.inScope())) + " cards in scope"
	style := dimStyle
	if selected == 0 {
		style = noticeStyle
	}
	return "  " + fieldLabel.Render("Categories") + style.Render(summary)
}

// gaugeLine stands in for the "cards in scope" counter while the Daily
// Review is selected, since the review ignores the category selection.
func (m SetupModel) gaugeLine() string {
	if m.progressErr != nil {
		return noticeStyle.Render(m.progressErr.Error() + " (Daily Review unavailable)")
	}
	g := m.gauge
	return dimStyle.Render("due " + itoa(g.Due) + " · new " + itoa(g.New) + " · essential " +
		itoa(g.EssentialKnown) + "/" + itoa(g.EssentialTotal) + " known")
}

// categoriesGrid renders the category multi-select as a column-major
// checkbox grid: every category present in the deck, with its card count.
func (m SetupModel) categoriesGrid() string {
	rows := m.catRows()
	nameWidth, countWidth := 0, 0
	for _, c := range m.cats {
		if w := lipgloss.Width(c); w > nameWidth {
			nameWidth = w
		}
		if w := len(itoa(m.counts[c])); w > countWidth {
			countWidth = w
		}
	}

	lines := make([]string, rows)
	for row := 0; row < rows; row++ {
		var cells []string
		for col := 0; col < setupCatColumns; col++ {
			i := col*rows + row
			if i >= len(m.cats) {
				break
			}
			cells = append(cells, m.categoryCell(i, nameWidth, countWidth))
		}
		lines[row] = strings.Join(cells, "      ")
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (m SetupModel) categoryCell(i, nameWidth, countWidth int) string {
	cat := m.cats[i]

	checkOn, checkOff, nameOn, nameOff := checkOnStyle, checkOffStyle, catOnStyle, catOffStyle
	if !m.activity.UsesScope() {
		checkOn, checkOff, nameOn, nameOff = faintStyle, faintStyle, faintStyle, faintStyle
	}
	check, name := checkOff.Render("· "), nameOff
	if m.selected[cat] {
		check, name = checkOn.Render("✓ "), nameOn
	}

	pad := strings.Repeat(" ", nameWidth-lipgloss.Width(cat)+2)
	count := strings.Repeat(" ", countWidth-len(itoa(m.counts[cat]))) + itoa(m.counts[cat])

	return m.cursorMarker(i+firstCategoryItem) + check + name.Render(cat) + pad + faintStyle.Render(count)
}

func (m SetupModel) hints() string {
	sep := faintStyle.Render("   ·   ")
	return keyHint("j/k/h/l", "move") + sep +
		keyHint("space", "toggle") + sep +
		keyHint("a", "all") + sep +
		keyHint("enter", "start") + sep +
		keyHint("p", "packs") + sep +
		keyHint("?", "help") + sep +
		keyHint("q", "quit")
}

// cycle steps through options from current by dir, wrapping at both ends.
func cycle[T comparable](options []T, current T, dir int) T {
	for i, opt := range options {
		if opt == current {
			return options[((i+dir)%len(options)+len(options))%len(options)]
		}
	}
	return options[0]
}
