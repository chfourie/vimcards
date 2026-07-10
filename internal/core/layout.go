package core

import "fmt"

// Layout is the Reference's presentation, toggled in place: flat (one
// scrolling column with category headers) or two-pane (a category sidebar
// beside that category's cards). The last-used layout becomes the next
// session's default. It applies only to the Reference; the drills ignore it.
type Layout string

const (
	LayoutFlat    Layout = "flat"
	LayoutTwoPane Layout = "two-pane"
)

// ParseLayout validates a Layout setting from user input (e.g. a persisted
// settings file), returning a descriptive error for anything outside flat or
// two-pane.
func ParseLayout(s string) (Layout, error) {
	switch Layout(s) {
	case LayoutFlat, LayoutTwoPane:
		return Layout(s), nil
	default:
		return "", fmt.Errorf("unknown layout %q (valid: flat, two-pane)", s)
	}
}

// Toggle returns the other Layout, so a single key can switch between flat
// and two-pane in place.
func (l Layout) Toggle() Layout {
	if l == LayoutTwoPane {
		return LayoutFlat
	}
	return LayoutTwoPane
}
