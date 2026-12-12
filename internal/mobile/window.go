// Package mobile adapts shared practice sessions to a Fyne user interface.
package mobile

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"com.github.yzh44yzh/canon_d/internal/history"
	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/practice"
	"com.github.yzh44yzh/canon_d/internal/session"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	mobiledriver "fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"
)

type ui struct {
	window            fyne.Window
	decks             []model.Deck
	selected          []bool
	practice          *practice.Coordinator
	answerEntry       *widget.Entry
	draft             string
	notice            *widget.Label
	startupStatistics map[model.CardIdentity]model.CardStatistics
	store             *history.Store
	finished          bool
	finishErr         error
	start             sessionStarter
	exit              func()
	mu                sync.Mutex
}

type sessionStarter func(
	[]model.Deck, int, map[model.CardIdentity]model.CardStatistics,
) (*session.Session, error)

type windowOptions struct {
	save              practice.SaveFunc
	startupStatistics map[model.CardIdentity]model.CardStatistics
	store             *history.Store
	start             sessionStarter
}

// NewWindow builds a Canon D window over one immutable deck snapshot.
func NewWindow(
	application fyne.App, snapshot []model.Deck, save practice.SaveFunc,
) (fyne.Window, error) {
	u, err := newWindow(application, snapshot, windowOptions{save: save})
	if err != nil {
		return nil, err
	}

	return u.window, nil
}

// NewWindowWithHistory builds a window that checkpoints through one app-owned store.
func NewWindowWithHistory(
	application fyne.App, snapshot []model.Deck, store *history.Store,
) (fyne.Window, error) {
	if store == nil {
		return nil, errors.New("mobile statistics store is not open")
	}

	save := func(s *session.Session) error { return store.Save(s.Statistics()) }
	u, err := newWindow(application, snapshot, windowOptions{
		save: save, startupStatistics: store.InitialStatistics(), store: store,
	})
	if err != nil {
		return nil, err
	}

	return u.window, nil
}

func newWindow(
	application fyne.App, snapshot []model.Deck, options windowOptions,
) (*ui, error) {
	if len(snapshot) == 0 {
		return nil, errors.New("embedded decks contain no usable cards")
	}

	for _, deck := range snapshot {
		if len(deck.Cards) == 0 {
			return nil, fmt.Errorf("%s: deck contains no cards", deck.Header)
		}
	}

	start := options.start
	if start == nil {
		start = session.NewMultiSession
	}

	u := &ui{
		decks: snapshot, selected: make([]bool, len(snapshot)),
		practice: practice.New(options.save), notice: widget.NewLabel(""),
		startupStatistics: options.startupStatistics, store: options.store, start: start,
	}
	u.window = application.NewWindow("Canon D")
	u.notice.Wrapping = fyne.TextWrapWord
	u.exit = exitFunc(application.Driver(), u.window)
	applyTheme(application)

	lifecycle := application.Lifecycle()
	lifecycle.SetOnExitedForeground(u.checkpoint)
	lifecycle.SetOnStopped(u.checkpoint)
	lifecycle.SetOnEnteredForeground(u.showForegroundError)

	if options.store != nil {
		u.window.SetOnClosed(func() { _ = u.finish() })
	}

	u.showSelection()

	return u, nil
}

func (u *ui) showSelection() {
	title := headingLabel("Select Decks")
	list := container.NewVBox()

	selectedCount := widget.NewLabel("Selected decks: 0")
	start := primaryButton("Start Practice", nil)
	start.Disable()

	updateSelection := func() {
		count := len(u.selectedDecks())
		selectedCount.SetText(fmt.Sprintf("Selected decks: %d", count))
		if count == 0 {
			start.Disable()
		} else {
			start.Enable()
		}
	}

	for i, deck := range u.decks {
		check := widget.NewCheck(
			fmt.Sprintf("%s — %d cards", deck.Header, len(deck.Cards)), nil,
		)
		check.OnChanged = func(checked bool) {
			u.selected[i] = checked
			updateSelection()
		}
		list.Add(check)
	}

	limit := widget.NewEntry()
	limit.SetPlaceHolder("Card limit")
	limit.SetText("10")
	start.OnTapped = func() { u.startPractice(limit.Text) }

	footer := container.NewVBox(
		widget.NewLabel("Global card limit"), limit, selectedCount, start, u.notice,
	)
	selection := container.NewBorder(nil, footer, nil, nil, container.NewVScroll(list))
	u.window.SetContent(container.NewBorder(title, nil, nil, nil, selection))
}

