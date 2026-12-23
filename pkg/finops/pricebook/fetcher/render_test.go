package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/plantonhq/planton/pkg/finops/pricebook"
)

// TestRenderBookRoundTrips holds the refresh to rewriting only what it
// fetched: a book it owns, loaded and rendered with nothing refreshed, is
// the committed file byte for byte. Books of hand-read prices carry
// comments between entries and are never rewritten.
func TestRenderBookRoundTrips(t *testing.T) {
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, provider := range []string{"aws", "azure", "gcp"} {
		path := pricebook.Path(root, provider)
		committed, err := os.ReadFile(path)
		if err != nil {
			t.Skip("catalog source tree not present (bazel sandbox)")
		}
		book, err := pricebook.Load(root, provider)
		if err != nil {
			t.Fatal(err)
		}
		header, err := readHeader(path)
		if err != nil {
			t.Fatal(err)
		}
		if renderBook(header, book) != string(committed) {
			t.Errorf("%s: rendering the unchanged book rewrites it", provider)
		}
	}
}
