package prompt

import (
	"bytes"
	"fmt"
	"testing"
)

// recordingWriter keeps what Render flushes instead of writing it out.
type recordingWriter struct {
	VT100Writer
	out []byte
}

func (w *recordingWriter) Flush() error {
	w.out = append(w.out, w.buffer...)
	w.buffer = []byte{}
	return nil
}

func renderMenu(t *testing.T, rows uint16, next int) string {
	t.Helper()

	var suggestions []Suggest
	for i := 0; i < 8; i++ {
		suggestions = append(suggestions, Suggest{Text: fmt.Sprintf("item%d", i)})
	}

	out := &recordingWriter{}
	r := &Render{
		out:                out,
		prefix:             "> ",
		livePrefixCallback: func() (string, bool) { return "", false },
		row:                rows,
		col:                80,
	}

	completion := NewCompletionManager(func(Document) []Suggest { return suggestions }, 6)
	buf := NewBuffer()
	buf.InsertText("i", false, true)
	completion.Update(*buf.Document())
	for i := 0; i < next; i++ {
		completion.Next()
	}

	r.Render(buf, completion)

	return string(out.out)
}

func countItems(out string) int {
	n := 0
	for i := 0; i < 8; i++ {
		if bytes.Contains([]byte(out), []byte(fmt.Sprintf("item%d", i))) {
			n++
		}
	}
	return n
}

func TestRenderSmallWindow(t *testing.T) {
	scenarioTable := []struct {
		scenario string
		rows     uint16
		next     int
		items    int
		selected string
	}{
		{scenario: "tall window shows completions.max rows", rows: 20, items: 6},
		{scenario: "small window shows the rows below the input", rows: 5, items: 4},
		{scenario: "one row has no room for a menu", rows: 1, items: 0},
		{scenario: "selection stays visible in a small window", rows: 4, next: 6, items: 3, selected: "item5"},
	}

	for _, s := range scenarioTable {
		out := renderMenu(t, s.rows, s.next)

		if bytes.Contains([]byte(out), []byte("\x1b[2J")) {
			t.Errorf("%s: the screen was erased", s.scenario)
		}
		if bytes.Contains([]byte(out), []byte("too small")) {
			t.Errorf("%s: rendered the window too small warning", s.scenario)
		}
		if got := countItems(out); got != s.items {
			t.Errorf("%s: rendered %d menu rows, want %d", s.scenario, got, s.items)
		}
		if s.selected != "" && !bytes.Contains([]byte(out), []byte(s.selected)) {
			t.Errorf("%s: selected %s is not visible", s.scenario, s.selected)
		}
	}
}
