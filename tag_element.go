package gohtml

import (
	"bytes"
	"strings"
	"unicode"
)

// A tagElement represents a tag element of an HTML document.
type tagElement struct {
	tagName     string
	startTagRaw string
	endTagRaw   string

	parent   *tagElement
	children []element

	isRaw                 bool
	isComment             bool
	isChildrenInlineCache *bool
}

// Enable condensing a tag with only inline children onto a single line, or
// completely inlining it with sibling nodes.
// Tags to be treated as inline can be set in `InlineTags`.
// Only inline tags will be completely inlined, while other condensable tags
// will be given their own dedicated (single) line.
var Condense bool

// Tags that are considered inline tags.
// Note: Text nodes are always considered to be inline
var InlineTags = map[string]bool{
	"a":      true,
	"code":   true,
	"em":     true,
	"span":   true,
	"strong": true,
}

// Maximum length of an opening inline tag before it's un-inlined
var InlineTagMaxLength = 40

// Re-indent the continuation lines of a multi-line comment so they line up
// with the comment's indentation level, instead of being left at column zero.
// Each continuation line is dedented and re-indented to the comment's block
// level. When false (the default), the comment's raw text is emitted verbatim.
// Comments inside preformatted elements are never touched.
var ReindentComments bool

func (e *tagElement) isInline() bool {
	if e.isRaw || !InlineTags[e.tagName] || len(e.startTagRaw) > InlineTagMaxLength {
		return false
	}
	return e.isChildrenInline()
}

func (e *tagElement) isChildrenInline() bool {
	if !Condense {
		return false
	}
	if e.isChildrenInlineCache != nil {
		return *e.isChildrenInlineCache
	}

	isInline := true
	for _, child := range e.children {
		isInline = isInline && child.isInline()
	}

	e.isChildrenInlineCache = &isInline
	return isInline
}

// write writes a tag to the buffer.
func (e *tagElement) write(bf *formattedBuffer, isPreviousNodeInline bool) bool {
	if e.isRaw {
		if e.parent != nil && !e.parent.isRaw {
			bf.writeLineFeed()
			bf.writeIndent()
			bf.rawMode = true
			defer func() {
				bf.rawMode = false
			}()
		}
		bf.writeToken(e.startTagRaw, formatterTokenType_Tag)
		for _, child := range e.children {
			child.write(bf, true)
		}
		bf.writeToken(e.endTagRaw, formatterTokenType_Tag)
		return false
	}

	if e.isChildrenInline() && (e.endTagRaw != "" || e.isInline()) {
		// Write the condensed output to a separate buffer, in case it doesn't work out
		condensedBuffer := *bf
		condensedBuffer.buffer = &bytes.Buffer{}

		if bf.buffer.Len() > 0 && (!isPreviousNodeInline || !e.isInline()) {
			condensedBuffer.writeLineFeed()
		}
		condensedBuffer.writeToken(e.startTagRaw, formatterTokenType_Tag)
		if !isPreviousNodeInline && e.endTagRaw != "" {
			condensedBuffer.indentLevel++
		}

		for _, child := range e.children {
			child.write(&condensedBuffer, true)
		}
		if e.endTagRaw != "" {
			condensedBuffer.writeToken(e.endTagRaw, formatterTokenType_Tag)
			if !isPreviousNodeInline {
				condensedBuffer.indentLevel--
			}
		}

		if e.isInline() || len(condensedBuffer.buffer.Bytes()) == 0 || bytes.IndexAny(condensedBuffer.buffer.Bytes()[1:], "\n") == -1 {
			// If we're an inline tag, or there were no newlines were in the buffer,
			// replace the original with the condensed version
			left := bf.buffer.Bytes()
			right := condensedBuffer.buffer.Bytes()
			if len(right) > 0 && right[0] == '\n' {
				// A separating line feed was inserted between the existing
				// content and this element, so any trailing horizontal
				// whitespace already sitting in the main buffer must be
				// stripped, exactly as writeLineFeed would have done had it
				// been called on the main buffer directly.
				left = bytes.TrimRightFunc(left, func(r rune) bool {
					return r != '\n' && unicode.IsSpace(r)
				})
			}
			condensedBuffer.buffer = bytes.NewBuffer(bytes.Join([][]byte{
				left, right,
			}, []byte{}))
			*bf = condensedBuffer

			return e.isInline()
		}
	}

	if bf.buffer.Len() > 0 {
		bf.writeLineFeed()
	}
	e.writeStartTag(bf)
	if e.endTagRaw != "" {
		bf.indentLevel++
	}

	isPreviousNodeInline = false
	for _, child := range e.children {
		isPreviousNodeInline = child.write(bf, isPreviousNodeInline)
	}

	if e.endTagRaw != "" {
		if len(e.children) > 0 {
			bf.writeLineFeed()
		}
		bf.indentLevel--
		bf.writeToken(e.endTagRaw, formatterTokenType_Tag)
	}

	return false
}

// writeStartTag writes the element's opening token to the buffer. For
// multi-line comments, when ReindentComments is set, each continuation line is
// dedented and re-indented to the comment's block level; otherwise the raw
// token is written verbatim.
func (e *tagElement) writeStartTag(bf *formattedBuffer) {
	if !e.isComment || bf.rawMode || !ReindentComments {
		bf.writeToken(e.startTagRaw, formatterTokenType_Tag)
		return
	}

	lines := strings.Split(unifyLineFeed(e.startTagRaw), "\n")
	if len(lines) == 1 {
		bf.writeToken(e.startTagRaw, formatterTokenType_Tag)
		return
	}

	for i, line := range lines {
		if i > 0 {
			bf.writeLineFeed()
			// Strip the line's own leading/trailing whitespace; writeIndent
			// (triggered by writeToken at the start of a fresh line) supplies
			// the correct indentation, which keeps the result idempotent.
			line = strings.TrimSpace(line)
		}
		bf.writeToken(line, formatterTokenType_Tag)
	}
}

// appendChild append an element to the element's children.
func (e *tagElement) appendChild(child element) {
	e.children = append(e.children, child)
}
