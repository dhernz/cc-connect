package telegram

import (
	"strings"
	"testing"
)

const longReply = "This first line is deliberately longer than eighty characters so it is not used as a title.\n" +
	"Second paragraph with enough text to push the reply well past the collapse threshold of one hundred fifty characters."

func TestCollapseRepliesDefaultWraps(t *testing.T) {
	pl, err := New(map[string]any{"token": "test-token"})
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*Platform)
	if !p.collapseReplies {
		t.Fatal("collapse_replies should default to true")
	}
	if got := p.formatRichMarkdown(longReply); !strings.Contains(got, "<details>") {
		t.Fatalf("default rich output should collapse, got %q", got)
	}
	if got := p.formatHTML(longReply); !strings.Contains(got, "<blockquote expandable>") {
		t.Fatalf("default HTML output should collapse, got %q", got)
	}
}

func TestCollapseRepliesFalseSendsPlain(t *testing.T) {
	pl, err := New(map[string]any{"token": "test-token", "collapse_replies": false})
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*Platform)
	if got := p.formatRichMarkdown(longReply); strings.Contains(got, "<details") || got != strings.TrimSpace(longReply) {
		t.Fatalf("rich output should be unchanged, got %q", got)
	}
	got := p.formatHTML(longReply)
	if strings.Contains(got, "<blockquote") {
		t.Fatalf("HTML output should not be wrapped, got %q", got)
	}
	if !strings.Contains(got, "Second paragraph") {
		t.Fatalf("HTML output lost text, got %q", got)
	}
}
