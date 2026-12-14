package model

import (
	"strings"
	"testing"

	"github.com/niklasfasching/go-org/org"
)

func parseTitle(t *testing.T, headline string) string {
	t.Helper()
	doc := org.New().Parse(strings.NewReader(headline+"\n"), "")
	items := FromDocument(doc)
	if len(items) == 0 {
		t.Fatalf("no items parsed from %q", headline)
	}
	return items[0].Title
}

// Loads an org file with several paragraphs, a list, and a #+BEGIN_QUOTE
// block under one heading, runs it through the exact save pipeline
// (FromDocument -> ToTree -> ItemsFromTree -> ToOrg), and checks the result
// is byte-for-byte identical to the input when nothing was actually edited.
// Blank lines between sibling blocks are significant in org — no blank line
// between two lines means they're the same paragraph — so losing them
// merges unrelated paragraphs into one on save.
//
// Not covered here: a blank line directly after a heading, before its first
// paragraph, is NOT preserved — go-org's lexer consumes that blank line as
// pure separator before building any node, so by the time the AST exists,
// there's no trace of it anywhere to recover. That's a one-time cosmetic
// loss on a file's first save through epicorg, not a correctness bug (it
// doesn't change what the document means), and fixing it for real would
// mean tracking every heading's raw line position independently of go-org's
// own parse — real complexity, for a purely stylistic blank line, with its
// own risk of silently mis-mapping body text if the two ever disagree on
// what counts as a heading line.
func TestSaveRoundTripPreservesBlankLinesBetweenParagraphs(t *testing.T) {
	content := `* Heading One
Paragraph one, first line.
Paragraph one, second line still part of it.

Paragraph two.

- List item one
- List item two

#+BEGIN_QUOTE
A quoted line.
#+END_QUOTE

* Heading Two
Final paragraph.
`
	doc := org.New().Silent().Parse(strings.NewReader(content), "")
	items := FromDocument(doc)
	nodes := items.ToTree(map[string]bool{})
	roundTripped := ItemsFromTree(nodes, 1).ToOrg()

	if roundTripped != content {
		t.Fatalf("round trip not byte-for-byte identical.\n--- want ---\n%s\n--- got ---\n%s", content, roundTripped)
	}
}

func TestFromDocumentPreservesEmphasisMarkers(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"bold", "* see *important* thing", "see *important* thing"},
		{"italic", "* see /important/ thing", "see /important/ thing"},
		{"underline", "* see _important_ thing", "see _important_ thing"},
		{"strikethrough", "* see +important+ thing", "see +important+ thing"},
		{"code", "* see =important= thing", "see =important= thing"},
		{"verbatim", "* see ~important~ thing", "see ~important~ thing"},
		{"multiple markers in one title", "* /one/ and *two*", "/one/ and *two*"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := parseTitle(t, c.in)
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
