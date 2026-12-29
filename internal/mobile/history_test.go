package mobile_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"com.github.yzh44yzh/canon_d/internal/history"
	"com.github.yzh44yzh/canon_d/internal/mobile"
	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"com.github.yzh44yzh/canon_d/internal/session"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/google/go-cmp/cmp"
)

type storageApp struct{ storage fyne.Storage }

func (app storageApp) Storage() fyne.Storage { return app.storage }

type fixedStorage struct {
	fyne.Storage
	root fyne.URI
}

func (s fixedStorage) RootURI() fyne.URI { return s.root }

type nonFileURI struct{ fyne.URI }

func (nonFileURI) Scheme() string { return "content" }

func (nonFileURI) String() string { return "content://statistics" }

func testWindowWithHistory(
	t *testing.T, snapshot []model.Deck, store *history.Store,
) fyne.Window {
	t.Helper()

	application := fynetest.NewApp()
	t.Cleanup(application.Quit)

	window, err := mobile.NewWindowWithHistory(application, snapshot, store)
	if err != nil {
		t.Fatal(err)
	}

	window.Resize(fyne.NewSize(360, 640))
	window.Show()

	return window
}

func historyPath(root string) string {
	return filepath.Join(root, "statistics", ".canon_d.csv")
}

func TestHistorySurvivesRestartsWithoutDoubleCounting(t *testing.T) {
	root := t.TempDir()
	application := storageApp{
		storage: fixedStorage{root: storage.NewFileURI(root)},
	}
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\nAnswer `right`.\n"),
	}

	firstStore, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal(err)
	}

	firstWindow := testWindowWithHistory(t, snapshot, firstStore)
	startFirstDeck(firstWindow)
	entry := findEntry(firstWindow.Content(), "Type exact answer")
	entry.SetText("wrong")
	fynetest.Tap(findButton(firstWindow.Content(), "Submit"))
	fynetest.Tap(findButton(firstWindow.Content(), "Continue"))

	path := historyPath(root)
	afterRound, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	firstWindow.Close()
	afterClose, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(afterRound, afterClose) {
		t.Fatal("Closing must not rewrite an unchanged completed checkpoint")
	}

	secondStore, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal("Closing must release the history lock: ", err)
	}

	id := model.CardIdentity{Deck: "a.md", Header: "Card"}
	wantFirst := model.CardStatistics{Shows: 1, IncorrectAnswers: 1}
	if diff := cmp.Diff(wantFirst, secondStore.InitialStatistics()[id]); diff != "" {
		t.Errorf("first restart totals (-want +got):\n%s", diff)
	}

	secondWindow := testWindowWithHistory(t, snapshot, secondStore)
	startFirstDeck(secondWindow)
	entry = findEntry(secondWindow.Content(), "Type exact answer")
	entry.SetText("right")
	fynetest.Tap(findButton(secondWindow.Content(), "Submit"))
	fynetest.Tap(findButton(secondWindow.Content(), "Continue"))
	secondWindow.Close()

	thirdStore, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal(err)
	}
	defer thirdStore.Close()

	wantFinal := model.CardStatistics{Shows: 2, CorrectAnswers: 1, IncorrectAnswers: 1}
	if diff := cmp.Diff(wantFinal, thirdStore.InitialStatistics()[id]); diff != "" {
		t.Errorf("final restart totals (-want +got):\n%s", diff)
	}
}

func TestNewSessionPreservesCompletedAndPartialResults(t *testing.T) {
	root := t.TempDir()
	application := storageApp{
		storage: fixedStorage{root: storage.NewFileURI(root)},
	}
	store, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal(err)
	}

	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\nAnswer `one`.\n"),
	}
	window := testWindowWithHistory(t, snapshot, store)
	startFirstDeck(window)
	entry := findEntry(window.Content(), "Type exact answer")
	if findButton(window.Content(), "New Session") != nil {
		t.Fatal("New Session must be absent during answer entry")
	}

	entry.SetText("one")
	fynetest.Tap(findButton(window.Content(), "Submit"))

	path := historyPath(root)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("submission must not save")
	}

	if findButton(window.Content(), "New Session") != nil {
		t.Fatal("New Session must be absent during feedback")
	}

	fynetest.Tap(findButton(window.Content(), "Continue"))
	fynetest.Tap(findButton(window.Content(), "New Session"))
	if findLabel(window.Content(), "Select Decks") == nil {
		t.Fatal("New Session must return to deck selection")
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatal("missing completed round checkpoint", err)
	}

	startFirstDeck(window)
	entry = findEntry(window.Content(), "Type exact answer")
	if entry == nil || entry.Text != "" {
		t.Fatal("new practice must start with an empty answer")
	}

	entry.SetText("wrong")
	fynetest.Tap(findButton(window.Content(), "Submit"))
	window.Close()

	reopened, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	id := model.CardIdentity{Deck: "a.md", Header: "Card"}
	want := model.CardStatistics{Shows: 2, CorrectAnswers: 1, IncorrectAnswers: 1}
	if diff := cmp.Diff(want, reopened.InitialStatistics()[id]); diff != "" {
		t.Errorf("partial checkpoint (-want +got):\n%s", diff)
	}
}

