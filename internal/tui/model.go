package tui

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"com.github.yzh44yzh/canon_d/internal/practice"
	"com.github.yzh44yzh/canon_d/internal/session"
	"github.com/charmbracelet/x/ansi"
)

type model struct {
	styles    uiStyles
	picker    *deckPicker
	practice  *practice.Coordinator
	input     textinput.Model
	viewport  viewport.Model
	width     int
	height    int
	selection int
	sizeKnown bool
}

func Run(s *session.Session, save func(*session.Session) error) error {
	return runModel(newModel(s, DefaultColorScheme, save))
}

func runModel(m *model) error {
	_, err := tea.NewProgram(m).Run()

	return errors.Join(err, m.practice.Err())
}

func newModel(s *session.Session, scheme ColorScheme, save practice.SaveFunc) *model {
	styles := scheme.styles()
	input := textinput.New()
	input.SetStyles(styles.input)
	input.SetVirtualCursor(true)
	input.Placeholder = "Type the missing text"

	m := &model{
		styles: styles, practice: practice.New(save),
		input: input, viewport: viewport.New(),
	}
	m.practice.Start(s)
	m.resize(80, 24)

	return m
}

func (m *model) Init() tea.Cmd {
	if m.picker != nil {
		return nil
	}

	return m.input.Focus()
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	defer func() {
		visible := m.sizeKnown && m.width >= 20 && m.height >= 11 && m.picker == nil
		m.practice.Present(visible)
	}()

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.sizeKnown = true
		m.resize(msg.Width, msg.Height)

		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.practice.Quit()

			return m, tea.Quit
		}

		if !m.sizeKnown || m.width < 20 || m.height < 11 {
			return m, nil
		}

		if m.picker != nil {
			return m.updatePicker(msg)
		}

		switch msg.String() {
		case "pgup":
			m.viewport.PageUp()

			return m, nil
		case "pgdown":
			m.viewport.PageDown()

			return m, nil
		}

		if m.practice.Session().Done() {
			return m.updateSummary(msg)
		}

		if msg.String() == "enter" {
			m.applyTransition(m.practice.Advance(m.input.Value()))
			if m.practice.Err() != nil {
				return m, tea.Quit
			}

			m.refreshCard()

			return m, m.input.Focus()
		}
	}

	if m.picker != nil {
		return m, nil
	}

	if m.practice.AcceptingAnswer() {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)

		return m, cmd
	}

	return m, nil
}

func (m *model) updateSummary(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.practice.Session().MissedCount() == 0 {
		if msg.String() == "enter" {
			return m, tea.Quit
		}

		return m, nil
	}

	switch msg.String() {
	case "up", "down", "tab", "shift+tab":
		m.selection = 1 - m.selection
	case "enter":
		if m.selection == 1 {
			return m, tea.Quit
		}

		m.applyTransition(m.practice.Repeat())
		m.refreshCard()

		return m, m.input.Focus()
	}

	return m, nil
}

func (m *model) resize(width, height int) {
	m.width, m.height = width, height
	m.viewport.SetWidth(max(1, width-2))
	m.viewport.SetHeight(max(1, height-10))
	m.input.SetWidth(max(1, width-4))
	if m.picker != nil {
		m.picker.ensureVisible(m.pickerRows())
	}

	m.refreshCard()
}

func (m *model) refreshCard() {
	if s := m.practice.Session(); s == nil || s.Done() {
		return
	}

	content, activeRow := m.renderCard(max(1, m.width-2))
	m.viewport.SetContent(content)
	if activeRow >= 0 {
		m.viewport.EnsureVisible(activeRow, 0, 0)
	}
}

// renderCard wraps display text only; the session retains the original answers.
func (m *model) renderCard(width int) (string, int) {
	session := m.practice.Session()
	var rows []string
	answer, activeRow := 0, -1

	for _, line := range session.Card().Lines {
		var text strings.Builder
		activeLineOffset := -1

		for _, part := range line.Parts {
			if part.Visible {
				text.WriteString(displayText(part.Content))
				continue
			}

			correct, revealed := session.AnswerResult(answer)
			if answer == session.AnswerIndex() {
				activeLineOffset = strings.Count(
					ansi.Hardwrap(text.String()+"[", width, true), "\n",
				)
			}

			if revealed {
				style := m.styles.incorrect
				if correct {
					style = m.styles.correct
				}

				text.WriteString(style.Render(displayText(part.Content)))
			} else {
				blank := fmt.Sprintf("[%d: ???]", answer+1)
				if answer == session.AnswerIndex() {
					blank = m.styles.active.Render(blank)
				}

				text.WriteString(blank)
			}

			answer++
		}

		if activeLineOffset >= 0 {
			activeRow = len(rows) + activeLineOffset
		}

		rows = append(rows,
			strings.Split(ansi.Hardwrap(text.String(), width, true), "\n")...,
		)
	}

	return strings.Join(rows, "\n"), activeRow
}

