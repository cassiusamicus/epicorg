package api

import (
	"testing"

	"epicorg/internal/model"
)

func TestDocToContentSeparatesPreambleFromFirstHeadingWithBlankLine(t *testing.T) {
	doc := model.Document{
		Preamble: "#+TITLE: My File\n#+OPTIONS: toc:4",
		Nodes: []*model.Node{
			{ID: "0", Title: "First heading", Children: []*model.Node{}},
		},
	}

	got := docToContent(doc)
	want := "#+TITLE: My File\n#+OPTIONS: toc:4\n\n* First heading\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDocToContentNoPreamble(t *testing.T) {
	doc := model.Document{
		Nodes: []*model.Node{
			{ID: "0", Title: "First heading", Children: []*model.Node{}},
		},
	}

	got := docToContent(doc)
	want := "* First heading\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
