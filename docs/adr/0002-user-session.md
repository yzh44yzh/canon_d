# User sessions, shuffled retries, and saved statistics

A `Session` owns round state independently of UI rendering. It checks answers and
builds retry rounds from missed card occurrences. Terminal and Fyne adapters translate
user input into actions on the shared practice coordinator, which sequences session
operations and checkpoints. Adapters serialize practice actions, session inspection,
and synchronous saves on their event loop or under one lock. Rendering, widgets, and
file access remain outside the session.

## Starting a round

The executable requires either `--deck FILE` or `--decks DIR` and accepts `--limit`,
defaulting to 10. The two input flags are mutually exclusive. A single-file run
starts practice directly; a folder run first opens [deck selection](0004-multi-deck-learning.md).
File-reading errors in single-file mode, missing inputs, nonpositive limits, and
inputs with no usable decks stop startup with an error.

`NewSession` copies the deck's card occurrences, generates a weighted random order,
and selects `min(limit, card count)` cards. It does not reorder the source deck.
Random sampling uses `math/rand/v2`; an oversized positive limit uses all available
cards in their weighted order.

`NewSession` delegates to `NewMultiSession`, which combines the selected decks into
card occurrences carrying their source deck names. It orders them before applying one
global limit, with no per-deck quota or content deduplication. The source decks are
not reordered. Both constructors accept the saved statistics snapshot; priority is
defined in the [weighted-selection record](0006-priority-weighted-card-selection.md).
Missing history and zero answer totals receive new-card priority. Source names
remain attached through retry rounds, while counters and completion totals describe
the combined round.

A round tracks its selected cards, current card and answer positions, per-answer results for the current card, whether feedback is awaiting acknowledgement, and completed card occurrences that were missed. Answers are extracted from hidden line parts in line and part order.

## Answer lifecycle

1. `Submit` compares the input with the current expected answer. Both strings pass through `strings.TrimSpace`; the remaining text must match exactly. Matching is case-sensitive and preserves internal whitespace differences.
2. The result is recorded immediately. The expected answer becomes available for display, and the session waits for acknowledgement. Submission does not advance the answer position.
3. `Continue` acknowledges feedback and advances to the next answer. Previous results remain available until the card ends.
4. After the final answer is acknowledged, the session records the card as missed if any answer was incorrect, advances to the next card, and resets answer state.

`Submit` has no effect during feedback, on reading cards, or after the round is complete. `Continue` cannot skip an unanswered answer. A reading card has no hidden parts and completes with one `Continue`, recording
one correct answer without becoming missed. Merely showing a reading card or
quitting while it is open records no correct answer. Operations after completion are harmless; `Card` returns an empty card.

The TUI maps Enter to the practice coordinator's advance action. Fyne maps its
Submit/Continue controls and answer-entry submission to the same action. The
coordinator chooses submission while answering, or `Continue` during feedback or on
a reading card. It reports whether an answer was submitted, feedback acknowledged, a
card advanced, or a round completed. Adapters use those results to clear input and
reset scrolling without comparing session positions. They ignore ordinary typing
during feedback. One Enter press, button tap, or entry submission never both submits
and acknowledges an answer.

## Completion and retry rounds

A round is done when its card position reaches its card count. Its summary reports the current round's total cards and missed card occurrences, rather than a count of incorrect answers or a cumulative score.

`Repeat` starts a new round only after completion and only when there are missed cards. It uses those missed occurrences as the new card slice, shuffles them, clears the missed list, and resets card and answer state. The initial limit is not applied again. All answers are hidden again, including previously correct answers on a missed card.

A card occurrence is added once even if several answers were wrong. Identical cards appearing multiple times are tracked separately: if two occurrences were missed, both enter the retry round. No content-based deduplication occurs.

In Fyne, New Session saves progress and returns to deck selection from practice or the summary.

The terminal summary initially selects `Repeat missed` when mistakes exist; the user can repeat or quit. A round without missed cards offers Enter to quit. Repeating can continue until a round has no misses or the user exits.

## Lifetime and boundaries

Round state exists in memory and is not resumed on a later run. Sessions accumulate
per-card shows and answer totals across their initial and retry rounds. Answer
totals include one correct answer per completed reading.
`RecordShow` counts a presentation once; starting a new card or retry resets its
presentation flag. The TUI reports display eligibility to the practice coordinator,
which requests show recording only while practice has no save failure.
`Statistics` returns a copy of this run's cumulative totals, including unfinished
cards. The same deck filename and full hierarchical header share totals, even when
separate card occurrences have that identity.

The [history store](0005-saved-answer-totals.md) merges these totals with prior runs,
without changing answer checking, limits, or retry selection. Saved totals also
inform the initial weighted ordering; current-run results do not alter that order.
The Android app opens one app-private history store, passes its startup statistics
snapshot to new rounds, saves cumulative results at the existing checkpoints, and
closes that store once after the final checkpoint. Fyne's `SetOnExitedForeground`
and `SetOnStopped` callbacks call the shared synchronous `Checkpoint`; the first is
primary and the second is an idempotent safety net. `SetOnEnteredForeground` only
surfaces a sticky error and performs no practice action. Fyne delivers foreground
and background hooks inline and queues stopped onto the same driver loop; the
adapter also serializes its practice operations with one mutex. The app creates no
background goroutines and uses no `fyne.DoAndWait`. A process that survives
backgrounding keeps the same session; a new process restores totals but not card,
answer, or retry positions. Checkpoint
and close errors have distinct plain-text labels; both remain visible and block a
successful exit without retry or reset. Sessions contain no file access or UI
rendering. There are no accounts or scheduling intervals. Terminal input, colors, borders, and scrolling belong to the
[TUI](0003-ui-and-color-scheme.md); Fyne widgets and visibility belong to the mobile
adapter.

## Implementation

- [Session and round transitions](../../internal/session/session.go)
- [Practice actions and checkpoint sequencing](../../internal/practice/practice.go)
- [Answer matching, limits, reading cards, and duplicate occurrence tests](../../internal/session/session_test.go)
- [Cumulative show and answer tracking](../../internal/session/statistics.go)
- [Weighted initial selection](../../internal/session/selection.go)
- [Startup and flags](../../cmd/tui/main.go)
- [TUI input and summary handling](../../internal/tui/model.go)
- [Fyne adapter and semantic controls](../../internal/mobile/window.go)
- [Android app-private history wiring](../../cmd/android/main.go)
