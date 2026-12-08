package practice_test

import (
	"errors"
	"testing"

	domain "com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"com.github.yzh44yzh/canon_d/internal/practice"
	"com.github.yzh44yzh/canon_d/internal/session"
	"github.com/google/go-cmp/cmp"
)

func testSession(t *testing.T, content string) *session.Session {
	t.Helper()

	s, err := session.NewSession(parser.MakeDeck("test.md", content), 10, nil)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func startPractice(t *testing.T, content string, save practice.SaveFunc) *practice.Coordinator {
	t.Helper()

	p := practice.New(save)
	p.Start(testSession(t, content))

	return p
}

func TestPracticeQuitSavesUnfinishedCard(t *testing.T) {
	var saved []map[domain.CardIdentity]domain.CardStatistics
	p := startPractice(t, "# Card\n`one` and `two`", func(s *session.Session) error {
		saved = append(saved, s.Statistics())

		return nil
	})

	p.Present(false)
	if len(p.Session().Statistics()) != 0 {
		t.Fatal("hidden cards must not count as shows")
	}

	p.Present(true)
	p.Present(true)
	if got := p.Advance("one"); got != practice.AnswerSubmitted {
		t.Fatalf("submission transition: %v", got)
	}

	if len(saved) != 0 || !p.Session().AwaitingContinue() {
		t.Fatal("submission must await acknowledgement without saving")
	}

	p.Quit()
	want := []map[domain.CardIdentity]domain.CardStatistics{
		{{Deck: "test.md", Header: "Card"}: {Shows: 1, CorrectAnswers: 1}},
	}
	if diff := cmp.Diff(want, saved); diff != "" {
		t.Fatalf("partial checkpoint (-want +got):\n%s", diff)
	}
}

func TestPracticeCompletedAndRetryCheckpoints(t *testing.T) {
	var saved []map[domain.CardIdentity]domain.CardStatistics
	p := startPractice(t, "# Card\n`answer`", func(s *session.Session) error {
		if !s.Done() {
			t.Fatal("round checkpoint must follow completion")
		}

		saved = append(saved, s.Statistics())

		return nil
	})

	p.Present(true)
	if got := p.Repeat(); got != practice.Unchanged {
		t.Fatal("unfinished rounds cannot repeat")
	}

	p.Advance("wrong")
	if got := p.Advance(""); got != practice.RoundCompleted || len(saved) != 1 {
		t.Fatal("round completion must checkpoint before returning")
	}

	p.Present(true)
	if got := p.Advance(""); got != practice.Unchanged || len(saved) != 1 {
		t.Fatal("completed rounds must not advance or checkpoint again")
	}

	if got := p.Repeat(); got != practice.RetryStarted || len(saved) != 1 {
		t.Fatal("retry must restart missed cards without a checkpoint")
	}

	p.Present(true)
	p.Present(true)
	p.Advance("answer")
	if got := p.Advance(""); got != practice.RoundCompleted || len(saved) != 2 {
		t.Fatal("retry completion must checkpoint before returning")
	}

	if got := p.Repeat(); got != practice.Unchanged {
		t.Fatal("a round without misses cannot repeat")
	}

	p.Quit()
	id := domain.CardIdentity{Deck: "test.md", Header: "Card"}
	want := []map[domain.CardIdentity]domain.CardStatistics{
		{id: {Shows: 1, IncorrectAnswers: 1}},
		{id: {Shows: 2, CorrectAnswers: 1, IncorrectAnswers: 1}},
		{id: {Shows: 2, CorrectAnswers: 1, IncorrectAnswers: 1}},
	}
	if diff := cmp.Diff(want, saved); diff != "" {
		t.Fatalf("cumulative checkpoints (-want +got):\n%s", diff)
	}
}

func TestPracticeReportsAcknowledgementAndCardAdvancement(t *testing.T) {
	p := startPractice(t, "# Card\n`one` and `two`", nil)
	p.Present(true)
	p.Advance("one")
	if p.AcceptingAnswer() {
		t.Fatal("typing must be disabled during feedback")
	}

	got := p.Advance("ignored")
	if got != practice.FeedbackAcknowledged || !p.AcceptingAnswer() {
		t.Fatal("acknowledgement must expose the next answer without submitting it")
	}

	if p.Session().AnswerIndex() != 1 || p.Session().AwaitingContinue() {
		t.Fatal("acknowledgement must advance exactly one answer")
	}

	p = startPractice(t, "# One\nReading\n# Two\nMore reading", nil)
	p.Present(true)
	if p.AcceptingAnswer() || p.Advance("") != practice.CardAdvanced {
		t.Fatal("reading cards must advance without answer submission")
	}

	p.Present(true)
	if got := p.Advance(""); got != practice.RoundCompleted {
		t.Fatalf("last reading card must complete the round: %v", got)
	}

	for _, total := range p.Session().Statistics() {
		if total != (domain.CardStatistics{Shows: 1, CorrectAnswers: 1}) {
			t.Fatalf("reading card statistics: %+v", total)
		}
	}
}

func TestPracticeSaveFailureBlocksFurtherActions(t *testing.T) {
	for _, completed := range []bool{false, true} {
		name := "partial quit"
		if completed {
			name = "round completion"
		}

		t.Run(name, func(t *testing.T) {
			want := errors.New("disk unavailable")
			calls := 0
			p := startPractice(t, "# Card\n`answer`", func(*session.Session) error {
				calls++

				return want
			})

			if p.Err() != nil {
				t.Fatal("practice must start without a checkpoint error")
			}

			if completed {
				p.Present(true)
				p.Advance("wrong")
				got := p.Advance("")
				if got != practice.RoundCompleted || !p.Session().Done() {
					t.Fatalf("round did not stay complete: %v", got)
				}
			} else {
				p.Quit()
			}

			before := p.Session().Statistics()
			original := p.Session()
			p.Present(true)
			advanced, repeated := p.Advance("answer"), p.Repeat()
			if advanced != practice.Unchanged || repeated != practice.Unchanged {
				t.Fatal("failed practice must reject further transitions")
			}

			p.Start(testSession(t, "# Other\nReading"))
			p.Checkpoint()
			p.Quit()
			if !errors.Is(p.Err(), want) || calls != 1 || p.Session() != original {
				t.Fatal("failure must block saves and session replacement")
			}

			if p.AcceptingAnswer() {
				t.Fatal("failed practice must disable answer input")
			}

			if diff := cmp.Diff(before, p.Session().Statistics()); diff != "" {
				t.Fatalf("failed practice changed statistics: %s", diff)
			}
		})
	}
}
