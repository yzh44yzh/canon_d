# Physical arm64 acceptance: initial Canon D Android app

Ticket: [yzh44yzh/canon_d#17](https://github.com/yzh44yzh/canon_d/issues/17).
Parent: [#11, Initial Fyne Android app](https://github.com/yzh44yzh/canon_d/issues/11).

Run date: 2026-12-12. Build under test: `main` at `fe1bf7c` (tag `v1.4.2` tree),
`cmd/android/Canon_D.apk` built by `make android`.

This record is the physical-device half of #11's mandatory acceptance. The automated half
(`make check`, `make test`, `make compile`, `go vet ./...`, `go test ./...`, `go test -race`)
passes on the same checkout. Every item below was observed on the named device; nothing is
claimed from source analysis or the prototype.

## Device and package

| Item | Value |
|---|---|
| Device | Samsung SM-A346E (Galaxy A34 5G), physical, no emulator |
| ABI | `arm64-v8a` (`primaryCpuAbi=arm64-v8a`) |
| Android | 16 / API 36, 4 KB page size |
| APK | `cmd/android/Canon_D.apk` (all four ABIs), `Canon_D_android_arm64.apk` (arm64 smoke) |
| App ID | `com.github.yzh44yzh.canond` |
| Version | `1.0.0` / code `1` |
| SDK | `minSdkVersion=21`, `targetSdkVersion=29` |
| Signing | debug v1 JAR signature, 1 signer; no production key |

## Verified criteria

- **Install / launch.** `adb uninstall` then `adb install -r Canon_D.apk` succeeded; cold and
  warm `adb shell am start` reached `mCurrentFocus=...GoNativeActivity` with no crash, no
  `AndroidRuntime`/panic in `adb logcat`. Data dir `/data/user/0/com.github.yzh44yzh.canond`.
- **Signature / package.** `apksigner verify` → Verifies (v1). `aapt2 dump badging` confirms
  the ID/version/SDK/ABIs above; `dump permissions` is empty (no `INTERNET`, no external
  storage). Manifest `screenOrientation=1` (portrait).
- **Embedded decks.** Selection screen lists exactly nine decks in fixed order with counts
  `ai 6, cli 20, clickhouse 13, database 9, golang-channels 4, golang-strings 22, golang 22,
  k8s 21, network 21` = **138 cards**. No external/generated source; snapshot loaded once.
- **Selection.** Checkboxes start unchecked, "Selected decks: 0"; selecting one enables
  "Start Practice"; a global positive limit is present; oversized limit selects all
  occurrences (limit 10 over a 6-card deck practised all 6).
- **Card presentation.** Header shows `ai.md · Card n/N` and hierarchy (`AI / ADR`); hidden
  answers show as `[1: ???]`; source formatting preserved; pinned answer panel with typed
  entry, Submit, and Quit; scrolling reachable; portrait layout holds under forced rotation
  (display stayed ROTATION_0).
- **Answering.** Case-sensitive exact match with outer trim and internal spaces preserved
  (`Generative Pre-trained Transformer`, `Agent Client Protocol` accepted). Wrong answer →
  `Incorrect — expected answer: …`; right → `Correct`. Feedback is explicit text, not
  colour-only; entry disabled during feedback; one Continue advances one answer/card.
- **Round / retry.** Summary shows **Round** totals (`Cards: 6`, `Missed cards: 4`) and offers
  `Repeat missed` only when misses exist. Retry round showed `Card 1/4` — exactly the missed
  occurrences, no re-limit, shuffled order. A zero-miss retry disabled `Repeat missed`.
- **Statistics CSV.** App-private `files/fyne/statistics/.canon_d.csv`, five-column schema,
  `shows` recorded once per presentation (no duplicate from redraw/resize/scroll). After
  round 1 + retry: 10 total shows (6 + 4), correct cumulative merge, no double count.
- **Checkpoints.** Submission did not save; round completion saved before the summary; retry
  start did not add a checkpoint; backgrounding during answering recorded the retry
  presentation (`ADR shows=2`) exactly once. Lock file `.canon_d.csv.lock` present.
- **Background / resume.** Home during answering → synchronous checkpoint; returning resumed
  the same in-process **Practice** at the same card, no reset, no duplicate checkpoint.
- **Process kill / restart.** `am force-stop` then cold relaunch returned to deck selection
  with no round restoration; saved CSV restored exactly.
- **Injected save error.** Stats directory made read-only, then backgrounded: the pinned area
  showed plain text `Save failed: save statistics: open …/.canon_d-*.tmp: permission denied`;
  Continue was disabled (transitions blocked); CSV preserved byte-for-byte; no partial `.tmp`
  left behind; error sticky (repeat Continue did nothing). No `adb logcat` app error.

## Findings

- **16 KB page-size compatibility warning (resolved).** On first launch Android 16 showed the
  "Android app compatibility" dialog because the native library's `LOAD` segments were aligned
  to `0x1000` (4 KB). The Fyne CLI applies `-Wl,-z,max-page-size=16384` only for `-release`
  builds, so our debug package missed it. Fixed by having `scripts/android` pass
  `CGO_LDFLAGS=-Wl,-z,max-page-size=16384` to `fyne package`, which the CLI inherits
  (`runCmd` merges `os.Environ`). All four ABIs now report `0x4000` alignment and the dialog
  no longer appears on launch. Regression test: `scripts/android` `TestPackagingRequests16KPageAlignment`.

## Follow-up: Quit freeze

After this run, a follow-up bug surfaced: on the summary screen, tapping **Quit** froze the
whole UI, and **Repeat missed** then appeared dead. Cause: `quit` called `window.Close()` on
the only window, and the Fyne mobile driver drops every event once its last window closes
(`currentWindow() == nil`), leaving the last frame painted but unresponsive. `App.Quit()` is a
no-op on mobile; the platform-correct exit is the OS back action. Fixed by exiting through
`mobile.Driver.GoBack` when the driver supports it and `window.Close` otherwise, with
regression tests in `internal/mobile/window_internal_test.go`. Re-verified on the device:
Quit now returns to the launcher and Repeat missed starts a fresh retry round. The universal
`Canon_D.apk` and the arm64 smoke package both carry the fix.

## Not verified / out of scope

- No claim that the 16 KB-aligned package was tested on actual 16 KB-page hardware (alignment
  is verified in the ELF headers only; the test device uses 4 KB pages).
- No production signing, Play publication, or `-release` build.
- No iOS, cloud, accounts, or cross-device sync.
- No round-state restoration after process death (by design).
- No power-loss/parent-directory-sync guarantee beyond the current atomic+fsync+rename contract.

## Device hygiene

The app was uninstalled after the run and the injected permission change was reverted; the
repository working tree is clean and no build artifacts are tracked.
