package mobile_test

import (
	"testing"

	"com.github.yzh44yzh/canon_d/internal/mobile"
	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"com.github.yzh44yzh/canon_d/internal/practice"
	"com.github.yzh44yzh/canon_d/internal/session"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/google/go-cmp/cmp"
)

func walkObjects(object fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	if object == nil {
		return
	}

	visit(object)

	switch object := object.(type) {
	case *fyne.Container:
		for _, child := range object.Objects {
			walkObjects(child, visit)
		}
	case *container.Scroll:
		walkObjects(object.Content, visit)
	}
}

func findWidget[T fyne.CanvasObject](
	root fyne.CanvasObject, match func(T) bool,
) T {
	var result T

	walkObjects(root, func(object fyne.CanvasObject) {
		candidate, ok := object.(T)
		if ok && match(candidate) {
			result = candidate
		}
	})

	return result
}

func findButton(root fyne.CanvasObject, text string) *widget.Button {
	return findWidget(root, func(button *widget.Button) bool {
		return button.Text == text
	})
}

func findLabel(root fyne.CanvasObject, text string) *widget.Label {
	return findWidget(root, func(label *widget.Label) bool {
		return label.Text == text
	})
}

func findEntry(root fyne.CanvasObject, placeholder string) *widget.Entry {
	return findWidget(root, func(entry *widget.Entry) bool {
		return entry.PlaceHolder == placeholder
	})
}

func allChecks(root fyne.CanvasObject) []*widget.Check {
	var result []*widget.Check

	walkObjects(root, func(object fyne.CanvasObject) {
		if check, ok := object.(*widget.Check); ok {
			result = append(result, check)
		}
	})

	return result
}

func testWindow(t *testing.T, snapshot []model.Deck) fyne.Window {
	t.Helper()

	return testWindowWithSave(t, snapshot, nil)
}

func testWindowWithSave(
	t *testing.T, snapshot []model.Deck, save practice.SaveFunc,
) fyne.Window {
	t.Helper()

	application := fynetest.NewApp()
	t.Cleanup(application.Quit)

	window, err := mobile.NewWindow(application, snapshot, save)
	if err != nil {
		t.Fatal(err)
	}

	window.Resize(fyne.NewSize(360, 640))
	window.Show()

	return window
}

func recordStatistics(
	saved *[]map[model.CardIdentity]model.CardStatistics,
) practice.SaveFunc {
	return func(s *session.Session) error {
		*saved = append(*saved, s.Statistics())

		return nil
	}
}

func startFirstDeck(window fyne.Window) {
	allChecks(window.Content())[0].SetChecked(true)
	fynetest.Tap(findButton(window.Content(), "Start Practice"))
}

func TestSelectionRequiresPositiveLimit(t *testing.T) {
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# A\nAnswer `secret`.\n"),
	}

	for _, invalid := range []string{"0", "-1", "not a number"} {
		t.Run(invalid, func(t *testing.T) {
			window := testWindow(t, snapshot)
			content := window.Content()
			allChecks(content)[0].SetChecked(true)
			limit := findEntry(content, "Card limit")
			limit.SetText(invalid)
			fynetest.Tap(findButton(content, "Start Practice"))

			if window.Content() != content {
				t.Fatal("an invalid limit must leave deck selection visible")
			}

			message := "Card limit must be a positive integer"
			if findLabel(content, message) == nil {
				t.Fatalf("missing visible limit error %q", message)
			}

			limit.SetText("99")
			fynetest.Tap(findButton(window.Content(), "Start Practice"))
			if findLabel(window.Content(), "a.md · Card 1/1") == nil {
				t.Fatal("an oversized positive limit must use all selected " +
					"occurrences")
			}
		})
	}
}

func TestNewWindowRejectsUnusableSnapshot(t *testing.T) {
	empty := parser.MakeDeck("empty.md", "# Empty\n")
	usable := parser.MakeDeck("usable.md", "# Card\n`answer`\n")

	for _, snapshot := range [][]model.Deck{nil, {empty}, {empty, usable}} {
		application := fynetest.NewApp()
		window, err := mobile.NewWindow(application, snapshot, nil)
		application.Quit()

		if err == nil || window != nil {
			t.Errorf("NewWindow(%d decks) = %v, %v; want nil, startup error",
				len(snapshot), window, err)
		}
	}
}

