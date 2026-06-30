package gohtml

import (
	"regexp"
	"strings"
)

// Collapse every run of whitespace inside a text node (including line breaks)
// down to a single space, the way a browser collapses inline whitespace when
// rendering. When false (the default), only leading and trailing whitespace is
// collapsed and internal runs of spaces, tabs and line breaks are preserved
// as-is.
var CollapseWhitespace bool

var (
	// Matches leading and trailing whitespace runs (the default behaviour).
	edgeWhitespaceRegexp = regexp.MustCompile(`^\s+|\s+$`)
	// Matches every whitespace run (used when CollapseWhitespace is true).
	allWhitespaceRegexp = regexp.MustCompile(`\s+`)
)

// A textElement represents a text element of an HTML document.
type textElement struct {
	text   string
	parent *tagElement
}

func (e *textElement) isInline() bool {
	// Text nodes are always considered to be inline
	return true
}

// write writes a text to the buffer.
func (e *textElement) write(bf *formattedBuffer, isPreviousNodeInline bool) bool {
	text := unifyLineFeed(e.text)
	if e.parent != nil && e.parent.isRaw {
		bf.writeToken(text, formatterTokenType_Text)
		return true
	}

	if !isPreviousNodeInline {
		bf.writeLineFeed()
	}

	// Collapse whitespace. By default only the leading and trailing runs are
	// collapsed (preserving internal spacing and line breaks); when
	// CollapseWhitespace is set, every internal run is collapsed too.
	if CollapseWhitespace {
		text = allWhitespaceRegexp.ReplaceAllString(text, " ")
	} else {
		text = edgeWhitespaceRegexp.ReplaceAllString(text, " ")
	}
	lines := strings.Split(text, "\n")
	for l, line := range lines {
		if l > 0 {
			bf.writeLineFeed()
		}
		for _, word := range strings.Split(line, " ") {
			bf.writeToken(word, formatterTokenType_Text)
		}
	}
	return true
}
