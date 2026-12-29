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
	"fyne.io/fyne/v2/theme"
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

type actionButton interface {
	fyne.CanvasObject
	fyne.Focusable
	fyne.Tappable
	Disabled() bool
	AccessibilityLabel() string
}

func findButton(root fyne.CanvasObject, text string) actionButton {
	return findWidget(root, func(button actionButton) bool {
		return button.AccessibilityLabel() == text
	})
}

func findLabel(root fyne.CanvasObject, text string) *widget.Label {
	return findWidget(root, func(label *widget.Label) bool {
		return label.Text == text
	})
}

func findCardBody(root fyne.CanvasObject, text string) *widget.RichText {
	return findWidget(root, func(body *widget.RichText) bool {
		return body.String() == text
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

func findLimit(root fyne.CanvasObject) *widget.Slider {
	return findWidget(root, func(*widget.Slider) bool { return true })
}

func TestGlobalCardLimitSlider(t *testing.T) {
	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# A\nAnswer `secret`.\n"),
	}

	window := testWindow(t, snapshot)
	content := window.Content()
	limit := findLimit(content)
	if limit == nil || limit.Min != 5 || limit.Max != 50 ||
		limit.Step != 5 || limit.Value != 10 {
		t.Fatal("expected a slider from 5 to 50 in steps of 5, defaulting to 10")
	}

	if findLabel(content, "Global card limit: 10") == nil {
		t.Fatal("missing initial limit")
	}

	limit.SetValue(50)
	if findLabel(content, "Global card limit: 50") == nil {
		t.Fatal("limit label did not update")
	}

	startFirstDeck(window)
	if findLabel(window.Content(), "a.md · Card 1/1") == nil {
		t.Fatal("a limit above the selected card count must use all selected cards")
	}
}

func TestSliderLimitsCombinedDecks(t *testing.T) {
	const cards = "# A\nFirst\n# B\nSecond\n# C\nThird\n"

	snapshot := []model.Deck{
		parser.MakeDeck("a.md", cards),
		parser.MakeDeck("b.md", cards),
	}

	window := testWindow(t, snapshot)
	content := window.Content()
	for _, check := range allChecks(content) {
		check.SetChecked(true)
	}

	findLimit(content).SetValue(5)
	fynetest.Tap(findButton(content, "Start Practice"))

	if findLabel(window.Content(), "a.md · Card 1/5") == nil &&
		findLabel(window.Content(), "b.md · Card 1/5") == nil {
		t.Fatal("expected five cards across both decks")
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

	limit := findLimit(window.Content())
	if limit == nil {
		t.Fatal("missing global card limit")
	}

	limit.SetValue(5)
	fynetest.Tap(start)
	content = window.Content()

	if findLabel(content, "a.md · Card 1/1") == nil {
		t.Fatal("practice must show the source deck and combined-round progress")
	}

	if findLabel(content, "A") == nil {
		t.Fatal("practice must show the hierarchical card heading")
	}

	body := findCardBody(content, "Answer is [1: ???].\n\n")
	if body == nil || len(body.Segments) != 3 {
		t.Fatal("practice must preserve source text and isolate the placeholder")
	}

	for i, segment := range body.Segments {
		want := theme.ColorNameForeground
		if i == 1 {
			want = "answerPlaceholder"
		}

		if got := segment.(*widget.TextSegment).Style.ColorName; got != want {
			t.Errorf("segment %d color = %s, want %s", i, got, want)
		}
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

	if findCardBody(content, "Start one then [2: ???].\n\n") == nil {
		t.Fatal("feedback must reveal only answers already submitted in source order")
	}

	if findEntry(content, "Type exact answer") != nil {
		t.Fatal("feedback must replace the answer input")
	}

	if window.Canvas().Focused() != findButton(content, "Continue") {
		t.Fatal("feedback must focus Continue")
	}

	window.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	content = window.Content()
	entry = findEntry(content, "Type exact answer")
	if findLabel(content, "Answer 2/2") == nil || entry == nil || entry.Text != "" {
		t.Fatal("Continue must expose exactly one fresh answer")
	}

	if findLabel(content, "Correct") != nil {
		t.Fatal("Continue must clear feedback")
	}

	if window.Canvas().Focused() != entry {
		t.Fatal("Continue must restore answer focus for the next answer")
	}

	entry.SetText("two  words")
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	content = window.Content()

	if findEntry(content, "Type exact answer") != nil {
		t.Fatal("incorrect feedback must replace the answer input")
	}

	expected := "Incorrect — expected answer: two words"
	if findLabel(content, expected) == nil {
		t.Fatal("internal whitespace must differ and feedback must show " +
			"the expected answer")
	}

	if findCardBody(content, "Start one then two words.\n\n") == nil {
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

func TestNewSessionFromSummary(t *testing.T) {
	var saved []map[model.CardIdentity]model.CardStatistics
	save := recordStatistics(&saved)
	snapshot := []model.Deck{
		parser.MakeDeck("reading.md", "# Reading\nRead once.\n"),
	}
	window := testWindowWithSave(t, snapshot, save)
	startFirstDeck(window)
	if findButton(window.Content(), "New Session") != nil {
		t.Fatal("New Session must be absent on reading cards")
	}

	fynetest.Tap(findButton(window.Content(), "Continue"))

	if len(saved) != 1 {
		t.Fatalf("round checkpoints = %d, want 1", len(saved))
	}

	fynetest.Tap(findButton(window.Content(), "New Session"))
	content := window.Content()
	if findLabel(content, "Select Decks") == nil ||
		!findButton(content, "Start Practice").Disabled() {
		t.Fatal("New Session must return to an empty deck selection")
	}

	if allChecks(content)[0].Checked || findLimit(content).Value != 10 {
		t.Fatal("New Session must restore selection defaults")
	}

	startFirstDeck(window)
	if findLabel(window.Content(), "Reading card") == nil {
		t.Fatal("expected a fresh reading card")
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

	if findCardBody(content, "Answer [1: ???].\n\n") == nil {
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

func TestCardFillsAvailableHeight(t *testing.T) {
	window := testWindow(t, []model.Deck{
		parser.MakeDeck("a.md", "# A\nAnswer `one`.\n"),
	})
	startFirstDeck(window)

	content := window.Content()
	scroll := findWidget(content, func(*container.Scroll) bool { return true })
	heading := findLabel(content, "A")
	progress := findLabel(content, "a.md · Card 1/1")
	counter := findLabel(content, "Answer 1/1")
	entry := findEntry(content, "Type exact answer")
	submit := findButton(content, "Submit")

	for _, height := range []float32{540, 850} {
		window.Resize(fyne.NewSize(430, height))
		header := max(progress.MinSize().Height, counter.MinSize().Height)
		header += heading.MinSize().Height
		footer := entry.MinSize().Height + submit.MinSize().Height
		want := content.Size().Height - header - footer - 4*theme.Padding()
		if got := scroll.Size().Height; got != want {
			t.Errorf("window height %v: card height = %v, want %v", height, got, want)
		}
	}
}
