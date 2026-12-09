package mobile

import (
	"maps"
	"testing"

	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"com.github.yzh44yzh/canon_d/internal/session"
	fynetest "fyne.io/fyne/v2/test"
	"github.com/google/go-cmp/cmp"
)

func TestStartupStatisticsArePassedToSession(t *testing.T) {
	want := map[model.CardIdentity]model.CardStatistics{
		{Deck: "a.md", Header: "Card"}: {
			Shows: 3, IncorrectAnswers: 2,
		},
	}
	var received map[model.CardIdentity]model.CardStatistics
	start := func(
		decks []model.Deck, limit int,
		stats map[model.CardIdentity]model.CardStatistics,
	) (*session.Session, error) {
		received = maps.Clone(stats)

		return session.NewMultiSession(decks, limit, stats)
	}

	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\n`answer`\n"),
	}
	u, err := newWindow(fynetest.NewApp(), snapshot, windowOptions{
		start: start, startupStatistics: want,
	})
	if err != nil {
		t.Fatal(err)
	}

	u.selected[0] = true
	u.startPractice("1")
	if diff := cmp.Diff(want, received); diff != "" {
		t.Fatalf("session startup statistics (-want +got):\n%s", diff)
	}

	u.practice.Advance("answer")
	u.practice.Advance("")

	if diff := cmp.Diff(want, received); diff != "" {
		t.Fatalf("current-run results changed startup statistics: %s", diff)
	}
}
