# Bordered terminal UI and semantic color scheme

Canon D uses Bubble Tea for terminal interaction, Bubbles for text input and scrolling, and Lip Gloss for styling. The UI presents the card's context together, separates it from answer entry with rounded panels, and assigns colors by semantic role. This record describes the current implementation as of 2026-10-28.

Folder selection and per-card source deck names were added on 2026-11-02.

## Deck selection

With `--decks DIR`, the TUI begins at `Select Decks`, showing checkboxes, filenames,
card counts, and the number of selected decks. No decks start selected. Empty or
unreadable decks remain visible but disabled, with their reasons. Up/Down move the
cursor, Space toggles a usable deck, and Enter starts only after a deck is selected.
Page Up/Down move by a page. The list scrolls to keep the cursor visible, while the
title, selection count, and keyboard hints remain fixed. The list panel uses the
existing border style; the focused row uses the active style and a `>` marker.
Disabled rows use `[-]` and muted text.

Deck contents are loaded once before selection. Starting practice uses that same
snapshot. The [multi-deck record](0004-multi-deck-learning.md) describes discovery and
combined-card selection. The minimum terminal size and Ctrl+C behavior also apply
to the selection screen.

## Screen layout

The TUI runs in the terminal's alternate screen. During practice, it renders:

1. The current card's source deck name and combined-round card number above the panels.
2. A rounded card panel containing the hierarchical card heading and a scrollable body. A horizontal separator joins the side borders below the heading; both the heading and separator stay fixed while the body scrolls.
3. A rounded answer panel containing the input or continuation prompt, followed by the answer counter, reading status, or feedback.
4. Keyboard hints below the panels.

Panels span the terminal width and have thin borders with no added interior padding. At width `W` and height `H`, the card viewport is `max(1, W-2)` columns by `max(1, H-10)` rows; the input width is `max(1, W-4)`. Titles, status, and hints are truncated with an ellipsis when necessary. Card content wraps within the viewport.

The minimum supported size is 20 columns by 11 rows. Below that size, a resize message replaces the layout and practice/selection key handling is suspended. Ctrl+C remains available. Resizing rebuilds the viewport content and brings the active answer's starting row into view. Refreshing after submission or continuation also follows the active answer. Page Up and Page Down allow manual scrolling; changing cards resets scroll position.

The completion screen uses one rounded panel containing totals and, when needed, repeat/quit choices. Its keyboard hints remain below the panel.

Before receiving the terminal size, the UI displays a waiting message. A card's
first presentation at a supported size records one show; repeated redraws, scrolling,
resizing, and feedback updates do not add shows. Starting a retry records another
show when its first card becomes visible. Reading cards also record shows.

## Card rendering and controls

Unrevealed answers appear as `[1: ???]`, `[2: ???]`, and so on, numbered within each card. The current blank uses the active style. Submitting reveals the expected answer with correct or incorrect styling; other answers remain hidden until submitted. Reading cards display their text without an answer field.

Rendering removes backticks, expands each tab into four spaces, and filters control characters. This is display processing, not a Markdown renderer: other Markdown markers remain literal. Source formatting and expected answers stay in the parsed model, as described in the [parsing record](0001-deck-syntax-and-parsing.md).

| Control | Behavior |
|---|---|
| Enter | Submit an answer, acknowledge feedback, or advance a reading card |
| Page Up / Page Down | Scroll the card body |
| Up / Down / Tab / Shift+Tab | Toggle repeat/quit selection on the summary |
| Enter on summary | Activate the selected choice, or quit if there are no misses |
| Ctrl+C | Save current practice statistics, then quit from any screen |

The text input is focused when practice starts and after continuing or repeating,
and uses a virtual cursor. Ordinary letters, including `q`, remain answer input
rather than quit shortcuts. The [session](0002-user-session.md) owns answer matching
and round transitions.

Completing a round saves its cumulative statistics before the summary is shown.
Ctrl+C also saves partial-card results, including an answer awaiting feedback
acknowledgement. Quitting from deck selection writes no statistics. Save failures
stop the TUI and return an error for the executable to report. The
[statistics record](0005-saved-answer-totals.md) defines file location and totals.

The shared practice coordinator owns submission versus continuation, retry
transitions, checkpoint timing, and the first save failure. The terminal adapter
owns key mapping, display eligibility, summary selection, input focus, scrolling,
and rendering. Rendering reads session state; practice mutations go through the
coordinator. Its transition results determine input and scroll resets. Saves remain
synchronous, and a save failure blocks further practice actions and show recording.

## Color scheme

`ColorScheme` defines five `color.Color` fields. `DefaultColorScheme` supplies one terminal-palette scheme; styles are built when the UI model is constructed and reused by the input, card renderer, panels, and summary.

| Role | Default palette index | Applied to |
|---|---|---|
| `Border` | 8, gray | All card, answer, and summary borders, including the card header separator |
| `Active` | 6, cyan | Current blank, selected summary choice, input prompt and cursor |
| `Muted` | 8, gray | Keyboard hints, placeholder and suggestions, answer counter, reading status |
| `Correct` | 2, green | Correct revealed answers and feedback |
| `Incorrect` | 1, red | Incorrect revealed answers and feedback |

These indices use the user's terminal palette; their exact appearance depends on that palette. Ordinary card text, typed answers, headings, progress, and backgrounds inherit terminal defaults. Focused and blurred input states use the same role assignments.

Color supplements existing indicators: active blanks and selected choices use bold reverse video, incorrect answers and feedback use underlining, summary selection retains its `>` marker, and feedback explicitly says `Correct` or `Incorrect`. The scheme is defined in code. There is one default instance and no scheme flag, configuration file, runtime switch, or separate panel-specific color roles.

## Implementation

- [UI model, rendering, sizing, and controls](../../internal/tui/model.go)
- [Practice lifecycle coordinator](../../internal/practice/practice.go)
- [Practice lifecycle tests](../../internal/practice/practice_test.go)
- [Color roles and derived styles](../../internal/tui/colors.go)
- [Interaction, scrolling, resize, and layout tests](../../internal/tui/model_test.go)
- [Scheme propagation tests](../../internal/tui/colors_test.go)
