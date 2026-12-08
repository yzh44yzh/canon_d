package practice_test

import (
	"errors"
	"testing"
	"testing/synctest"

	domain "com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/practice"
	"com.github.yzh44yzh/canon_d/internal/session"
	"github.com/google/go-cmp/cmp"
)

func TestNoSessionHasNoEffects(t *testing.T) {
	p := practice.New(func(*session.Session) error {
		t.Error("practice without a session must not save")

		return nil
	})

	p.Present(true)
	p.Checkpoint()
	p.Quit()
	advanced, repeated := p.Advance(""), p.Repeat()
	if advanced != practice.Unchanged || repeated != practice.Unchanged {
		t.Fatalf("no session: Advance = %v, Repeat = %v", advanced, repeated)
	}

	if p.Session() != nil || p.AcceptingAnswer() || p.Err() != nil {
		t.Fatal("practice without a session must remain idle")
	}

	s := testSession(t, "# Card\nReading")
	p.Start(s)
	p.Present(true)

	if p.Session() != s || len(s.Statistics()) != 1 {
		t.Fatal("selecting a session must enable presentation recording")
	}
}

func TestPresentRecordsOnlyTheCurrentEligibleCard(t *testing.T) {
	p := startPractice(t, "# First\nReading\n# Second\nReading", nil)
	s := p.Session()
	first := domain.CardIdentity{Deck: s.DeckName(), Header: s.Card().Header.Show()}

	if len(s.Statistics()) != 0 {
		t.Fatal("starting practice must leave presentation to the adapter")
	}

	p.Present(true)
	if got := p.Advance(""); got != practice.CardAdvanced {
		t.Fatalf("Advance = %v, want CardAdvanced", got)
	}

	p.Present(false)
	want := map[domain.CardIdentity]domain.CardStatistics{
		first: {Shows: 1, CorrectAnswers: 1},
	}
	if diff := cmp.Diff(want, s.Statistics()); diff != "" {
		t.Fatalf("advancing to a hidden card (-want +got):\n%s", diff)
	}

	second := domain.CardIdentity{Deck: s.DeckName(), Header: s.Card().Header.Show()}
	p.Present(true)
	p.Present(true)
	want[second] = domain.CardStatistics{Shows: 1}
	if diff := cmp.Diff(want, s.Statistics()); diff != "" {
		t.Fatalf("presenting the next card (-want +got):\n%s", diff)
	}

	if got := p.Advance(""); got != practice.RoundCompleted || p.Err() != nil {
		t.Fatalf("round with nil saver: Advance = %v, Err = %v", got, p.Err())
	}
}

func TestCheckpointAndQuitSaveTheSamePartialResults(t *testing.T) {
	var saved []map[domain.CardIdentity]domain.CardStatistics

	p := startPractice(t, "# Card\n`one` and `two`", func(s *session.Session) error {
		saved = append(saved, s.Statistics())

		return nil
	})

	p.Present(true)
	p.Advance("one")

	p.Checkpoint()
	p.Quit()

	want := map[domain.CardIdentity]domain.CardStatistics{
		{Deck: "test.md", Header: "Card"}: {Shows: 1, CorrectAnswers: 1},
	}
	expected := []map[domain.CardIdentity]domain.CardStatistics{want, want}
	if diff := cmp.Diff(expected, saved); diff != "" {
		t.Fatalf("checkpoint and quit saves (-want +got):\n%s", diff)
	}

	if p.Session().Done() || !p.Session().AwaitingContinue() || p.Err() != nil {
		t.Fatal("checkpoints must leave the unfinished card in feedback")
	}
}

func TestAdapterSerializesInspectionAndActionsWithCheckpoint(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		adapterLock := make(chan struct{}, 1)
		saving := make(chan struct{})
		finishSave := make(chan struct{})
		want := errors.New("save failed")
		p := startPractice(t, "# Card\nReading", func(s *session.Session) error {
			if !s.Done() {
				t.Error("round must be complete when the saver runs")
			}

			close(saving)
			<-finishSave

			return want
		})

		p.Present(true)

		advanceResult := make(chan practice.Transition, 1)
		go func() {
			adapterLock <- struct{}{}
			defer func() { <-adapterLock }()
			advanceResult <- p.Advance("")
		}()

		<-saving

		inspected := make(chan error, 1)
		go func() {
			adapterLock <- struct{}{}
			defer func() { <-adapterLock }()

			if !p.Session().Done() || p.Repeat() != practice.Unchanged {
				t.Error("save failure must leave the round complete")
			}

			inspected <- p.Err()
		}()

		synctest.Wait()
		select {
		case got := <-advanceResult:
			t.Errorf("Advance returned %v before the save finished", got)
		default:
		}

		select {
		case <-inspected:
			t.Error("the adapter inspected the session before the save finished")
		default:
		}

		close(finishSave)
		if got := <-advanceResult; got != practice.RoundCompleted {
			t.Errorf("Advance = %v, want RoundCompleted", got)
		}

		if got := <-inspected; !errors.Is(got, want) {
			t.Errorf("Err = %v, want %v", got, want)
		}
	})
}
