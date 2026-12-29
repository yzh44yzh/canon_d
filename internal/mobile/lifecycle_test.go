package mobile_test

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"com.github.yzh44yzh/canon_d/internal/mobile"
	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"com.github.yzh44yzh/canon_d/internal/session"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	fynetest "fyne.io/fyne/v2/test"
	"github.com/google/go-cmp/cmp"
)

type recordingLifecycle struct {
	stopped    func()
	background func()
	foreground func()
}

func (l *recordingLifecycle) SetOnEnteredForeground(f func()) { l.foreground = f }
func (l *recordingLifecycle) SetOnExitedForeground(f func())  { l.background = f }
func (*recordingLifecycle) SetOnStarted(func())               {}
func (l *recordingLifecycle) SetOnStopped(f func())           { l.stopped = f }

type lifecycleApp struct {
	fyne.App
	lifecycle *recordingLifecycle
}

func (app *lifecycleApp) Lifecycle() fyne.Lifecycle { return app.lifecycle }

func TestBackgroundSaveFailureIsVisibleOnForeground(t *testing.T) {
	lifecycle := &recordingLifecycle{}
	application := &lifecycleApp{
		App: fynetest.NewApp(), lifecycle: lifecycle,
	}

	calls := 0
	var saved model.CardStatistics
	save := func(s *session.Session) error {
		calls++
		id := model.CardIdentity{Deck: "a.md", Header: "Card"}
		saved = s.Statistics()[id]

		return errors.New("disk unavailable")
	}
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\nFirst `one`, then `two`.\n"),
	}
	window, err := mobile.NewWindow(application, snapshot, save)
	if err != nil {
		t.Fatal(err)
	}

	window.Resize(fyne.NewSize(360, 640))
	window.Show()
	startFirstDeck(window)
	entry := findEntry(window.Content(), "Type exact answer")
	entry.SetText("one")
	fynetest.Tap(findButton(window.Content(), "Submit"))

	lifecycle.background()
	if calls != 1 {
		t.Fatalf("background save calls = %d, want 1", calls)
	}

	want := model.CardStatistics{Shows: 1, CorrectAnswers: 1}
	if diff := cmp.Diff(want, saved); diff != "" {
		t.Fatalf("background checkpoint (-want +got):\n%s", diff)
	}

	lifecycle.stopped()
	lifecycle.foreground()
	content := window.Content()
	if !hasLabelContaining(content, "Save failed: disk unavailable") {
		t.Fatal("a background save failure must be visible on foreground")
	}

	if findLabel(content, "Answer 1/2") == nil {
		t.Fatal("resume must not advance the answer")
	}

	action := findButton(content, "Continue")
	if action == nil || !action.Disabled() || findEntry(content, "Type exact answer") != nil {
		t.Fatal("a failed practice must keep feedback visible and Continue disabled")
	}

	lifecycle.background()
	fynetest.Tap(findButton(content, "Continue"))
	if calls != 1 {
		t.Fatalf("failed checkpoint was retried: %d calls", calls)
	}
}

