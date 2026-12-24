package secureprocess

import (
	"bytes"
	"regexp"
	"strings"
)

// String sequences (DCS, SOS, OSC, PM, APC) end at BEL, at ST or with their line, so none swallows the rest.
// Every ESC and C1 character is matched by some branch, so the text that is left cannot form a sequence again.
var unprintable = regexp.MustCompile(strings.Join([]string{
	`\x1b[PX\]^_][^\x07\x1b\x{9c}\n]*(?:\x07|\x1b\\|\x{9c})?`,
	`\x1b\[[0-?]*[ -/]*[@-~]`,         // CSI
	`\x1b[ -/]*[0-~]`,                 // every other escape
	`[\x00-\x08\x0b-\x1f\x7f-\x{9f}]`, // control characters, except tab and newline
}, "|"))

func toText(bytes []byte) string {
	return unprintable.ReplaceAllString(strings.ToValidUTF8(string(bytes), "\uFFFD"), "")
}

// head keeps the first bytes and counts the rest as overflow.
type head struct {
	kept       []byte
	room       int
	overflowed bool
}

func (h *head) add(chunk []byte) {
	if len(chunk) > h.room {
		h.overflowed = true
	}
	n := min(len(chunk), h.room)
	h.kept = append(h.kept, chunk[:n]...)
	h.room -= n
}

func (h *head) text() string { return toText(h.kept) }

// answer is what one stream brings of an exchange.
type answer struct {
	output head // what came before the marker
	marker []byte
	held   []byte // from the marker on. Until it comes, the last bytes, which may be its start
	rest   string // what follows the marker on its line
	over   bool   // whether that line is
}

func (a *answer) add(chunk []byte) {
	if a.over {
		return
	}
	a.held = append(a.held, chunk...)
	at := bytes.Index(a.held, a.marker)
	before := at
	if at < 0 {
		before = max(0, len(a.held)-len(a.marker)+1)
	}
	a.output.add(a.held[:before])
	a.held = append(a.held[:0], a.held[before:]...)
	if at < 0 {
		return
	}
	line := a.held[len(a.marker):]
	line, _, ended := bytes.Cut(line[:min(len(line), restMaxBytes)], []byte("\n"))
	if ended || len(line) == restMaxBytes {
		a.rest, a.over = toText(line), true
	}
}

// text is the output. If the marker never came, all that did.
func (a *answer) text() string {
	if !bytes.Contains(a.held, a.marker) {
		a.output.add(a.held)
	}
	return a.output.text()
}