// Hide backticks and expand tabs consistently for terminal display.
func displayText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '`' {
			return -1
		}

		if r < ' ' && r != '\t' {
			return -1
		}

		if r == '\x7f' {
			return -1
		}

		return r
	}, strings.ReplaceAll(s, "\t", "    "))
}

// panel fits each row before adding borders so long text cannot wrap the frame.
func (m *model) panel(content string) string {
	width := max(1, m.width-2)
	lines := strings.Split(content, "\n")

	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "…")
	}

	return m.styles.panel.Width(m.width).Render(strings.Join(lines, "\n"))
}

func (m *model) cardPanel() string {
	border := m.styles.panel.GetBorderStyle()
	border.BottomLeft, border.BottomRight = "├", "┤"
	header := ansi.Truncate(
		displayText(m.practice.Session().Card().Header.Show()), max(1, m.width-2), "…",
	)
	headerPanel := m.styles.panel.Border(border).Width(m.width).Render(header)
	contentPanel := m.styles.panel.BorderTop(false).Width(m.width).Render(m.viewport.View())

	return headerPanel + "\n" + contentPanel
}

func (m *model) View() tea.View {
	var content string
	session := m.practice.Session()

	switch {
	case !m.sizeKnown:
		content = "Waiting for terminal size…"
	case m.width < 20 || m.height < 11:
		content = "Resize terminal to at least 20×11. Ctrl+C to quit."
	case m.picker != nil:
		content = m.pickerView()
	case session.Done():
		content = fmt.Sprintf(
			"Session complete\n\nCards: %d\nMissed cards: %d\n\n",
			session.Total(), session.MissedCount(),
		)
		if session.MissedCount() > 0 {
			choices := []string{"Repeat missed", "Quit"}

			for i, choice := range choices {
				if i == m.selection {
					choice = m.styles.active.Render("> " + choice)
				} else {
					choice = "  " + choice
				}

				content += choice + "\n"
			}

			content = m.panel(strings.TrimSuffix(content, "\n")) + "\n" +
				m.styles.muted.Render("↑/↓ choose · Enter select · Ctrl+C quit")
		} else {
			content = m.panel(strings.TrimSuffix(content, "\n")) + "\n" +
				m.styles.muted.Render("Enter to quit · Ctrl+C quit")
		}
	default:
		prompt, status := "Enter to continue", m.styles.muted.Render("Reading card")
		if session.AnswerCount() > 0 {
			status = m.styles.muted.Render(fmt.Sprintf(
				"Answer %d/%d", session.AnswerIndex()+1, session.AnswerCount(),
			))
			prompt = m.input.View()
			if session.AwaitingContinue() {
				prompt = "Enter to continue"
				status = m.styles.incorrect.Render(
					"Incorrect — expected answer revealed above",
				)
				if session.Correct() {
					status = m.styles.correct.Render("Correct")
				}
			}
		}

		progress := ansi.Truncate(
			fmt.Sprintf("%s · Card %d/%d",
				displayText(session.DeckName()),
				session.CardIndex()+1, session.Total()),
			m.width, "…",
		)
		card := m.cardPanel()
		answer := m.panel(prompt + "\n" + status)

		content = strings.Join([]string{
			progress, card, answer,
			m.styles.muted.Render(
				"PgUp/PgDown scroll · Enter submit/continue · Ctrl+C quit",
			),
		}, "\n")
	}

	lines := strings.Split(content, "\n")

	for i, line := range lines {
		lines[i] = ansi.Truncate(line, max(1, m.width), "…")
	}

	content = strings.Join(lines, "\n")
	v := tea.NewView(content)
	v.AltScreen = true

	return v
}

// applyTransition keeps terminal effects separate from practice decisions.
func (m *model) applyTransition(transition practice.Transition) {
	switch transition {
	case practice.FeedbackAcknowledged:
		m.input.Reset()
	case practice.CardAdvanced, practice.RoundCompleted, practice.RetryStarted:
		m.input.Reset()
		m.viewport.GotoTop()
	}
}