func TestDeckSelectionStartsPractice(t *testing.T) {
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# A\nAnswer is `secret`.\n"),
		parser.MakeDeck("b.md", "# B\nReading card.\n"),
	}
	window := testWindow(t, snapshot)
	content := window.Content()
	checks := allChecks(content)

	if len(checks) != 2 {
		t.Fatalf("deck checkboxes = %d, want 2", len(checks))
	}

	for i, want := range []string{"a.md — 1 cards", "b.md — 1 cards"} {
		if checks[i].Text != want || checks[i].Checked {
			t.Errorf("checkbox %d = %q, checked %t; want %q, unchecked",
				i, checks[i].Text, checks[i].Checked, want)
		}
	}

	if findLabel(content, "Selected decks: 0") == nil {
		t.Fatal("selection must start with a zero selected-deck count")
	}

	start := findButton(content, "Start Practice")
	if start == nil || !start.Disabled() {
		t.Fatal("Start Practice must be present and disabled without a selection")
	}

	fynetest.Tap(start)
	if window.Content() != content {
		t.Fatal("disabled Start Practice must leave selection visible")
	}

	checks[0].SetChecked(true)
	if findLabel(window.Content(), "Selected decks: 1") == nil {
		t.Fatal("selection count did not update")
	}

	if start.Disabled() {
		t.Fatal("Start Practice must enable after selecting a deck")
	}

	limit := findEntry(window.Content(), "Card limit")
	if limit == nil {
		t.Fatal("missing global card limit")
	}

	limit.SetText("1")
	fynetest.Tap(start)
	content = window.Content()

	if findLabel(content, "a.md · Card 1/1") == nil {
		t.Fatal("practice must show the source deck and combined-round progress")
	}

	if findLabel(content, "A") == nil {
		t.Fatal("practice must show the hierarchical card heading")
	}

	body := findLabel(content, "Answer is [1: ???].\n\n")
	if body == nil {
		walkObjects(content, func(object fyne.CanvasObject) {
			if label, ok := object.(*widget.Label); ok {
				t.Logf("label: %q", label.Text)
			}
		})
		t.Fatal("practice must preserve source text and hide the answer")
	}

	if len(snapshot[0].Cards) != 1 || snapshot[0].Header != "a.md" {
		t.Fatal("starting practice mutated the source snapshot")
	}
}

func TestAnswerSubmissionFeedbackAndRoundCompletion(t *testing.T) {
	var saved []map[model.CardIdentity]model.CardStatistics
	save := recordStatistics(&saved)
	snapshot := []model.Deck{
		parser.MakeDeck("pair.md", "# Pair\nStart `one` then `two words`.\n"),
	}
	window := testWindowWithSave(t, snapshot, save)
	startFirstDeck(window)

	entry := findEntry(window.Content(), "Type exact answer")
	submit := findButton(window.Content(), "Submit")
	if entry == nil || submit == nil || entry.Disabled() {
		t.Fatal("a question card needs an enabled exact-answer entry and Submit")
	}

	if window.Canvas().Focused() != entry {
		t.Fatal("practice must focus the answer entry for the soft keyboard")
	}

	entry.SetText(" one ")
	fynetest.Tap(submit)
	content := window.Content()

	if findLabel(content, "Answer 1/2") == nil || findButton(content, "Continue") == nil {
		t.Fatal("Submit must reveal feedback without acknowledging or advancing")
	}

	if findLabel(content, "Correct") == nil {
		t.Fatal("outer whitespace must trim and feedback must explicitly say Correct")
	}

	if findLabel(content, "Start one then [2: ???].\n\n") == nil {
		t.Fatal("feedback must reveal only answers already submitted in source order")
	}

	entry = findEntry(content, "Type exact answer")
	if entry == nil || !entry.Disabled() {
		t.Fatal("typing must be disabled while feedback awaits Continue")
	}

	fynetest.Tap(findButton(content, "Continue"))
	content = window.Content()
	entry = findEntry(content, "Type exact answer")
	if findLabel(content, "Answer 2/2") == nil || entry == nil || entry.Text != "" {
		t.Fatal("Continue must expose exactly one fresh answer")
	}

	if window.Canvas().Focused() != entry {
		t.Fatal("Continue must restore answer focus for the next answer")
	}

	entry.SetText("two  words")
	fynetest.Tap(findButton(content, "Submit"))
	content = window.Content()

	expected := "Incorrect — expected answer: two words"
	if findLabel(content, expected) == nil {
		t.Fatal("internal whitespace must differ and feedback must show " +
			"the expected answer")
	}

	if findLabel(content, "Start one then two words.\n\n") == nil {
		t.Fatal("incorrect feedback must reveal the expected answer in the card")
	}

	fynetest.Tap(findButton(content, "Continue"))
	content = window.Content()

	for _, text := range []string{"Round complete", "Cards: 1", "Missed cards: 1"} {
		if findLabel(content, text) == nil {
			t.Errorf("missing round summary label %q", text)
		}
	}

	if repeat := findButton(content, "Repeat missed"); repeat == nil || repeat.Disabled() {
		t.Fatal("a missed occurrence must offer Repeat missed")
	}

	if len(saved) != 1 {
		t.Fatalf("round checkpoints = %d, want 1", len(saved))
	}

	id := model.CardIdentity{Deck: "pair.md", Header: "Pair"}
	want := map[model.CardIdentity]model.CardStatistics{
		id: {Shows: 1, CorrectAnswers: 1, IncorrectAnswers: 1},
	}
	if diff := cmp.Diff(want[id], saved[0][id]); diff != "" {
		t.Errorf("round statistics (-want +got):\n%s", diff)
	}
}