func hasLabelContaining(root fyne.CanvasObject, text string) bool {
	found := false

	walkObjects(root, func(object fyne.CanvasObject) {
		label, ok := object.(*widget.Label)
		if ok && strings.Contains(label.Text, text) {
			found = true
		}
	})

	return found
}

func TestInjectedSaveFailurePreservesPreviousHistory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".canon_d.csv")
	original := "deck,card_header,shows,correct_answers,incorrect_answers\n" +
		"old.md,Old,2,1,0\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	calls := 0
	save := func(*session.Session) error {
		calls++

		return errors.New("disk unavailable")
	}
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\n`answer`\n"),
	}
	window := testWindowWithSave(t, snapshot, save)
	startFirstDeck(window)
	entry := findEntry(window.Content(), "Type exact answer")
	entry.SetText("answer")
	fynetest.Tap(findButton(window.Content(), "Submit"))
	fynetest.Tap(findButton(window.Content(), "Continue"))

	if !hasLabelContaining(window.Content(), "Save failed: disk unavailable") {
		t.Fatal("injected save error must be visible")
	}

	if calls != 1 {
		t.Fatalf("save calls = %d, want 1", calls)
	}

	got, err := os.ReadFile(path)
	if err != nil || string(got) != original {
		t.Fatalf("failed save changed history: %q, %v", got, err)
	}

	matches, err := filepath.Glob(filepath.Join(dir, ".canon_d-*.tmp"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("temporary files: %v, %v", matches, err)
	}

	fynetest.Tap(findButton(window.Content(), "New Session"))
	if calls != 1 || !hasLabelContaining(window.Content(), "Save failed:") {
		t.Fatal("a sticky failure must not retry the save or claim success")
	}
}

func TestSaveFailureIsVisibleAndSticky(t *testing.T) {
	root := t.TempDir()
	application := storageApp{
		storage: fixedStorage{root: storage.NewFileURI(root)},
	}
	store, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal(err)
	}

	// A valid practice card with an unpersistable full header.
	snapshot := []model.Deck{
		parser.MakeDeck("bad.md", "# \n`answer`\n"),
	}
	window := testWindowWithHistory(t, snapshot, store)
	startFirstDeck(window)
	entry := findEntry(window.Content(), "Type exact answer")
	entry.SetText("answer")
	fynetest.Tap(findButton(window.Content(), "Submit"))
	fynetest.Tap(findButton(window.Content(), "Continue"))

	content := window.Content()
	if !hasLabelContaining(content, "Save failed:") ||
		!hasLabelContaining(content, "invalid card_header") {
		t.Fatal("a rejected checkpoint must be visible in plain text")
	}

	if repeat := findButton(content, "Repeat missed"); repeat == nil || !repeat.Disabled() {
		t.Fatal("a failed practice must not offer retry")
	}

	fynetest.Tap(findButton(content, "Repeat missed"))
	if window.Content() != content {
		t.Fatal("a failed practice must reject further transitions")
	}

	path := historyPath(root)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("a rejected first save must not create history")
	}

	fynetest.Tap(findButton(content, "New Session"))
	content = window.Content()
	if !hasLabelContaining(content, "Save failed:") {
		t.Fatal("New Session after a save failure must keep the error visible")
	}

	if repeat := findButton(content, "Repeat missed"); repeat == nil || !repeat.Disabled() {
		t.Fatal("New Session must not clear the sticky failure")
	}

	window.Close()
	reopened, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal("Closing must release the store after a failed save: ", err)
	}
	reopened.Close()
}

