package main

import (
	"os"
	"path/filepath"
	"testing"

	"com.github.yzh44yzh/canon_d/internal/mobile"
	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	fynetest "fyne.io/fyne/v2/test"
)

type rootedApp struct {
	fyne.App
	store fyne.Storage
}

func (app rootedApp) Storage() fyne.Storage { return app.store }

type fixedStorage struct {
	fyne.Storage
	root fyne.URI
}

func (s fixedStorage) RootURI() fyne.URI { return s.root }

func testApp(root string) fyne.App {
	return rootedApp{
		App:   fynetest.NewApp(),
		store: fixedStorage{root: storage.NewFileURI(root)},
	}
}

func testSnapshot() []model.Deck {
	return []model.Deck{parser.MakeDeck("a.md", "# Card\n`answer`\n")}
}

func TestStartOpensAppPrivateHistory(t *testing.T) {
	root := t.TempDir()
	window, err := start(testApp(root), testSnapshot())
	if err != nil || window == nil {
		t.Fatalf("start = %v, %v", window, err)
	}

	if _, err := os.Stat(filepath.Join(root, "statistics")); err != nil {
		t.Fatalf("app-private statistics directory was not created: %v", err)
	}
}

func TestWindowCloseReleasesHistory(t *testing.T) {
	root := t.TempDir()
	application := testApp(root)
	window, err := start(application, testSnapshot())
	if err != nil {
		t.Fatal(err)
	}

	window.Close()
	store, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal("closing the window must release the store: ", err)
	}
	store.Close()
}

func TestStartRejectsCorruptHistory(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "statistics")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(directory, ".canon_d.csv")
	content := "deck,card_header,shows,correct_answers,incorrect_answers\n" +
		"a.md,Card,1,bad,0\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	window, err := start(testApp(root), testSnapshot())
	if err == nil || window != nil {
		t.Fatalf("start = %v, %v; want a startup error", window, err)
	}

	got, readErr := os.ReadFile(path)
	if readErr != nil || string(got) != content {
		t.Fatalf("corrupt history changed: %q, %v", got, readErr)
	}
}