func (u *ui) selectedDecks() []model.Deck {
	var selected []model.Deck

	for i, deck := range u.decks {
		if u.selected[i] {
			selected = append(selected, deck)
		}
	}

	return selected
}

func (u *ui) startPractice(rawLimit string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	limit, err := strconv.Atoi(strings.TrimSpace(rawLimit))
	if err != nil || limit <= 0 {
		u.notice.SetText("Card limit must be a positive integer")

		return
	}

	if len(u.selectedDecks()) == 0 {
		return
	}

	s, err := u.start(u.selectedDecks(), limit, u.startupStatistics)
	if err != nil {
		u.notice.SetText(err.Error())

		return
	}

	u.notice.SetText("")
	u.practice.Start(s)
	u.presentPractice()
}

func (u *ui) presentPractice() {
	u.showPractice()
	u.practice.Present(true)
}

func (u *ui) showPractice() {
	s := u.practice.Session()
	if s.Done() {
		u.showSummary()

		return
	}

	progress := widget.NewLabel(fmt.Sprintf(
		"%s · Card %d/%d", displayText(s.DeckName()), s.CardIndex()+1, s.Total(),
	))
	progress.Wrapping = fyne.TextWrapWord
	heading := headingLabel(displayText(s.Card().Header.Show()))
	heading.Wrapping = fyne.TextWrapWord
	content, expected := renderCard(s)
	body := widget.NewLabel(content)
	body.Wrapping = fyne.TextWrapWord

	header := container.NewVBox(progress, heading)
	footer := container.NewVBox(u.answerPanel(s, displayText(expected)), u.notice)
	u.window.SetContent(container.NewBorder(
		header, footer, nil, nil, container.NewVScroll(body),
	))
	if u.practice.AcceptingAnswer() && u.answerEntry != nil {
		u.window.Canvas().Focus(u.answerEntry)
	}

}

func (u *ui) answerPanel(s *session.Session, expected string) fyne.CanvasObject {
	if s.AnswerCount() == 0 {
		u.answerEntry = nil
		continueButton := primaryButton("Continue", u.advance)
		if u.practice.Err() != nil {
			continueButton.Disable()
		}

		return container.NewVBox(
			widget.NewLabel("Reading card"), continueButton,
			dangerButton("Quit", u.quit),
		)
	}

	counter := widget.NewLabel(fmt.Sprintf(
		"Answer %d/%d", s.AnswerIndex()+1, s.AnswerCount(),
	))
	entry := widget.NewEntry()
	u.answerEntry = entry
	entry.SetPlaceHolder("Type exact answer")
	entry.SetText(u.draft)
	entry.OnChanged = func(value string) { u.draft = value }
	entry.OnSubmitted = func(string) { u.advance() }

	action := primaryButton("Submit", u.advance)
	status := widget.NewLabel("")
	status.Wrapping = fyne.TextWrapWord

	if u.practice.Err() != nil {
		entry.Disable()
		action.Disable()
	}

	if s.AwaitingContinue() {
		entry.Disable()
		action.SetText("Continue")
		status.SetText("Correct")
		status.Importance = widget.SuccessImportance
		if !s.Correct() {
			status.SetText("Incorrect — expected answer: " + expected)
			status.Importance = widget.DangerImportance
		}
	}

	return container.NewVBox(
		counter, entry, action, status, dangerButton("Quit", u.quit),
	)
}

