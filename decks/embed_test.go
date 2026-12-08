package decks_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	embeddeddecks "com.github.yzh44yzh/canon_d/decks"
	"com.github.yzh44yzh/canon_d/internal/history"
	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
)

var embeddedManifest = []string{
	"ai.md",
	"cli.md",
	"clickhouse.md",
	"database.md",
	"golang-channels.md",
	"golang-strings.md",
	"golang.md",
	"k8s.md",
	"network.md",
}

type unreadableDecks struct{ fs.FS }

func (unreadableDecks) ReadFile(string) ([]byte, error) {
	return nil, errors.New("source unavailable")
}

func TestLoadFSRejectsMissingOrUnusableDecks(t *testing.T) {
	tests := []struct {
		name   string
		source fs.FS
		want   string
	}{
		{
			name: "no Markdown sources",
			source: fstest.MapFS{
				"notes.txt": &fstest.MapFile{Data: []byte("not a deck")},
			},
			want: "no Markdown decks",
		},
		{
			name: "empty deck is not skipped",
			source: fstest.MapFS{
				"empty.md": &fstest.MapFile{Data: []byte("# Empty\n")},
				"good.md":  &fstest.MapFile{Data: []byte("# Card\n`answer`\n")},
			},
			want: "empty.md: deck contains no cards",
		},
		{
			name:   "read failure",
			source: unreadableDecks{FS: embeddeddecks.FS},
			want:   "ai.md: source unavailable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := embeddeddecks.LoadFS(test.source)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("LoadFS error = %v, want text %q", err, test.want)
			}
		})
	}
}

func TestEmbeddedDecksAreStrictAndPersistable(t *testing.T) {
	snapshot, err := embeddeddecks.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}

	if len(snapshot) != len(embeddedManifest) {
		t.Fatalf("loaded %d decks, want %d", len(snapshot), len(embeddedManifest))
	}

	totalCards := 0
	totalReading := 0
	identities := make(map[model.CardIdentity]model.CardStatistics)

	for i, name := range embeddedManifest {
		deck := snapshot[i]
		if deck.Header != name {
			t.Errorf("deck %d header = %q, want %q", i, deck.Header, name)
		}

		embedded, err := fs.ReadFile(embeddeddecks.FS, name)
		if err != nil {
			t.Fatal(err)
		}

		original, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(embedded, original) {
			t.Errorf("%s: embedded bytes differ from the source", name)
		}

		report := parser.Validate(string(embedded))
		if report.Warnings != 0 || report.Errors != 0 {
			t.Errorf("%s: validation = %+v", name, report)
		}

		if report.Cards != len(deck.Cards) || len(deck.Cards) == 0 {
			t.Errorf("%s: parsed cards = %d, validation = %d",
				name, len(deck.Cards), report.Cards)
		}

		totalCards += report.Cards
		totalReading += report.ReadingCards

		for _, card := range deck.Cards {
			id := model.CardIdentity{Deck: deck.Header, Header: card.Header.Show()}
			identities[id] = model.CardStatistics{Shows: 1}
		}
	}

	// Inventory assertions belong to this test, not production loading assumptions.
	if totalCards != 138 || totalReading != 0 {
		t.Errorf("inventory = %d cards and %d reading cards, want 138 and 0",
			totalCards, totalReading)
	}

	if len(identities) != totalCards {
		t.Fatalf("persistable identities = %d, want %d", len(identities), totalCards)
	}

	store, err := history.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Save(identities); err != nil {
		t.Fatalf("save embedded card identities: %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
}
