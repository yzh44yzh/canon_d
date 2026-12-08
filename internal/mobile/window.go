// Package mobile adapts shared practice sessions to a Fyne user interface.
package mobile

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/practice"
	"com.github.yzh44yzh/canon_d/internal/session"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type ui struct {
	window      fyne.Window
	decks       []model.Deck
	selected    []bool
	practice    *practice.Coordinator
	answerEntry *widget.Entry
	draft       string
	notice      *widget.Label
}

// NewWindow builds a Canon D window over one immutable deck snapshot.
func NewWindow(
	application fyne.App, snapshot []model.Deck, save practice.SaveFunc,
) (fyne.Window, error) {
	if len(snapshot) == 0 {
		return nil, errors.New("embedded decks contain no usable cards")
	}

	for _, deck := range snapshot {
		if len(deck.Cards) == 0 {
			return nil, fmt.Errorf("%s: deck contains no cards", deck.Header)
		}
	}

	u := &ui{
		decks: snapshot, selected: make([]bool, len(snapshot)),
		practice: practice.New(save), notice: widget.NewLabel(""),
	}
	u.window = application.NewWindow("Canon D")
	u.notice.Wrapping = fyne.TextWrapWord
	u.showSelection()

	return u.window, nil
}

func (u *ui) showSelection() {
	title := widget.NewLabel("Select Decks")
	title.TextStyle.Bold = true
	list := container.NewVBox()

	selectedCount := widget.NewLabel("Selected decks: 0")
	start := widget.NewButton("Start Practice", nil)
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
	limit, err := strconv.Atoi(strings.TrimSpace(rawLimit))
	if err != nil || limit <= 0 {
		u.notice.SetText("Card limit must be a positive integer")

		return
	}

	if len(u.selectedDecks()) == 0 {
		return
	}

	s, err := session.NewMultiSession(u.selectedDecks(), limit, nil)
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
	heading := widget.NewLabel(displayText(s.Card().Header.Show()))
	heading.Wrapping = fyne.TextWrapWord
	content, expected := renderCard(s)
	body := widget.NewLabel(content)
	body.Wrapping = fyne.TextWrapWord

	header := container.NewVBox(progress, heading)
	footer := u.answerPanel(s, displayText(expected))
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

		return container.NewVBox(
			widget.NewLabel("Reading card"), widget.NewButton("Continue", u.advance),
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

	action := widget.NewButton("Submit", u.advance)
	status := widget.NewLabel("")
	status.Wrapping = fyne.TextWrapWord

	if s.AwaitingContinue() {
		entry.Disable()
		action.SetText("Continue")
		status.SetText("Correct")
		if !s.Correct() {
			status.SetText("Incorrect — expected answer: " + expected)
		}
	}

	return container.NewVBox(counter, entry, action, status)
}

func (u *ui) advance() {
	transition := u.practice.Advance(u.draft)
	switch transition {
	case practice.FeedbackAcknowledged, practice.CardAdvanced,
		practice.RoundCompleted, practice.RetryStarted:
		u.draft = ""
	}

	if transition != practice.Unchanged {
		u.presentPractice()
	}
}

func (u *ui) showSummary() {
	u.answerEntry = nil
	s := u.practice.Session()
	repeat := widget.NewButton("Repeat missed", u.repeat)
	if s.MissedCount() == 0 {
		repeat.Disable()
	}

	quit := widget.NewButton("Quit", func() {
		u.practice.Quit()
		u.window.Close()
	})
	u.window.SetContent(container.NewVBox(
		widget.NewLabel("Round complete"),
		widget.NewLabel(fmt.Sprintf("Cards: %d", s.Total())),
		widget.NewLabel(fmt.Sprintf("Missed cards: %d", s.MissedCount())),
		repeat, quit,
	))
}

func (u *ui) repeat() {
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
