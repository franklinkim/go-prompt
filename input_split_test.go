package prompt

import (
	"reflect"
	"testing"
)

func TestSplitKeys(t *testing.T) {
	scenarioTable := []struct {
		scenario string
		input    string
		binds    []string
		keys     []string
		rest     string
	}{
		{scenario: "single key", input: "\x7f", keys: []string{"\x7f"}},
		{scenario: "repeated backspace", input: "\x7f\x7f\x7f", keys: []string{"\x7f", "\x7f", "\x7f"}},
		{scenario: "repeated arrow keys", input: "\x1b[D\x1b[D\x1b[C", keys: []string{"\x1b[D", "\x1b[D", "\x1b[C"}},
		{scenario: "modified arrow keys", input: "\x1b[1;5D\x1b[1;5C", keys: []string{"\x1b[1;5D", "\x1b[1;5C"}},
		{scenario: "delete key", input: "\x1b[3~\x1b[3~", keys: []string{"\x1b[3~", "\x1b[3~"}},
		{scenario: "ss3 arrow keys", input: "\x1bOA\x1bOB", keys: []string{"\x1bOA", "\x1bOB"}},
		{scenario: "linux console key", input: "\x1b[[B\x7f", keys: []string{"\x1b[[B", "\x7f"}},
		{scenario: "unknown csi sequence is kept whole", input: "\x1b[200~\x7f", keys: []string{"\x1b[200~", "\x7f"}},
		{scenario: "alt combinations", input: "\x1bb\x1bf\x1b\x7f", keys: []string{"\x1bb", "\x1bf", "\x1b\x7f"}},
		{scenario: "escape followed by a sequence", input: "\x1b\x1b[A", keys: []string{"\x1b", "\x1b[A"}},
		{scenario: "lone escape", input: "\x1b", keys: []string{"\x1b"}},
		{scenario: "text stays one key", input: "git status", keys: []string{"git status"}},
		{scenario: "text and control keys", input: "ab\x7fc\x1b[Dd\r", keys: []string{"ab", "\x7f", "c", "\x1b[D", "d", "\r"}},
		{scenario: "control keys", input: "\x01\x05\x17\t", keys: []string{"\x01", "\x05", "\x17", "\t"}},
		{scenario: "multi byte text", input: "grüße ✓\x7f", keys: []string{"grüße ✓", "\x7f"}},
		{scenario: "rune cut off at the end", input: "a\xc3", keys: []string{"a"}, rest: "\xc3"},
		{scenario: "binding codes are kept whole", input: "git st/x", binds: []string{" ", "/"}, keys: []string{"git", " ", "st", "/", "x"}},
		{scenario: "multi byte binding codes", input: "a\x1b[1;9Db", binds: []string{"\x1b[1;9D"}, keys: []string{"a", "\x1b[1;9D", "b"}},
	}

	for _, s := range scenarioTable {
		var binds []ASCIICodeBind
		for _, b := range s.binds {
			binds = append(binds, ASCIICodeBind{ASCIICode: []byte(b)})
		}

		keys, rest := splitKeys([]byte(s.input), binds)

		got := make([]string, 0, len(keys))
		for _, k := range keys {
			got = append(got, string(k))
		}
		if !reflect.DeepEqual(got, s.keys) {
			t.Errorf("%s: keys = %q, want %q", s.scenario, got, s.keys)
		}
		if string(rest) != s.rest {
			t.Errorf("%s: rest = %q, want %q", s.scenario, rest, s.rest)
		}
	}
}

func TestSplitKeysAreKnown(t *testing.T) {
	// A burst of keys must reach feed as keys GetKey knows, never as one
	// NotDefined chunk of control bytes.
	keys, _ := splitKeys([]byte("\x1b[D\x1b[D\x7f\x7f\x1b[3~\x01\x05"), nil)
	if len(keys) != 7 {
		t.Fatalf("got %d keys, want 7: %q", len(keys), keys)
	}
	for _, k := range keys {
		if GetKey(k) == NotDefined {
			t.Errorf("key %q is NotDefined", k)
		}
	}
}
