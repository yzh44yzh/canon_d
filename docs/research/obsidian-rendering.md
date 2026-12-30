# Obsidian Markdown rendering for Canon D

[Ticket #21](https://github.com/yzh44yzh/canon_d/issues/21) ·
[Map #18](https://github.com/yzh44yzh/canon_d/issues/18)

**Recommendation.** Parse the source once with Canon D rules. Render a masked
copy of the card with Obsidian. Keep answer checking and feedback in the session.
Use the same masked view for author previews without recording a show.

## Public API and limits

- Await [MarkdownRenderer.render](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L5860-L5869)
  with `(app, maskedBody, container, deckFile.path, child)`. It appends HTML.
  Pass the originating Markdown file's normalized vault path on every retry and
  mixed-deck card, even when another note is active. Relative resolution depends
  on this path. Avoid the deprecated `renderMarkdown` overload.
- Keep multiline blocks together. Obsidian documents [wiki and Markdown links](https://help.obsidian.md/links),
  [image embeds](https://help.obsidian.md/embeds), [callouts](https://help.obsidian.md/callouts)
  and [inline and display math](https://help.obsidian.md/advanced-syntax).
  The renderer signature promises Markdown conversion without guaranteeing
  Reading view interaction parity in a custom tab.
- Test link activation before adding handlers. For custom navigation, resolve
  the file portion with [getFirstLinkpathDest](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L6220-L6234)
  against the deck, treating fragment-only links as local. Keep unresolved links
  inert. [openLinkText](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L10499-L10509)
  can create a missing note. Prefer opening a resolved file in another tab,
  preserving its heading or block target.
- Give each render a fresh container and [child Component](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L2885-L2929)
  via `view.addChild(new Component())`. On replacement remove the old container
  and call `view.removeChild(child)` to unload it. Invalidate pending renders on
  replacement or close. Ignore stale completions and errors, including their
  focus and scroll effects. Parent unload covers remaining children.

## Preventing accidental reveals

[ADR 0001](../adr/0001-deck-syntax-and-parsing.md) defines answers by source
parts, including each nonblank fenced line. HTML code elements cannot recover
these boundaries. [ADR 0002](../adr/0002-user-session.md) permits revealing the
submitted answer while later answers stay hidden. Recommended safeguards follow.

1. Replace entire inline answers including delimiters with numbered, Markdown-safe
   markers such as `⟦1⟧` before invoking the renderer. Preserve source order and
   select markers absent from visible text. Never put unrevealed parts in HTML,
   titles, accessibility labels or hidden DOM. CSS masking leaves copyable text.
2. Display Canon D fences as literal preformatted text with indentation, blank
   lines and one marker per answer. Preserve fence labels as text. Obsidian
   [code block processors](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L7030-L7047)
   can replace a block based on its language. Avoid sending those fences to them.
3. Insert revealed values as text nodes or numbered feedback outside the render.
   An answer containing `![[Note]]` should never expand into a note. Keep the
   original value for grading. Redrawing must [not count another show](../../GLOSSARY.md).
4. If a marker falls inside a link target, image metadata, math or other ambiguous
   syntax, use masked plain text for the affected block before rendering. Fall
   back to the whole masked card if boundaries are uncertain or rendering fails.
   Warn authors when a marker disappears or a folded callout hides the prompt.
   Restrict embeds to resolved images since [note embeds](https://help.obsidian.md/embeds)
   can bring the unmasked deck back into view. Visible clues, linked notes and
   third-party plugins with vault access remain outside this masking guarantee.

## Checks still needed

Obsidian distinguishes [Capacitor mobile and Electron desktop](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L6810-L6876)
and uses different resource URL schemes. Leave image URLs to Obsidian.
No device tests were run. On desktop, Android and iOS, check the following.

- Switch between two decks with identically named relative images and links.
  Verify tap navigation, missing targets, return to practice and correct images.
- Combine a callout, math, two inline answers and a tagged fence. Check marker
  order, copy, accessibility text and feedback after each submission. Test narrow
  screens with the keyboard open and wide equations.
- Advance or close during delayed rendering. Check for stale images, duplicate
  events, lost input focus and extra shows. Repeat with a missing attachment
  and an enabled code block processor.
