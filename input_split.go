package prompt

import (
	"bytes"
	"unicode/utf8"
)

const escapeByte = 0x1b

// splitKeys splits what one read from the terminal returned into keys.
//
// feed matches its input against a single key sequence, but a read returns
// everything that arrived since the last one: with key repeat on backspace or
// the arrow keys, or fast typing, that is several keys. Fed whole, nothing
// matches, and the raw bytes end up in the buffer as text ("?[D?[D" for two
// left arrows). Each key in ASCIISequences, each code in binds, and each other
// escape sequence or control byte becomes one key. Plain text in between stays
// together, so a paste is still fed in one piece.
//
// A rune cut off at the end of b is returned as rest, to be completed by the
// next read.
func splitKeys(b []byte, binds []ASCIICodeBind) (keys [][]byte, rest []byte) {
	for len(b) > 0 {
		n := nextKeyLength(b, binds)
		if n == 0 {
			break
		}
		keys = append(keys, b[:n:n])
		b = b[n:]
	}
	return keys, b
}

// nextKeyLength returns the length of the first key in b, or 0 when b starts
// with a rune that has not been read in full yet.
func nextKeyLength(b []byte, binds []ASCIICodeBind) int {
	known := knownKeyLength(b, binds)
	switch {
	case b[0] == escapeByte:
		if n := escapeLength(b); n > known {
			return n
		}
		return known
	case known > 0:
		return known
	case isControlByte(b[0]):
		return 1
	}
	return textLength(b, binds)
}

// knownKeyLength returns the length of the longest key sequence or binding
// code b starts with, or 0.
func knownKeyLength(b []byte, binds []ASCIICodeBind) int {
	n := 0
	for _, s := range ASCIISequences {
		if len(s.ASCIICode) > n && bytes.HasPrefix(b, s.ASCIICode) {
			n = len(s.ASCIICode)
		}
	}
	for _, s := range binds {
		if len(s.ASCIICode) > n && bytes.HasPrefix(b, s.ASCIICode) {
			n = len(s.ASCIICode)
		}
	}
	return n
}

// textLength returns the length of the plain text b starts with. It stops
// before a control byte, before a binding code and before a rune that has not
// been read in full.
func textLength(b []byte, binds []ASCIICodeBind) int {
	n := 0
	for n < len(b) {
		if isControlByte(b[n]) || b[n] == escapeByte {
			return n
		}
		if n > 0 && knownKeyLength(b[n:], binds) > 0 {
			return n
		}
		if !utf8.FullRune(b[n:]) {
			return n
		}
		_, size := utf8.DecodeRune(b[n:])
		n += size
	}
	return n
}

// escapeLength returns the length of the escape sequence b starts with: a CSI
// sequence (ESC [ ...), an SS3 sequence (ESC O x), an alt combination (ESC
// and one key) or a lone escape.
func escapeLength(b []byte) int {
	if len(b) < 2 || b[1] == escapeByte {
		return 1
	}
	switch b[1] {
	case '[':
		i := 2
		for i < len(b) && b[i] >= 0x30 && b[i] <= 0x3f { // parameter bytes
			i++
		}
		for i < len(b) && b[i] >= 0x20 && b[i] <= 0x2f { // intermediate bytes
			i++
		}
		if i < len(b) && b[i] >= 0x40 && b[i] <= 0x7e { // final byte
			return i + 1
		}
		return i
	case 'O':
		if len(b) < 3 {
			return len(b)
		}
		return 3
	}
	if isControlByte(b[1]) || !utf8.FullRune(b[1:]) {
		return 2
	}
	_, size := utf8.DecodeRune(b[1:])
	return 1 + size
}

func isControlByte(c byte) bool {
	return c < 0x20 || c == 0x7f
}