func TestReadingCardsAdvanceOnceAndRecordOneShowEach(t *testing.T) {
	var saved []map[model.CardIdentity]model.CardStatistics
	save := recordStatistics(&saved)
	snapshot := []model.Deck{
		parser.MakeDeck("reading.md", "# First\nRead first.\n# Second\nRead second.\n"),
	}
	window := testWindowWithSave(t, snapshot, save)
	startFirstDeck(window)
	content := window.Content()

	first := "First"
	second := "Second"
	if findLabel(content, first) == nil {
		first, second = second, first
	}

	if findLabel(content, first) == nil || findLabel(content, "Reading card") == nil {
		t.Fatal("reading cards need explicit reading status")
	}

	if entry := findEntry(content, "Type exact answer"); entry != nil {
		t.Fatal("reading cards must not offer answer input")
	}

	window.Resize(fyne.NewSize(400, 700))
	fynetest.Tap(findButton(window.Content(), "Continue"))
	content = window.Content()

	if findLabel(content, second) == nil || findLabel(content, "reading.md · Card 2/2") == nil {
		t.Fatal("one Continue must advance exactly one reading card")
	}

	if entry := findEntry(content, "Type exact answer"); entry != nil {
		t.Fatal("the next reading card must not offer answer input")
	}

	fynetest.Tap(findButton(content, "Continue"))
	content = window.Content()

	if findLabel(content, "Missed cards: 0") == nil {
		t.Fatal("completed readings must not become missed cards")
	}

	if repeat := findButton(content, "Repeat missed"); repeat == nil || !repeat.Disabled() {
		t.Fatal("a round without misses must not offer an enabled retry")
	}

	if len(saved) != 1 {
		t.Fatalf("round checkpoints = %d, want 1", len(saved))
	}

	for _, header := range []string{"First", "Second"} {
		id := model.CardIdentity{Deck: "reading.md", Header: header}
		want := model.CardStatistics{Shows: 1, CorrectAnswers: 1}
		if diff := cmp.Diff(want, saved[0][id]); diff != "" {
			t.Errorf("%s statistics (-want +got):\n%s", header, diff)
		}
	}
}

func TestSummaryQuitCheckpointsWithoutReset(t *testing.T) {
	var saved []map[model.CardIdentity]model.CardStatistics
	save := recordStatistics(&saved)
	snapshot := []model.Deck{
		parser.MakeDeck("reading.md", "# Reading\nRead once.\n"),
	}
	window := testWindowWithSave(t, snapshot, save)
	startFirstDeck(window)
	fynetest.Tap(findButton(window.Content(), "Continue"))

	if len(saved) != 1 {
		t.Fatalf("round checkpoints = %d, want 1", len(saved))
	}

	quit := findButton(window.Content(), "Quit")
	if quit == nil {
		t.Fatal("completed rounds need a Quit action")
	}

	fynetest.Tap(quit)
	if len(saved) != 2 {
		t.Fatalf("Quit checkpoints = %d, want 2", len(saved))
	}

	if findLabel(window.Content(), "Round complete") == nil {
		t.Fatal("Quit must not replace or reset the completed practice")
	}
}

func TestRepeatMissedStartsFreshRoundWithoutCheckpoint(t *testing.T) {
	var saved []map[model.CardIdentity]model.CardStatistics
	save := recordStatistics(&saved)
	snapshot := []model.Deck{
		parser.MakeDeck("retry.md", "# Retry\nAnswer `right`.\n"),
	}
	window := testWindowWithSave(t, snapshot, save)
	startFirstDeck(window)

	entry := findEntry(window.Content(), "Type exact answer")
	entry.SetText("wrong")
	fynetest.Tap(findButton(window.Content(), "Submit"))
	fynetest.Tap(findButton(window.Content(), "Continue"))

	if len(saved) != 1 {
		t.Fatalf("initial round checkpoints = %d, want 1", len(saved))
	}

	fynetest.Tap(findButton(window.Content(), "Repeat missed"))
	content := window.Content()
	entry = findEntry(content, "Type exact answer")

	if findLabel(content, "Answer [1: ???].\n\n") == nil {
		t.Fatal("retry must hide every answer again")
	}

	if entry == nil || entry.Disabled() || entry.Text != "" {
		t.Fatal("retry must start with a fresh enabled answer")
	}

	if len(saved) != 1 {
		t.Fatal("Repeat missed must not create an extra checkpoint")
	}

	window.Resize(fyne.NewSize(320, 600))
	entry.SetText("right")
	fynetest.Tap(findButton(window.Content(), "Submit"))
	fynetest.Tap(findButton(window.Content(), "Continue"))
	content = window.Content()

	if findLabel(content, "Missed cards: 0") == nil {
		t.Fatal("a correct retry must finish without misses")
	}

	if repeat := findButton(content, "Repeat missed"); repeat == nil || !repeat.Disabled() {
		t.Fatal("retry without misses must not repeat again")
	}

	if len(saved) != 2 {
		t.Fatalf("completed retry checkpoints = %d, want 2", len(saved))
	}

	id := model.CardIdentity{Deck: "retry.md", Header: "Retry"}
	want := model.CardStatistics{Shows: 2, CorrectAnswers: 1, IncorrectAnswers: 1}
	if diff := cmp.Diff(want, saved[1][id]); diff != "" {
		t.Errorf("retry statistics (-want +got):\n%s", diff)
	}
}
