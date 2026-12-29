// Package mobile adapts shared practice sessions to a Fyne user interface.
package mobile

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"com.github.yzh44yzh/canon_d/internal/history"
	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/practice"
	"com.github.yzh44yzh/canon_d/internal/session"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type ui struct {
	window            fyne.Window
	decks             []model.Deck
	selected          []bool
	practice          *practice.Coordinator
	draft             string
	notice            *widget.Label
	startupStatistics map[model.CardIdentity]model.CardStatistics
	store             *history.Store
	finished          bool
	finishErr         error
	start             sessionStarter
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
	u.notice.Hide()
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

func (u *ui) setNotice(message string) {
	u.notice.SetText(message)
	if message == "" {
		u.notice.Hide()
	} else {
		u.notice.Show()
	}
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

	limit := widget.NewSlider(5, 50)
	limit.Step = 5
	limitLabel := widget.NewLabel("")
	limit.OnChanged = func(value float64) {
		limitLabel.SetText(fmt.Sprintf("Global card limit: %d", int(value)))
	}
	limit.SetValue(10)

	start.OnTapped = func() { u.startPractice(int(limit.Value)) }

	footer := container.NewVBox(limitLabel, limit, selectedCount, start, u.notice)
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

func (u *ui) startPractice(limit int) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if len(u.selectedDecks()) == 0 {
		return
	}

	s, err := u.start(u.selectedDecks(), limit, u.startupStatistics)
	if err != nil {
		u.setNotice(err.Error())

		return
	}

	u.setNotice("")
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
	body, expected := renderCard(s)
	body.Wrapping = fyne.TextWrapWord

	var status fyne.CanvasObject
	if s.AnswerCount() > 0 {
		status = widget.NewLabel(fmt.Sprintf(
			"Answer %d/%d", s.AnswerIndex()+1, s.AnswerCount(),
		))
	} else {
		status = widget.NewLabel("Reading card")
	}

	header := container.NewVBox(container.NewBorder(nil, nil, nil, status, progress), heading)
	panel, focus := u.answerPanel(s, displayText(expected))
	footer := container.NewVBox(panel, u.notice)
	u.window.SetContent(container.NewBorder(
		header, footer, nil, nil, container.NewVScroll(body),
	))
	if u.practice.Err() == nil {
		u.window.Canvas().Focus(focus)
	}
}

type continueButton struct {
	widget.Button
}

func (b *continueButton) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		b.Tapped(nil)
	default:
		b.Button.TypedKey(event)
	}
}

func (u *ui) answerPanel(
	s *session.Session, expected string,
) (fyne.CanvasObject, fyne.Focusable) {
	panel := container.NewVBox()
	if s.AnswerCount() == 0 || s.AwaitingContinue() {
		if s.AwaitingContinue() {
			status := widget.NewLabel("")
			status.Wrapping = fyne.TextWrapWord
			if s.Correct() {
				status.Importance = widget.SuccessImportance
				status.SetText("Correct")
			} else {
				status.Importance = widget.DangerImportance
				status.SetText("Incorrect — expected answer: " + expected)
			}

			panel.Add(status)
		}

		action := &continueButton{}
		action.Text = "Continue"
		action.Importance = widget.HighImportance
		action.OnTapped = u.advance
		action.ExtendBaseWidget(action)
		if u.practice.Err() != nil {
			action.Disable()
		}

		panel.Add(action)

		return panel, action
	}

	entry := widget.NewEntry()
	entry.SetPlaceHolder("Type exact answer")
	entry.SetText(u.draft)
	entry.OnChanged = func(value string) { u.draft = value }
	entry.OnSubmitted = func(string) { u.advance() }

	action := primaryButton("Submit", u.advance)
	if u.practice.Err() != nil {
		entry.Disable()
		action.Disable()
	}

	panel.Add(entry)
	panel.Add(action)

	return panel, entry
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
		u.setNotice("Save failed: " + err.Error())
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
	s := u.practice.Session()
	repeat := primaryButton("Repeat missed", u.repeat)
	if s.MissedCount() == 0 || u.practice.Err() != nil {
		repeat.Disable()
	}

	newSession := primaryButton("New Session", u.newSession)
	u.window.SetContent(container.NewVBox(
		headingLabel("Round complete"),
		widget.NewLabel(fmt.Sprintf("Cards: %d", s.Total())),
		widget.NewLabel(fmt.Sprintf("Missed cards: %d", s.MissedCount())),
		repeat, newSession, u.notice,
	))
}

func (u *ui) newSession() {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.finished || u.practice.Session() == nil {
		return
	}

	u.practice.EndSession()
	if u.practice.Err() != nil {
		u.showPracticeError()
		u.showPractice()

		return
	}

	if u.store != nil {
		u.startupStatistics = u.store.BeginSession()
	}

	clear(u.selected)
	u.draft = ""
	u.setNotice("")
	u.window.Canvas().Unfocus()
	u.showSelection()
}

func (u *ui) finish() error {
	u.mu.Lock()
	defer u.mu.Unlock()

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

	u.setNotice(strings.Join(messages, "\n"))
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

func renderCard(s *session.Session) (*widget.RichText, string) {
	var segments []widget.RichTextSegment
	var output strings.Builder
	flushText := func() {
		if output.Len() == 0 {
			return
		}

		segments = append(segments, &widget.TextSegment{
			Text: output.String(), Style: widget.RichTextStyleInline,
		})
		output.Reset()
	}

	placeholder := widget.RichTextStyleInline
	placeholder.ColorName = answerPlaceholder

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
				flushText()
				segments = append(segments, &widget.TextSegment{
					Text:  fmt.Sprintf("[%d: ???]", answer+1),
					Style: placeholder,
				})
			}

			answer++
		}

		output.WriteByte('\n')
	}

	flushText()

	return widget.NewRichText(segments...), expected
}

func displayText(text string) string {
	return strings.Map(func(r rune) rune {
		if r == '`' || r == '\x7f' || (r < ' ' && r != '\t') {
			return -1
		}

		return r
	}, strings.ReplaceAll(text, "\t", "    "))
}
