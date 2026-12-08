package tui

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"com.github.yzh44yzh/canon_d/internal/decks"
	"com.github.yzh44yzh/canon_d/internal/history"
	domain "com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"com.github.yzh44yzh/canon_d/internal/practice"
	"com.github.yzh44yzh/canon_d/internal/session"
	"github.com/google/go-cmp/cmp"
)

func testHistory(t *testing.T) (string, practice.SaveFunc) {
	t.Helper()

	dir := t.TempDir()
	store, err := history.Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { store.Close() })
	return filepath.Join(dir, ".canon_d.csv"), func(s *session.Session) error {
		return store.Save(s.Statistics())
	}
}

func checkSavedRow(t *testing.T, path string, row []string) {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	want := [][]string{
		{"deck", "card_header", "shows", "correct_answers", "incorrect_answers"},
		row,
	}
	if diff := cmp.Diff(want, rows); diff != "" {
		t.Fatalf("wrong saved statistics (-want +got):\n%s", diff)
	}
}

func TestCtrlCSavesPartialCardDuringFeedback(t *testing.T) {
	path, save := testHistory(t)
	m := testModelWithSave(t, "# Card\n`one` and `two`", save)
	m.input.SetValue("one")
	press(m, tea.KeyEnter)
	m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if m.practice.Err() != nil {
		t.Fatal(m.practice.Err())
	}

	checkSavedRow(t, path, []string{"test", "Card", "1", "1", "0"})
}

func TestReadingCompletionSavesSuccess(t *testing.T) {
	for _, complete := range []bool{false, true} {
		name := "quit before completion"
		if complete {
			name = "complete then quit"
		}

		t.Run(name, func(t *testing.T) {
			path, save := testHistory(t)
			m := testModelWithSave(t, "# Read\nReading", save)
			correct := "0"
			if complete {
				press(m, tea.KeyEnter)
				correct = "1"
				checkSavedRow(t, path, []string{"test", "Read", "1", correct, "0"})
			}

			m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
			if m.practice.Err() != nil {
				t.Fatal(m.practice.Err())
			}

			checkSavedRow(t, path, []string{"test", "Read", "1", correct, "0"})
		})
	}
}

func TestShowWaitsForVisibleCardAndIgnoresRedraws(t *testing.T) {
	deck := parser.MakeDeck("read.md", "# Read\nReading")
	s, err := session.NewSession(deck, 1, nil)
	if err != nil {
		t.Fatal(err)
	}

	m := newModel(s, DefaultColorScheme, nil)
	m.View()
	m.Update(tea.WindowSizeMsg{Width: 19, Height: 10})
	m.View()
	if len(s.Statistics()) != 0 {
		t.Fatal("cards hidden by an unknown or small terminal must not count")
	}

	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	for i := 0; i < 3; i++ {
		m.View()
		press(m, tea.KeyPgDown)
		m.Update(tea.WindowSizeMsg{Width: 70, Height: 20})
	}

	want := map[domain.CardIdentity]domain.CardStatistics{
		{Deck: "read.md", Header: "Read"}: {Shows: 1},
	}
	if diff := cmp.Diff(want, s.Statistics()); diff != "" {
		t.Fatalf("visible presentation statistics: %s", diff)
	}
}

func TestSelectionHasNoShowsBeforePractice(t *testing.T) {
	saves := 0
	save := func(*session.Session) error {
		saves++

		return nil
	}
	m := newSelectionModel(
		[]decks.Entry{pickerEntry("a.md")}, 1, nil, DefaultColorScheme, save,
	)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if saves != 0 {
		t.Fatal("quitting in selection must not request a checkpoint")
	}

	press(m, tea.KeySpace)
	press(m, tea.KeyEnter)
	want := map[domain.CardIdentity]domain.CardStatistics{
		{Deck: "a.md", Header: "Card"}: {Shows: 1},
	}
	if diff := cmp.Diff(want, m.practice.Session().Statistics()); diff != "" {
		t.Fatalf("starting practice must record its first card: %s", diff)
	}
}

func TestSaveFailureStopsPractice(t *testing.T) {
	want := errors.New("disk unavailable")
	m := testModelWithSave(t, "# Read\nReading", func(*session.Session) error { return want })
	cmd := press(m, tea.KeyEnter)
	if !errors.Is(m.practice.Err(), want) || cmd == nil {
		t.Fatal("failed save must retain the error and stop practice")
	}

	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("failed save must quit the TUI")
	}
}

func TestUnpersistableCardStopsAtCheckpointAndPreservesHistory(t *testing.T) {
	for _, quit := range []bool{false, true} {
		name := "round completion"
		if quit {
			name = "Ctrl+C"
		}

		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, ".canon_d.csv")
			before := "deck,card_header,shows,correct_answers,incorrect_answers\n" +
				"old.md,Kept,2,1,0\n"
			if err := os.WriteFile(path, []byte(before), 0600); err != nil {
				t.Fatal(err)
			}

			store, err := history.Open(dir)
			if err != nil {
				t.Fatal(err)
			}

			t.Cleanup(func() { store.Close() })
			m := testModelWithSave(t, "#\nReading", func(s *session.Session) error {
				return store.Save(s.Statistics())
			})

			var cmd tea.Cmd

			if quit {
				_, cmd = m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
			} else {
				cmd = press(m, tea.KeyEnter)
			}

			if m.practice.Err() == nil || cmd == nil {
				t.Fatal("invalid save must stop practice")
			}

			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatal("invalid save must quit the TUI")
			}

			got, err := os.ReadFile(path)
			if err != nil || string(got) != before {
				t.Fatal("unpersistable card changed saved history")
			}
		})
	}
}

func TestRetryPresentationFollowsRoundCheckpoint(t *testing.T) {
	id := domain.CardIdentity{Deck: "test", Header: "Card"}
	var saved []domain.CardStatistics

	m := testModelWithSave(t, "# Card\n`answer`", func(s *session.Session) error {
		saved = append(saved, s.Statistics()[id])

		return nil
	})

	m.input.SetValue("wrong")
	press(m, tea.KeyEnter)
	press(m, tea.KeyEnter)

	wantSaved := []domain.CardStatistics{{Shows: 1, IncorrectAnswers: 1}}
	if diff := cmp.Diff(wantSaved, saved); diff != "" {
		t.Fatalf("saves before the summary is rendered (-want +got):\n%s", diff)
	}

	press(m, tea.KeyEnter)
	s := m.practice.Session()
	if s.Done() || s.Statistics()[id].Shows != 2 {
		t.Fatal("retry must record its first show during the update")
	}

	m.View()
	if len(saved) != 1 || s.Statistics()[id].Shows != 2 {
		t.Fatal("retry and rendering must leave the checkpoint and show count unchanged")
	}
}