func TestBackgroundCheckpointsAtPracticeStages(t *testing.T) {
	tests := []struct {
		name, source, header string
		act                  func(fyne.Window)
		want                 model.CardStatistics
	}{
		{
			name: "answering", source: "# Card\nFirst `one`, then `two`.\n",
			header: "Card",
			act:    func(fyne.Window) {},
			want:   model.CardStatistics{Shows: 1},
		},
		{
			name: "feedback", source: "# Card\nFirst `one`, then `two`.\n",
			header: "Card",
			act: func(w fyne.Window) {
				entry := findEntry(w.Content(), "Type exact answer")
				entry.SetText("one")
				fynetest.Tap(findButton(w.Content(), "Submit"))
			},
			want: model.CardStatistics{Shows: 1, CorrectAnswers: 1},
		},
		{
			name: "reading", source: "# Read\nRead this.\n", header: "Read",
			act:  func(fyne.Window) {},
			want: model.CardStatistics{Shows: 1},
		},
		{
			name: "summary", source: "# Card\n`answer`\n", header: "Card",
			act: func(w fyne.Window) {
				entry := findEntry(w.Content(), "Type exact answer")
				entry.SetText("answer")
				fynetest.Tap(findButton(w.Content(), "Submit"))
				fynetest.Tap(findButton(w.Content(), "Continue"))
			},
			want: model.CardStatistics{Shows: 1, CorrectAnswers: 1},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			storageApplication := storageApp{
				storage: fixedStorage{root: storage.NewFileURI(root)},
			}
			store, err := mobile.OpenHistory(storageApplication)
			if err != nil {
				t.Fatal(err)
			}

			lifecycle := &recordingLifecycle{}
			application := &lifecycleApp{
				App: fynetest.NewApp(), lifecycle: lifecycle,
			}
			window, err := mobile.NewWindowWithHistory(application, []model.Deck{
				parser.MakeDeck("a.md", test.source),
			}, store)
			if err != nil {
				t.Fatal(err)
			}

			window.Resize(fyne.NewSize(360, 640))
			window.Show()
			startFirstDeck(window)
			test.act(window)

			lifecycle.background()
			lifecycle.stopped()
			for i := 0; i < 3; i++ {
				lifecycle.foreground()
			}
			window.Close()

			reopened, err := mobile.OpenHistory(storageApplication)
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

func TestProcessDeathStartsFreshFromSavedTotals(t *testing.T) {
	root := t.TempDir()
	storageApplication := storageApp{
		storage: fixedStorage{root: storage.NewFileURI(root)},
	}
	store, err := mobile.OpenHistory(storageApplication)
	if err != nil {
		t.Fatal(err)
	}

	lifecycle := &recordingLifecycle{}
	application := &lifecycleApp{
		App: fynetest.NewApp(), lifecycle: lifecycle,
	}
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\nFirst `one`, then `two`.\n"),
	}
	window, err := mobile.NewWindowWithHistory(application, snapshot, store)
	if err != nil {
		t.Fatal(err)
	}

	window.Resize(fyne.NewSize(360, 640))
	window.Show()
	startFirstDeck(window)
	entry := findEntry(window.Content(), "Type exact answer")
	entry.SetText("one")
	fynetest.Tap(findButton(window.Content(), "Submit"))
	lifecycle.background()

	// Emulate process death by dropping the old store without closing the window. The OS, not
	// this app, releases its lock on death; that release is not claimed here.
	store.Close()

	freshStore, err := mobile.OpenHistory(storageApplication)
	if err != nil {
		t.Fatal(err)
	}
	defer freshStore.Close()

	freshApp := &lifecycleApp{
		App: fynetest.NewApp(), lifecycle: &recordingLifecycle{},
	}
	freshWindow, err := mobile.NewWindowWithHistory(
		freshApp, snapshot, freshStore,
	)
	if err != nil {
		t.Fatal(err)
	}

	if findLabel(freshWindow.Content(), "Select Decks") == nil {
		t.Fatal("a fresh process must not restore the in-progress card")
	}

	id := model.CardIdentity{Deck: "a.md", Header: "Card"}
	want := model.CardStatistics{Shows: 1, CorrectAnswers: 1}
	if diff := cmp.Diff(want, freshStore.InitialStatistics()[id]); diff != "" {
		t.Errorf("saved totals after process death (-want +got):\n%s", diff)
	}
}

func TestConcurrentLifecycleCheckpointsSerializeSaves(t *testing.T) {
	lifecycle := &recordingLifecycle{}
	application := &lifecycleApp{
		App: fynetest.NewApp(), lifecycle: lifecycle,
	}

	id := model.CardIdentity{Deck: "a.md", Header: "Card"}
	var saved []model.CardStatistics
	save := func(s *session.Session) error {
		saved = append(saved, s.Statistics()[id])

		return nil
	}
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\nFirst `one`, then `two`.\n"),
	}
	window, err := mobile.NewWindow(application, snapshot, save)
	if err != nil {
		t.Fatal(err)
	}

	window.Resize(fyne.NewSize(360, 640))
	window.Show()
	startFirstDeck(window)
	entry := findEntry(window.Content(), "Type exact answer")
	entry.SetText("one")
	fynetest.Tap(findButton(window.Content(), "Submit"))

	var group sync.WaitGroup
	for _, callback := range []func(){lifecycle.background, lifecycle.stopped} {
		group.Add(1)
		go func(f func()) {
			defer group.Done()
			f()
		}(callback)
	}
	group.Wait()

	want := model.CardStatistics{Shows: 1, CorrectAnswers: 1}
	for i, total := range saved {
		if diff := cmp.Diff(want, total); diff != "" {
			t.Errorf("checkpoint %d (-want +got):\n%s", i, diff)
		}
	}

	fynetest.Tap(findButton(window.Content(), "Continue"))
	findEntry(window.Content(), "Type exact answer").SetText("two")
	fynetest.Tap(findButton(window.Content(), "Submit"))
	fynetest.Tap(findButton(window.Content(), "Continue"))
	fynetest.Tap(findButton(window.Content(), "New Session"))
	afterReset := len(saved)
	lifecycle.background()
	lifecycle.stopped()
	if len(saved) != afterReset {
		t.Fatal("lifecycle callbacks must not checkpoint on deck selection")
	}
}

func TestNoBlockingLifecycleCalls(t *testing.T) {
	for _, path := range []string{
		"window.go", "history.go", "../../cmd/android/main.go",
	} {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		for _, forbidden := range []string{
			"DoAndWait", "SetOnEnteredBackground", "go func(",
		} {
			if strings.Contains(string(content), forbidden) {
				t.Errorf("%s must not use %s", path, forbidden)
			}
		}
	}
}

func TestLifecycleCallbacksCheckpointSynchronously(t *testing.T) {
	root := t.TempDir()
	storageApplication := storageApp{
		storage: fixedStorage{root: storage.NewFileURI(root)},
	}
	store, err := mobile.OpenHistory(storageApplication)
	if err != nil {
		t.Fatal(err)
	}

	lifecycle := &recordingLifecycle{}
	application := &lifecycleApp{
		App: fynetest.NewApp(), lifecycle: lifecycle,
	}
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\nFirst `one`, then `two`.\n"),
	}
	window, err := mobile.NewWindowWithHistory(application, snapshot, store)
	if err != nil {
		t.Fatal(err)
	}

	window.Resize(fyne.NewSize(360, 640))
	window.Show()

	if lifecycle.background == nil || lifecycle.stopped == nil ||
		lifecycle.foreground == nil {
		t.Fatal("background, stop, and foreground callbacks must be registered")
	}

	startFirstDeck(window)
	entry := findEntry(window.Content(), "Type exact answer")
	entry.SetText("one")
	fynetest.Tap(findButton(window.Content(), "Submit"))

	path := historyPath(root)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("submission must not checkpoint")
	}

	lifecycle.background()
	afterBackground, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(afterBackground), "a.md,Card,1,1,0\n") {
		t.Fatalf("background checkpoint did not save the partial answer:\n%s",
			afterBackground)
	}

	lifecycle.stopped()
	afterStopped, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if diff := cmp.Diff(string(afterBackground), string(afterStopped)); diff != "" {
		t.Errorf("secondary checkpoint changed history (-first +second):\n%s", diff)
	}

	lifecycle.foreground()
	afterForeground, err := os.ReadFile(path)
	if err != nil || string(afterBackground) != string(afterForeground) {
		t.Fatal("foreground must not checkpoint or reset practice")
	}

	content := window.Content()
	if findLabel(content, "Answer 1/2") == nil {
		t.Fatal("foreground must resume the same answer position")
	}

	if findEntry(content, "Type exact answer") != nil || findLabel(content, "Correct") == nil {
		t.Fatal("foreground must preserve the feedback state")
	}
}
