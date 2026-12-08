# Repository Guidelines

## Project Structure & Module Organization

Canon D is a Go terminal and Fyne Android flashcard trainer. The entry points are
`cmd/tui/main.go` and `cmd/android/main.go`.
Internal packages have distinct responsibilities:

- `internal/model/` defines decks, cards, and their formatting-preserving line structure.
- `internal/parser/` parses Markdown into model types while preserving formatting.
- `internal/session/` owns answer checking, practice rounds, and shuffled retries using model types.
- `internal/tui/` handles Bubble Tea rendering and input using a session.
- `internal/mobile/` adapts shared practice to the Fyne UI.

Keep domain behavior separate from rendering. Parser, session, and TUI tests live beside their packages.

When changing parsing, answer handling, or rendering, read the corresponding behavior record:

- [Deck syntax and parsing](docs/adr/0001-deck-syntax-and-parsing.md)
- [Sessions, answer checking, and retries](docs/adr/0002-user-session.md)
- [UI layout, controls, and colors](docs/adr/0003-ui-and-color-scheme.md)

`decks/` contains Markdown learning material and the read-only Android embedding in
`embed.go`. `README.md` and `README.ru.md` provide English and Russian documentation;
update both when changing documented behavior.

## Build, Test, and Development Commands

Use Go 1.25.0 or later. Run commands from the repository root:

- `make compile`: build `canon_d`.
- `make run`: build and run the TUI with `decks/golang.md`.
- `make check`: check Go formatting, 100-column lines, and local documentation links.
- `make test`: run `make check`, all Go tests, then `go vet ./...`.
- `go run ./cmd/tui --deck ./decks/network.md --limit 5`: run the TUI directly.
- `go run ./cmd/android`: run the Fyne app in a development window.
- `go test ./internal/parser -run TestPreserveFormatting -v`: run a focused parser test.
- `gofmt -w cmd/*/*.go internal/*/*.go decks/*.go`: format Go source.

The TUI validates limits and empty decks.

## Coding Style & Naming Conventions

Use `gofmt` and tabs. Use MixedCaps for exported identifiers, mixedCaps for unexported identifiers, and lowercase package names. Follow existing error-return patterns. The static check is `go vet`; there is no separate linter configuration.

- Go code lines, including tests, must be at most 100 columns with eight-column tab stops.
- Logical blocks inside functions must be separated by a blank line.

## Testing Guidelines

Use Go's `testing` package and `github.com/google/go-cmp/cmp` for structured comparisons. Place tests in adjacent `*_test.go` files, with `TestXxx` names and table-driven subtests where useful. Cover formatting preservation, answer matching, retry rounds, and TUI transitions when changing those behaviors. No coverage threshold is configured. Run `make test` before submitting code changes.

## Deck Format

Markdown headings delimit cards and establish their hierarchy. Inline backticks mark hidden answers; nonempty fenced-code lines become individual answers. Empty cards are skipped. The parser retains whitespace and fences and treats headings inside fences as code.

## Commit & Pull Request Guidelines

History uses short, imperative subjects such as `shuffle Deck and limit cards` and `move modules to internal package`, without a mandatory prefix. Keep commits focused. Pull requests should explain the behavior change, link a relevant issue when available, and list validation commands and results. Include a sample terminal session for changes to prompts or answer feedback.

## Agent skills

### Issue tracker

Issues and specs are tracked in GitHub Issues for `yzh44yzh/canon_d`. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical triage roles use their default label strings. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` at the repo root and ADRs in `docs/adr/`. See `docs/agents/domain.md`.
