# Vault storage and synchronization

[Research question #20](https://github.com/yzh44yzh/canon_d/issues/20) ·
[Plugin map #18](https://github.com/yzh44yzh/canon_d/issues/18)

**Recommendation for discussion.** Keep preferences in plugin settings. For cumulative
statistics, test one immutable Markdown file per checkpoint in a visible vault folder.
Two devices can then record practice offline without editing the same file.

## Storage choices on desktop, Android and iOS

Use vault-relative paths. Mobile lacks [Node and Electron](https://docs.obsidian.md/Plugins/Getting%20started/Mobile%20development).
The [TypeScript API](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts)
identifies `FileSystemAdapter` as desktop-specific.

| Location | Access | Obsidian Sync implications |
| --- | --- | --- |
| Ordinary visible notes | [Vault](https://docs.obsidian.md/Plugins/Vault) provides `getMarkdownFiles`, `cachedRead`, `create` and `process`. | Markdown normally travels with notes. Check folder exclusions and plan limits. For ordinary JSON or CSV enable **Sync all other types** on each device. |
| Hidden files such as `.canon_d.csv` | Hidden folders require the [adapter](https://docs.obsidian.md/Plugins/Vault). | Dot-prefixed paths are excluded except the configuration folder. |
| Plugin folder's `data.json` | [Plugin API](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts) provides `loadData` and `saveData`. Reload via `onExternalSettingsChange` (1.5.7+). | Community plugin sync is opt-in. Check the installed and active plugin options and matching configuration profiles. Different profiles can keep settings separate. |
| Device cache | [App API](https://github.com/obsidianmd/obsidian-api/blob/master/obsidian.d.ts) provides vault-scoped `loadLocalStorage` and `saveLocalStorage` (1.8.7+). | Local storage has no vault file to replicate. Use for rebuildable data only. |

[Sync settings](https://help.obsidian.md/sync/settings) are device-specific. A successful
write means saved locally. [Sync runs only while Obsidian runs](https://help.obsidian.md/sync/faq).
These rules describe Obsidian Sync. Verify inclusion and conflict handling separately
for third-party tools.

## When two devices practice offline

[Vault.process](https://docs.obsidian.md/Plugins/Vault) protects a local read-modify-write.
It cannot serialize offline writers. Under [automatic conflict resolution](https://help.obsidian.md/sync/troubleshoot),
Markdown undergoes a text merge that can duplicate content. Ordinary non-Markdown files
use the latest modification. Plugin settings JSON overlays local keys onto remote keys.
From 1.9.7, users can instead select conflict copies for manual review per device.

If desktop and phone each advance the same correct count from 10 to 11, a shared
snapshot can end at 11. Summing both snapshots gives 22. The correct result is 12.
Even a clean merge provides no arithmetic guarantee.

## Candidate checkpoint protocol

- Follow [Canon D counting rules](../adr/0005-saved-answer-totals.md). Store only
  increments to shows, correct and incorrect answers per card identity since the last
  successful checkpoint. Include partial practice on early exit. Keep deck notes unchanged.
- Create `Canon D History/<unique-id>.md` with a version, stable checkpoint ID and
  validated deltas. Reuse the ID and payload on retry. Never overwrite an existing
  record. Ignore identical duplicates by ID and flag malformed or divergent copies
  for recovery. Keep pending results on local failure and clearly report unsaved work.
- Exclude history from deck discovery and active-note practice. Rebuild totals from
  distinct records before selection. Devices agree once they see the same valid records.
  Missing or deleted records reduce totals. Unsaved work can be lost on termination.
- Trade-offs include visible notes, exposure to vault readers and growing file counts.
  Test large histories before deciding on compaction. Deleting source records while a
  device is offline risks losing or counting results twice.

**Verification still needed.** On desktop and a real phone, start at 10, practice
offline on both, reconnect in both orders and verify 12 after restart. Repeat with
an excluded history folder, delayed delivery, a duplicate copy and a failed write.
This is documentation research. No device or live Sync tests were run.