func (u *ui) advance() {
	u.mu.Lock()
	defer u.mu.Unlock()

	transition := u.practice.Advance(u.draft)
	switch transition {
	case practice.FeedbackAcknowledged, practice.CardAdvanced,
		practice.RoundCompleted, practice.RetryStarted:
		u.draft = ""
	}

	if transition != practice.Unchanged {
		u.presentPractice()
	}

	u.showPracticeError()
}

func (u *ui) showPracticeError() {
	if err := u.practice.Err(); err != nil {
		u.notice.SetText("Save failed: " + err.Error())
	}
}

func (u *ui) showCurrentScreen() {
	if u.practice.Session() == nil {
		u.showSelection()
	} else {
		u.showPractice()
	}
}

func (u *ui) checkpoint() {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.finished {
		return
	}

	u.practice.Checkpoint()
	u.showPracticeError()
}

func (u *ui) showForegroundError() {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.showPracticeError()
	if u.practice.Err() != nil {
		u.showCurrentScreen()
	}
}

func (u *ui) showSummary() {
	u.answerEntry = nil
	s := u.practice.Session()
	repeat := primaryButton("Repeat missed", u.repeat)
	if s.MissedCount() == 0 || u.practice.Err() != nil {
		repeat.Disable()
	}

	quit := dangerButton("Quit", u.quit)
	u.window.SetContent(container.NewVBox(
		headingLabel("Round complete"),
		widget.NewLabel(fmt.Sprintf("Cards: %d", s.Total())),
		widget.NewLabel(fmt.Sprintf("Missed cards: %d", s.MissedCount())),
		repeat, quit, u.notice,
	))
}

func (u *ui) quit() {
	u.mu.Lock()
	err := u.finishLocked()
	u.mu.Unlock()

	if err == nil {
		u.exit()
	}
}

// exitFunc returns the platform-appropriate way to leave the app after a
// successful Quit. The Fyne mobile driver drops every event once its last
// window closes, freezing the UI, so mobile leaves through the OS back action.
// Other drivers close the window.
func exitFunc(driver fyne.Driver, window fyne.Window) func() {
	if mobile, ok := driver.(mobiledriver.Driver); ok {
		return mobile.GoBack
	}

	return window.Close
}

func (u *ui) finish() error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.finishLocked()
}

func (u *ui) finishLocked() error {
	if u.finished {
		return u.finishErr
	}

	u.finished = true
	u.practice.Quit()
	saveErr := u.practice.Err()

	var closeErr error
	if u.store != nil {
		closeErr = u.store.Close()
		u.store = nil
	}

	u.finishErr = errors.Join(saveErr, closeErr)
	if u.finishErr == nil {
		return nil
	}

	var messages []string
	if saveErr != nil {
		messages = append(messages, "Save failed: "+saveErr.Error())
	}

	if closeErr != nil {
		messages = append(messages, "Could not close statistics: "+closeErr.Error())
	}

	u.notice.SetText(strings.Join(messages, "\n"))
	u.showCurrentScreen()

	return u.finishErr
}

func (u *ui) repeat() {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.practice.Repeat() != practice.RetryStarted {
		return
	}

	u.draft = ""
	u.presentPractice()
}

func renderCard(s *session.Session) (string, string) {
	var output strings.Builder
	var expected string
	answer := 0

	for _, line := range s.Card().Lines {
		for _, part := range line.Parts {
			if part.Visible {
				output.WriteString(displayText(part.Content))
				continue
			}

			if answer == s.AnswerIndex() {
				expected = part.Content
			}

			if _, revealed := s.AnswerResult(answer); revealed {
				output.WriteString(displayText(part.Content))
			} else {
				fmt.Fprintf(&output, "[%d: ???]", answer+1)
			}

			answer++
		}

		output.WriteByte('\n')
	}

	return output.String(), expected
}

func displayText(text string) string {
	return strings.Map(func(r rune) rune {
		if r == '`' || r == '\x7f' || (r < ' ' && r != '\t') {
			return -1
		}

		return r
	}, strings.ReplaceAll(text, "\t", "    "))
}