func TestReadingAndRetryTotalsRestoreAfterRestart(t *testing.T) {
	tests := []struct {
		name, source, header string
		answers              []string
		want                 model.CardStatistics
	}{
		{
			name: "reading", source: "# Read\nRead this.\n", header: "Read",
			want: model.CardStatistics{Shows: 1, CorrectAnswers: 1},
		},
		{
			name: "retry", source: "# Retry\nAnswer `right`.\n", header: "Retry",
			answers: []string{"wrong", "right"},
			want: model.CardStatistics{
				Shows: 2, CorrectAnswers: 1, IncorrectAnswers: 1,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			application := storageApp{
				storage: fixedStorage{root: storage.NewFileURI(root)},
			}
			store, err := mobile.OpenHistory(application)
			if err != nil {
				t.Fatal(err)
			}

			window := testWindowWithHistory(t, []model.Deck{
				parser.MakeDeck("a.md", test.source),
			}, store)
			startFirstDeck(window)

			if len(test.answers) == 0 {
				fynetest.Tap(findButton(window.Content(), "Continue"))
			} else {
				for i, answer := range test.answers {
					if i == 1 {
						repeat := findButton(
							window.Content(), "Repeat missed",
						)
						fynetest.Tap(repeat)
					}

					entry := findEntry(window.Content(), "Type exact answer")
					entry.SetText(answer)
					fynetest.Tap(findButton(window.Content(), "Submit"))
					fynetest.Tap(findButton(window.Content(), "Continue"))
				}
			}

			window.Close()
			reopened, err := mobile.OpenHistory(application)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()

			id := model.CardIdentity{Deck: "a.md", Header: test.header}
			want := map[model.CardIdentity]model.CardStatistics{id: test.want}
			if diff := cmp.Diff(want, reopened.InitialStatistics()); diff != "" {
				t.Errorf("restored totals (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCloseErrorHasItsOwnVisiblePolicy(t *testing.T) {
	root := t.TempDir()
	application := storageApp{
		storage: fixedStorage{root: storage.NewFileURI(root)},
	}
	store, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	window := testWindowWithHistory(t, []model.Deck{
		parser.MakeDeck("a.md", "# Card\n`answer`\n"),
	}, store)
	window.Close()

	content := window.Content()
	if !hasLabelContaining(content, "Could not close statistics:") {
		t.Fatal("a close failure must be visible")
	}

	if hasLabelContaining(content, "Save failed:") {
		t.Fatal("a close failure must not be mislabeled as a save failure")
	}
}

func TestOpenHistoryUsesAppPrivateDirectory(t *testing.T) {
	root := t.TempDir()
	application := storageApp{
		storage: fixedStorage{root: storage.NewFileURI(root)},
	}
	store, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal(err)
	}

	id := model.CardIdentity{Deck: "a.md", Header: "Parent / Child"}
	want := map[model.CardIdentity]model.CardStatistics{
		id: {Shows: 2, CorrectAnswers: 1, IncorrectAnswers: 1},
	}
	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(root, "statistics", ".canon_d.csv")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("app-private history was not created: %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, ".canon_d.csv")); !os.IsNotExist(err) {
		t.Fatal("history must live in its own app-private child directory")
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := mobile.OpenHistory(application)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	if diff := cmp.Diff(want, reopened.InitialStatistics()); diff != "" {
		t.Fatalf("statistics after restart (-want +got):\n%s", diff)
	}
}

func TestOpenHistoryRejectsNonFileRoot(t *testing.T) {
	application := storageApp{storage: fixedStorage{root: nonFileURI{}}}
	store, err := mobile.OpenHistory(application)
	if err == nil || store != nil || !strings.Contains(err.Error(), "file URI") {
		t.Fatalf("OpenHistory = %v, %v; want a file URI error", store, err)
	}
}

func TestOpenHistoryPreservesInvalidStatistics(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "statistics")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(directory, ".canon_d.csv")
	content := "deck,card_header,shows,correct_answers,incorrect_answers\n" +
		"a.md,Card,1,not-a-number,0\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	application := storageApp{
		storage: fixedStorage{root: storage.NewFileURI(root)},
	}
	store, err := mobile.OpenHistory(application)
	if err == nil {
		store.Close()
		t.Fatal("invalid statistics must prevent practice")
	}

	got, err := os.ReadFile(path)
	if err != nil || string(got) != content {
		t.Fatalf("invalid history changed: %q, %v", got, err)
	}

	if _, err := mobile.OpenHistory(application); err == nil {
		t.Fatal("a failed startup must release its lock")
	}
}
