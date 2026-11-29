// PROTOTYPE — throwaway mobile learning-flow exploration. No persistence.
package main

import (
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	embeddeddecks "com.github.yzh44yzh/canon_d/decks"
	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"com.github.yzh44yzh/canon_d/internal/session"
)

type prototype struct {
	window fyne.Window

	decks    []model.Deck
	selected map[string]bool
	limit    int

	screen  string
	variant int

	practice    *session.Session
	answerEntry *widget.Entry
	limitEntry  *widget.Entry
	draft       string
	transition  string
	saveError   bool

	state *widget.Label
}

func main() {
	a := app.NewWithID("com.github.yzh44yzh.canon_d.prototype")
	w := a.NewWindow("PROTOTYPE — Canon D mobile learning flow")
	w.Resize(fyne.NewSize(430, 850))

	p := &prototype{
		window:     w,
		selected:   map[string]bool{},
		limit:      10,
		screen:     "decks",
		variant:    0,
		transition: "not started",
		state:      widget.NewLabel(""),
	}
	p.state.Wrapping = fyne.TextWrapWord
	p.decks = loadDecks()
	p.render()

	w.ShowAndRun()
}

func loadDecks() []model.Deck {
	entries, err := fs.ReadDir(embeddeddecks.FS, ".")
	if err != nil {
		panic(err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		names = append(names, entry.Name())
	}
	sort.Strings(names)

	result := make([]model.Deck, 0, len(names))
	for _, name := range names {
		content, err := embeddeddecks.FS.ReadFile(name)
		if err != nil {
			panic(err)
		}

		result = append(result, parser.MakeDeck(name, string(content)))
	}

	return result
}

func (p *prototype) render() {
	title := widget.NewLabel("PROTOTYPE")
	title.TextStyle.Bold = true

	if p.screen == "decks" {
		p.window.SetContent(container.NewBorder(title, nil, nil, nil, p.deckSelection()))
	} else {
		p.window.SetContent(container.NewBorder(title, nil, nil, nil, p.practiceContent()))
	}

	p.refreshState()
}

func (p *prototype) deckSelection() fyne.CanvasObject {
	list := container.NewVBox()

	for _, deck := range p.decks {
		deck := deck
		label := fmt.Sprintf("%s — %d cards", deck.Header, len(deck.Cards))
		check := widget.NewCheck(label, nil)
		check.SetChecked(p.selected[deck.Header])
		check.OnChanged = func(checked bool) {
			p.selected[deck.Header] = checked
			p.render()
		}
		list.Add(check)
	}

	p.limitEntry = widget.NewEntry()
	p.limitEntry.SetText(strconv.Itoa(p.limit))
	p.limitEntry.SetPlaceHolder("Card limit")
	p.limitEntry.OnChanged = func(value string) {
		if limit, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
			p.limit = limit
		}
	}

	selectedCount := 0
	for _, checked := range p.selected {
		if checked {
			selectedCount++
		}
	}

	start := widget.NewButton(
		fmt.Sprintf("Start practice (%d selected)", selectedCount), p.startPractice,
	)
	start.Disable()
	if selectedCount > 0 {
		start.Enable()
	}

	footer := container.NewVBox(
		widget.NewLabel("Global card limit"),
		p.limitEntry,
		start,
		widget.NewLabel("No persistence in this PROTOTYPE"),
		p.state,
	)

	return container.NewBorder(nil, footer, nil, nil, container.NewVScroll(list))
}

func (p *prototype) startPractice() {
	selected := make([]model.Deck, 0, len(p.decks))
	for _, deck := range p.decks {
		if p.selected[deck.Header] {
			selected = append(selected, deck)
		}
	}

	if len(selected) == 0 {
		p.transition = "select at least one deck"
		p.refreshState()
		return
	}

	if p.limit <= 0 {
		p.limit = 1
		p.transition = "invalid limit; reset to 1"
	} else {
		p.transition = "started"
	}

	practice, err := session.NewMultiSession(selected, p.limit, nil)
	if err != nil {
		p.transition = err.Error()
		p.refreshState()
		return
	}

	p.practice = practice
	p.practice.RecordShow()
	p.screen = "practice"
	p.draft = ""
	p.render()
}

