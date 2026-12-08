// Package decks exposes the Markdown sources embedded in the Android app.
package decks

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
)

// FS contains the read-only Markdown sources shipped in the application.
//
//go:embed *.md
var FS embed.FS

// LoadEmbedded parses the shipped sources in deterministic filename order.
func LoadEmbedded() ([]model.Deck, error) {
	return LoadFS(FS)
}

// LoadFS parses nonrecursive Markdown sources without changing their filenames.
func LoadFS(source fs.FS) ([]model.Deck, error) {
	entries, err := fs.ReadDir(source, ".")
	if err != nil {
		return nil, fmt.Errorf("read deck directory: %w", err)
	}

	var snapshot []model.Deck

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".md") {
			continue
		}

		content, err := fs.ReadFile(source, name)
		if err != nil {
			return nil, fmt.Errorf("read deck %s: %w", name, err)
		}

		deck := parser.MakeDeck(name, string(content))
		if len(deck.Cards) == 0 {
			return nil, fmt.Errorf("%s: deck contains no cards", name)
		}

		snapshot = append(snapshot, deck)
	}

	if len(snapshot) == 0 {
		return nil, errors.New("no Markdown decks found")
	}

	return snapshot, nil
}
