# Saved card statistics

Canon D keeps cumulative card statistics
per card so practice results survive between runs. Results belong to the deck
folder, allowing single-deck and multi-deck practice to share history.

## Confirmed decisions

- Store results in `.canon_d.csv` in the folder supplied to `--decks`, or the
  parent folder of the file supplied to `--deck`.
- Create the file if absent; otherwise update its existing data.
- Keep one row per card identity: source deck filename plus full hierarchical
  card header. Renaming either starts a new history entry.
- For now, duplicate identities share one statistics row while remaining separate
  occurrences during practice.
- Store the number of shows in addition to correct and incorrect answer totals.
  Create a row when the card is first shown, including reading cards. Preserve
  existing rows for cards that have been removed or renamed.
- Count a show once when a card first becomes visible during practice. A retry
  presentation counts again. Redrawing, scrolling, resizing, revealing answers,
  and acknowledging feedback do not add shows. An undersized terminal delays the
  show until the card becomes visible. Quitting immediately after presentation
  retains that show at the next save.
- Accumulate correct and incorrect submitted answers across runs and retry
  rounds. A card with two correct answers and one incorrect answer adds two to
  its correct total and one to its incorrect total. Acknowledging feedback
  does not count as an answer. Completing a reading card with Enter adds one to
  its correct total. Viewing, scrolling, and quitting without completing the
  reading add no correct answer. Repeated card occurrences each count once.
- Keep the existing CSV format. Existing shows-only history remains unchanged:
  it cannot distinguish completed readings from abandoned ones. A reading card
  with zero answer totals retains new-card priority until its next completion.
- Save after each completed round, including retries, and on Ctrl+C. Early exit
  includes submitted answers on an unfinished card. Forced termination can lose
  changes since the last save.
- Invalid existing CSV data stops startup. A failed save stops practice
  with a clear error and preserves the previously saved file. Successful saves
  replace the file atomically.
- Refuse a second concurrent run using the same history file. Runs using different
  deck folders can proceed independently.

## Mobile history

The Android app resolves Fyne's app-private root at startup, requires a `file:` URI,
creates a separate `statistics` directory, and opens the same `history.Store` there.
Mobile history is independent of the terminal history: there is no migration, import,
export, account, network service, external-storage access, or second active writer.
The five-column CSV, validation, cumulative merge, locking, atomic replacement, and
file sync remain unchanged. The app passes `InitialStatistics()` to new practice
rounds, saves cumulative current-run results synchronously at completed rounds and
on Quit, and closes its one store after the final checkpoint. Finalization is guarded
so a second close callback cannot checkpoint or close again. A checkpoint error is
shown as `Save failed`; a close error is shown separately as `Could not close
statistics`. Either error keeps the failure visible, blocks a successful exit, and is
never silently retried or cleared. An invalid startup file or a rejected save stops
the operation without rewriting previous data. After a successful final checkpoint the
window leaves through the Fyne mobile driver's `GoBack`, because closing the last window
makes the mobile driver drop every event and freeze; desktop drivers close the window.

Restart restores totals, not card or answer positions. Android backgrounding calls
the same synchronous, idempotent checkpoint through Fyne's exited-foreground hook,
with the stopped hook as a secondary safety net; foreground never checkpoints.
Uninstall, clearing app data, process death after the last checkpoint, and power
loss carry no stronger guarantee than the existing store provides. Parent-directory
synchronization and kill-time lock release are not claimed.

## CSV format

Use one header row and these five columns:

```csv
deck,card_header,shows,correct_answers,incorrect_answers
```

The deck is the filename including its extension. The card header is the full
hierarchical header used for card identity. Counters are cumulative nonnegative
integers. CSV quoting preserves commas, quotes, and other text in names and headers.

## Implementation

The design was confirmed before implementation.

- [Session statistics](../../internal/session/statistics.go) track shows and answer
  totals without accessing files.
- [History storage](../../internal/history/store.go) holds an exclusive lock on
  `.canon_d.csv.lock` for the duration of the run. The lock file remains in place;
  closing its handle releases the operating-system lock.
- [CSV storage](../../internal/history/csv.go) reads existing totals and writes rows
  sorted by deck and header. Each save combines original totals with cumulative
  results from the current run, so repeated checkpoints do not double-count.
  Unchanged results do not rewrite the file. A run with no shows creates no CSV.
- A temporary file in the same folder is written, flushed, synced, and closed before
  replacing the CSV. Failed saves preserve the previously saved CSV and clean up
  the temporary file. Counter overflow is an error.
- Before creating the temporary file, validate every merged row with the same
  identity and answer/show consistency rules used when loading. Reject the entire
  save on the first invalid row in sorted deck/header order. Preserve identities
  exactly, all previous file bytes, and the startup snapshot. A successful save
  must remain readable by the history store. The
  [history validation record](0008-history-csv-validation.md) defines save diagnostics
  and the failure policy for permissively parsed identities that cannot be stored.
- Loading requires the exact CSV header, five fields per row, unsigned integer
  counters, and unique card identities. Malformed data stops startup without
  rewriting the file. [History CSV validation](0008-history-csv-validation.md)
  defines the confirmed identity rules, counter consistency, and diagnostics.
- [The terminal adapter](../../internal/tui/model.go) reports display eligibility
  and translates keys into semantic practice actions. The shared
  [practice coordinator](../../internal/practice/practice.go) sequences session transitions,
  records eligible presentations, and invokes the injected save function at round
  completion and on Ctrl+C. Checkpoints are synchronous: a completed-round action
  returns only after saving, before the summary is shown. The coordinator retains
  the first save failure and blocks subsequent actions, shows, and saves.
- The CLI still owns history opening, validation, and lock release, and reports
  failures after the terminal UI exits. Deck discovery and selection retain their
  existing owners. The coordinator starts with an existing session and performs no
  file access itself.
- [Coordinator tests](../../internal/practice/practice_test.go) exercise lifecycle decisions
  without terminal messages. [TUI statistics tests](../../internal/tui/statistics_test.go)
  retain visibility and key-mapping checks plus a real-history partial-card save.
- [Mobile app-private history adapter](../../internal/mobile/history.go) resolves the
  Fyne root and opens one store. [The mobile window](../../internal/mobile/window.go)
  passes the startup snapshot to practice and closes the store once on Quit.
  [Android startup](../../cmd/android/main.go) owns that store and reports failures.

For example, after a card with two answers is shown and receives one correct and
one incorrect answer, its row can be:

```csv
deck,card_header,shows,correct_answers,incorrect_answers
database.md,SQL / Isolation,1,1,1
```

A retry with both answers correct changes those totals to `2,3,1`.

## Deferred interviews

Explicit validation is recorded in [deck validation](0007-deck-validation.md), and
startup history checks are recorded in
[history CSV validation](0008-history-csv-validation.md). Normal practice continues
to use permissive deck parsing; changes to invalid-deck behavior during practice
remain outside these decisions.