func (p *prototype) practiceContent() fyne.CanvasObject {
	card := p.practice.Card()
	header := widget.NewLabel(fmt.Sprintf(
		"%s · %s · card %d/%d",
		p.practice.DeckName(), card.Header.Show(), p.practice.CardIndex()+1,
		p.practice.Total(),
	))
	header.Wrapping = fyne.TextWrapWord

	body := widget.NewLabel(renderCard(p.practice))
	body.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(body)

	p.answerEntry = widget.NewEntry()
	p.answerEntry.SetPlaceHolder("Type exact answer")
	p.answerEntry.SetText(p.draft)
	p.answerEntry.OnChanged = func(value string) { p.draft = value }
	p.answerEntry.OnSubmitted = func(string) { p.advance() }

	answerLabel := "Answer, then Submit"
	answerButton := widget.NewButton("Submit", p.advance)
	if p.practice.AnswerCount() == 0 {
		answerLabel = "Reading card"
		answerButton.SetText("Continue")
		p.answerEntry.Disable()
	} else if p.practice.AwaitingContinue() {
		answerLabel = "Feedback revealed; acknowledge to continue"
		answerButton.SetText("Continue")
		p.answerEntry.Disable()
	}

	status := "Correct / Incorrect feedback appears in-session"
	if p.practice.AwaitingContinue() {
		if p.practice.Correct() {
			status = "Correct"
		} else {
			status = "Incorrect — expected answer revealed above"
		}
	}

	answerPanel := container.NewVBox(
		widget.NewLabel(answerLabel),
		p.answerEntry,
		answerButton,
		widget.NewLabel(status),
	)

	saveToggle := widget.NewCheck("PROTOTYPE simulate save error", func(checked bool) {
		p.saveError = checked
		p.refreshState()
	})
	saveToggle.SetChecked(p.saveError)

	saveStatus := "No persistence; completed rounds would checkpoint synchronously"
	if p.saveError {
		saveStatus = "PROTOTYPE save error: practice would be blocked"
	}

	repeat := widget.NewButton("Repeat missed", p.repeat)
	if !p.practice.Done() || p.practice.MissedCount() == 0 {
		repeat.Disable()
	}

	summary := container.NewVBox(
		widget.NewLabel(fmt.Sprintf(
			"Round complete: %d cards; %d missed occurrences",
			p.practice.Total(), p.practice.MissedCount(),
		)),
		repeat,
		widget.NewButton("Quit", func() {
			p.transition = "quit would checkpoint partial/complete results"
			p.refreshState()
		}),
		saveToggle,
		widget.NewLabel(saveStatus),
	)

	variantNames := []string{"A Card + pinned answer", "B Inline one-column", "C Answer first"}
	switcher := container.NewHBox(
		widget.NewButton("←", func() { p.switchVariant(-1) }),
		widget.NewLabel(variantNames[p.variant]),
		widget.NewButton("→", func() { p.switchVariant(1) }),
	)

	if p.practice.Done() {
		switcher.Add(summary)
	}

	footer := container.NewVBox(switcher, p.state)

	if p.variant == 0 {
		answerFooter := container.NewVBox(answerPanel, footer)
		return container.NewBorder(header, answerFooter, nil, nil, scroll)
	}

	if p.variant == 1 {
		return container.NewVBox(header, scroll, answerPanel, footer)
	}

	return container.NewBorder(container.NewVBox(header, answerPanel), footer, nil, nil, scroll)
}

func (p *prototype) advance() {
	if p.practice == nil || p.practice.Done() {
		return
	}

	if p.saveError {
		p.transition = "save error blocks further practice"
		p.refreshState()
		return
	}

	if p.practice.AnswerCount() > 0 && !p.practice.AwaitingContinue() {
		answer := p.draft
		p.practice.Submit(answer)
		p.draft = ""
		p.transition = "answerSubmitted; no checkpoint"
	} else {
		before := p.practice.CardIndex()
		p.practice.Continue()
		p.draft = ""

		switch {
		case p.practice.Done():
			p.transition = "roundCompleted; synchronous checkpoint " +
				"would run before summary"
		case p.practice.CardIndex() != before:
			p.transition = "cardAdvanced; RecordShow"
		default:
			p.transition = "feedbackAcknowledged"
		}

		if !p.practice.Done() {
			p.practice.RecordShow()
		}
	}

	p.render()
}

func (p *prototype) repeat() {
	if p.practice == nil || !p.practice.Done() || p.practice.MissedCount() == 0 || p.saveError {
		return
	}

	p.practice.Repeat()
	p.practice.RecordShow()
	p.transition = "retryStarted; no extra checkpoint; new show recorded"
	p.render()
}

func (p *prototype) switchVariant(delta int) {
	p.variant = (p.variant + delta + 3) % 3
	p.render()
}

func (p *prototype) refreshState() {
	if p.state == nil {
		return
	}

	deckCount := len(p.decks)
	selectedCount := 0
	for _, checked := range p.selected {
		if checked {
			selectedCount++
		}
	}

	card := ""
	answerIndex := 0
	answerCount := 0
	missed := 0
	awaiting := false
	done := false

	if p.practice != nil {
		current := p.practice.Card()
		card = fmt.Sprintf("%s / %s", p.practice.DeckName(), current.Header.Show())
		answerIndex = p.practice.AnswerIndex()
		answerCount = p.practice.AnswerCount()
		missed = p.practice.MissedCount()
		awaiting = p.practice.AwaitingContinue()
		done = p.practice.Done()
	}

	p.state.SetText(fmt.Sprintf(
		"PROTOTYPE STATE\nscreen=%s variant=%s\nembedded=%d selected=%d limit=%d\n"+
			"card=%s answer=%d/%d awaiting=%t done=%t missed=%d\n"+
			"transition=%s saveError=%t",
		p.screen, []string{"A", "B", "C"}[p.variant], deckCount, selectedCount, p.limit,
		card, answerIndex, answerCount, awaiting, done, missed, p.transition, p.saveError,
	))
}

func renderCard(s *session.Session) string {
	if s.Done() {
		return "Round complete"
	}

	var output strings.Builder
	hidden := 0

	for _, line := range s.Card().Lines {
		for _, part := range line.Parts {
			if part.Visible {
				output.WriteString(part.Content)
			} else {
				hidden++
				fmt.Fprintf(&output, "[%d: ???]", hidden)
			}
		}

		output.WriteByte('\n')
	}

	return output.String()
}
