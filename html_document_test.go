package gohtml

import (
	"strings"
	"testing"
)

func TestHTMLDocumentHTML(t *testing.T) {
	s := `<!DOCTYPE html><html><head><title>This is a title.</title></head><body><p>Line1<br>Line2</p><br/><div class="empty"></div></body></html><!-- aaa -->`
	htmlDoc := parse(strings.NewReader(s))

	actual := htmlDoc.html()
	expected := `<!DOCTYPE html>
<html>
  <head>
    <title>
      This is a title.
    </title>
  </head>
  <body>
    <p>
      Line1
      <br>
      Line2
    </p>
    <br/>
    <div class="empty"></div>
  </body>
</html>
<!-- aaa -->`
	if actual != expected {
		t.Errorf("Invalid result. [expected: %s][actual: %s]", expected, actual)
	}

	// Try again to test idempotency
	htmlDoc = parse(strings.NewReader(actual))
	actual = htmlDoc.html()
	if actual != expected {
		t.Errorf("Invalid result. [expected: %s][actual: %s]", expected, actual)
	}
}

func TestHTMLDocumentAppend(t *testing.T) {
	htmlDoc := &htmlDocument{}
	textElem := &textElement{text: "TestText"}
	htmlDoc.append(textElem)
	if len(htmlDoc.elements) != 1 || htmlDoc.elements[0] != textElem {
		t.Errorf("htmlDocument.elements is invalid. [expected: %+v][actual: %+v]", []element{textElem}, htmlDoc.elements)
	}
}

func TestCondense(t *testing.T) {
	Condense = true
	defer func() {
		Condense = false
	}()
	s := `<!DOCTYPE html><html><head><title>This is a title.</title></head>` +
		`<body><p>` +
		`<strong><code><a>In</a></code>Line</strong>1<br>` +
		`Line2<br />` +
		`<em>Not<div>Inline</div></em>3` +
		`<strong>Un-<a href="Lorem ipsum dolor sit amet, consectetur adipiscing elit">inlined4</a></strong>` +
		`</p><p>A Single Line</p><br/>` +
		`<div class="empty"></div>` +
		`</body></html><!-- aaa -->`
	htmlDoc := parse(strings.NewReader(s))
	actual := htmlDoc.html()
	expected := `<!DOCTYPE html>
<html>
  <head>
    <title>This is a title.</title>
  </head>
  <body>
    <p>
      <strong><code><a>In</a></code>Line</strong>1
      <br>
      Line2
      <br />
      <em>
        Not
        <div>Inline</div>
      </em>
      3
      <strong>
        Un-
        <a href="Lorem ipsum dolor sit amet, consectetur adipiscing elit">inlined4</a>
      </strong>
    </p>
    <p>A Single Line</p>
    <br/>
    <div class="empty"></div>
  </body>
</html>
<!-- aaa -->`
	if actual != expected {
		t.Errorf("Invalid result. [expected: %s][actual: %s]", expected, actual)
	}
}

func TestHTMLTextWithNewline(t *testing.T) {
	s := `
<!DOCTYPE html><html><head></head><body>
<div>
  <span>
    I am content,

      <strong>spaced

        a bit weird.</strong>
  </span>
</div>
</body></html>
	`
	htmlDoc := parse(strings.NewReader(s))

	actual := htmlDoc.html()
	expected := `<!DOCTYPE html>
<html>
  <head></head>
  <body>
    <div>
      <span>
        I am content,
        <strong>
          spaced

          a bit weird.
        </strong>
      </span>
    </div>
  </body>
</html>`
	if actual != expected {
		t.Errorf("Invalid result. [expected: %s][actual: %s]", expected, actual)
	}
}

func TestPreformatting(t *testing.T) {
	s := `
<!DOCTYPE html><html><head></head><body>
<div>
  <span>
    I am <br />content,

      <strong>spaced

        a bit weird.</strong>
  </span>
  <pre>
    The same <br />content,

      <strong>but

        preformatted</strong>
  </pre>
</div>
</body></html>
	`
	htmlDoc := parse(strings.NewReader(s))

	actual := htmlDoc.html()
	expected := `<!DOCTYPE html>
<html>
  <head></head>
  <body>
    <div>
      <span>
        I am
        <br />
        content,
        <strong>
          spaced

          a bit weird.
        </strong>
      </span>
      <pre>
    The same <br />content,

      <strong>but

        preformatted</strong>
  </pre>
    </div>
  </body>
</html>`
	if actual != expected {
		t.Errorf("Invalid result. [expected: %s][actual: %s]", expected, actual)
	}
}

func TestCondenseNoTrailingWhitespace(t *testing.T) {
	Condense = true
	defer func() {
		Condense = false
	}()
	// The text node "This is " ends in a space. The following <a> has a start
	// tag longer than InlineTagMaxLength, so it cannot be inlined and is placed
	// on its own line. The space that separated them must NOT be left dangling
	// as trailing whitespace on the "This is" line.
	s := `<p>This is <a href="/very/long/url/that/keeps/going/and/going">a link</a> here</p>`
	expected := `<p>
  This is
  <a href="/very/long/url/that/keeps/going/and/going">a link</a>
  here
</p>`
	actual := Format(s)
	if actual != expected {
		t.Errorf("Invalid result. [expected: %q][actual: %q]", expected, actual)
	}

	// Inline siblings, by contrast, must keep the spaces that separate them.
	s2 := `<p><span>a</span> and <span>b</span> and <span>c</span></p>`
	expected2 := `<p><span>a</span> and <span>b</span> and <span>c</span></p>`
	if actual2 := Format(s2); actual2 != expected2 {
		t.Errorf("Inline separators not preserved. [expected: %q][actual: %q]", expected2, actual2)
	}
}

func TestCollapseWhitespace(t *testing.T) {
	// Off by default: internal runs of whitespace are preserved.
	if actual := Format(`<div>a    b      c</div>`); actual != "<div>\n  a    b      c\n</div>" {
		t.Errorf("default should preserve internal whitespace. [actual: %q]", actual)
	}

	CollapseWhitespace = true
	defer func() {
		CollapseWhitespace = false
	}()

	if actual := Format(`<div>a    b      c</div>`); actual != "<div>\n  a b c\n</div>" {
		t.Errorf("internal spaces not collapsed. [actual: %q]", actual)
	}
	// Tabs and line breaks collapse too.
	if actual := Format("<div>a\tb\t\tc\n\n   d</div>"); actual != "<div>\n  a b c d\n</div>" {
		t.Errorf("tabs/newlines not collapsed. [actual: %q]", actual)
	}
}

func TestReindentComments(t *testing.T) {
	s := "<div><!-- line one\nline two\nline three --></div>"

	// Off by default: continuation lines stay at column zero.
	expectedOff := "<div>\n  <!-- line one\nline two\nline three -->\n</div>"
	if actual := Format(s); actual != expectedOff {
		t.Errorf("default should leave comment verbatim. [expected: %q][actual: %q]", expectedOff, actual)
	}

	ReindentComments = true
	defer func() {
		ReindentComments = false
	}()

	expectedOn := "<div>\n  <!-- line one\n  line two\n  line three -->\n</div>"
	if actual := Format(s); actual != expectedOn {
		t.Errorf("comment continuation lines not re-indented. [expected: %q][actual: %q]", expectedOn, actual)
	}
	// Single-line comments are untouched.
	if actual := Format(`<div><!-- normal --></div>`); actual != "<div>\n  <!-- normal -->\n</div>" {
		t.Errorf("single-line comment changed. [actual: %q]", actual)
	}
}
