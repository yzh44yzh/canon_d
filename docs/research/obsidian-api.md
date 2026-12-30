# Obsidian plugin architecture

[Question 19](https://github.com/yzh44yzh/canon_d/issues/19) ·
[Wayfinder map](https://github.com/yzh44yzh/canon_d/issues/18)

A single TypeScript plugin can use Obsidian's public API for both entry points.
Keep deck parsing and practice independent of Obsidian. The plugin supplies Markdown
and source paths, and an ItemView presents practice. These are recommendations
based on the API, pending device tests.

## Commands and dedicated tab

1. In Plugin.onload register the view factory with registerView and expose deck
   selection and active-note practice via addCommand. Register early so restored
   tabs can be constructed. Keep startup free of deck reads.
   [Plugin API][plugin]
2. In the active-note command's checkCallback, require a non-null
   `workspace.getActiveViewOfType(MarkdownView)?.file`. Only check availability
   when checking is true. Recheck and capture the file before switching tabs on
   execution. getActiveFile alone can return the previous file while practice
   has focus. [Command checks][command] · [Workspace lookup][workspace]
3. Look for an existing practice leaf with getLeavesOfType. Otherwise call
   `getLeaf('tab')` and await `leaf.setViewState({type: practiceType})`.
   Await revealLeaf before accessing the view, then verify its type. This handles
   deferred views. The promise contract is documented from 1.7.2, a candidate
   minimum app version for this design. Serialize concurrent opens to avoid
   duplicate tabs. [Tab creation][tab] · [Leaf state][leaf] · [Reveal][workspace]
4. Build the UI in onOpen. In onClose discard pending render results and release
   view-specific resources. Use the owning component's registerEvent,
   registerDomEvent and registerInterval for automatic cleanup on unload.
   Repeatedly closing a tab must leave no active practice listeners.
   [View lifecycle][view] · [Component cleanup][component]

## Finding decks

Resolve a configured vault-relative folder with getFolderByPath. Treat vault root
as an explicit choice and report missing folders separately from empty folders.
Filter getMarkdownFiles by a folder boundary, e.g. `file.path.startsWith("Go/")`
includes Go/Types/A.md and excludes Goals/A.md. Show relative paths to distinguish
duplicate names. Recursive discovery applies to the plugin, leaving the
[existing TUI contract](../adr/0004-multi-deck-learning.md) intact.
[Folder lookup][folder] · [Markdown listing][vault]

Start with discovery on demand and cachedRead for read-only snapshots. Report
failed reads per file. Decide separately whether unsaved editor text must be
included. If caching the list, register vault create, modify, rename and delete
listeners inside workspace.onLayoutReady to avoid initial create events. Invalidate
on folder moves too. [Reads][read] · [Vault events][vault] · [Layout][layout]

## Mobile limits and verification

Set `isDesktopOnly: false`. Avoid Node and Electron dependencies throughout the
bundle and desktop-only popout windows. Desktop mobile emulation helps check
layout. Obsidian documents remote inspection on Android and iOS.
[Mobile development][mobile] · [Window restrictions][tab]

Proposed checks on desktop, Android and iOS, still untested:

- Open from editing and reading views. Confirm the command is unavailable on
  non-note tabs. Repeat commands, restore a workspace and disable/re-enable.
- Move a nested folder, delete a selected file and measure discovery on a large
  vault. Check the picker after backgrounding and resuming.
- On devices, rotate with the keyboard open. Test composition, Enter, focus
  after feedback, back navigation and whether the answer remains visible.

[plugin]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L6940-L6983
[command]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L2780-L2811
[workspace]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L10585-L10636
[tab]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L10466-L10498
[leaf]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L10885-L10892
[view]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L10117-L10187
[component]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L2900-L2980
[folder]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L9882-L9889
[vault]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L10078-L10115
[read]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L9940-L9957
[layout]: https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts#L10385-L10393
[mobile]: https://docs.obsidian.md/Plugins/Getting+started/Mobile+development
