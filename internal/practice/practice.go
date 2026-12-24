package practice

import "com.github.yzh44yzh/canon_d/internal/session"

// SaveFunc synchronously saves the session's cumulative practice results.
type SaveFunc func(*session.Session) error

// Coordinator sequences session transitions and checkpoints.
// The adapter must serialize all calls, including session inspection and saving,
// on its event loop or under the same lock. Rendering only reads session state.
type Coordinator struct {
	session *session.Session
	save    SaveFunc
	err     error
}

// Transition describes the outcome of an advance or repeat action.
type Transition uint8

const (
	Unchanged Transition = iota
	AnswerSubmitted
	FeedbackAcknowledged
	CardAdvanced
	RoundCompleted
	RetryStarted
)

// New creates a coordinator before a session is selected. A nil save is a no-op.
func New(save SaveFunc) *Coordinator {
	return &Coordinator{save: save}
}

// Session returns the current session for inspection within the adapter's serialized scope.
func (p *Coordinator) Session() *session.Session { return p.session }

// Err returns the first checkpoint error, if any.
func (p *Coordinator) Err() error { return p.err }

// Start installs a session if practice has no checkpoint error.
func (p *Coordinator) Start(s *session.Session) {
	if p.err == nil {
		p.session = s
	}
}

// Present records an eligible card presentation. Call it after an action and before
// rendering the resulting view, using the adapter's current display eligibility.
func (p *Coordinator) Present(visible bool) {
	if visible && p.session != nil && p.err == nil {
		p.session.RecordShow()
	}
}

// AcceptingAnswer reports whether practice is ready for answer input.
func (p *Coordinator) AcceptingAnswer() bool {
	return p.err == nil && p.session != nil && !p.session.Done() &&
		!p.session.AwaitingContinue() && p.session.AnswerCount() > 0
}

// Advance submits an answer or continues the current card, saving on round completion.
func (p *Coordinator) Advance(answer string) Transition {
	if p.err != nil || p.session == nil || p.session.Done() {
		return Unchanged
	}

	if p.AcceptingAnswer() {
		p.session.Submit(answer)

		return AnswerSubmitted
	}

	before := p.session.CardIndex()
	p.session.Continue()
	if p.session.Done() {
		p.Checkpoint()

		return RoundCompleted
	}

	if p.session.CardIndex() != before {
		return CardAdvanced
	}

	return FeedbackAcknowledged
}

// Repeat starts a retry round for missed cards without saving.
func (p *Coordinator) Repeat() Transition {
	if p.err != nil || p.session == nil || !p.session.Done() || p.session.MissedCount() == 0 {
		return Unchanged
	}

	p.session.Repeat()

	return RetryStarted
}

// EndSession checkpoints progress and returns to selection only on success.
func (p *Coordinator) EndSession() {
	p.Checkpoint()
	if p.err == nil {
		p.session = nil
	}
}

// Quit checkpoints partial-card results as well as completed rounds.
func (p *Coordinator) Quit() {
	p.Checkpoint()
}

// Checkpoint saves current results without changing the session.
func (p *Coordinator) Checkpoint() {
	if p.err == nil && p.session != nil && p.save != nil {
		p.err = p.save(p.session)
	}
}
