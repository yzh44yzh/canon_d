# Canon D

> The goal of learning is not to acquire or accumulate knowledge, but to develop the ability to act with understanding.
> Pyotr Yakovlevich Galperin.

> Conceptual knowledge is not enough. You need conviction that comes from your own experience.
> Maxim Dorofeev.

<img src="cmd/android/Icon.png" alt="Canon D Icon" width="200">

A terminal and Android tool for active [spaced repetition](https://en.wikipedia.org/wiki/Spaced_repetition).

Most spaced repetition systems use "passive" flashcards. This means you simply read a card and then decide how well you remember the information on it. In fact, you need to make an effort to recall it, and that effort is an essential part of spaced repetition.

However, the brain tries to avoid this effort, and "passive" flashcards can easily become a formality with no real benefit. An "active" flashcard requires an action—in this case, typing the missing text. This forces the brain to make an effort and recall the information.


## Meaning of the Name

> Canon (art): a set of norms and rules in art.

> Canon (science): a set of fundamental laws, norms, and methods in scientific knowledge.

Canon D -- Canon for Development -- stands for a programmer's fundamental skills. (_Perhaps this name is too ambitious for the current version. But I plan to develop the application into something more_).

Canon D (Canon in D major) is also a well-known piece by the German composer Johann Pachelbel. Thousands of different covers have been made of it. For example, [this rock version](https://www.youtube.com/watch?v=XZgiNnGB8m4).


## Why Use This When AI Knows Everything, Remembers Everything, and Can Give You All the Answers?

We train our brains much like athletes train their muscles -- through exercises that create an artificial workload. Athletes run and lift weights. Knowledge workers memorize facts and solve problems.

Having a car does not replace going for a run. Having movers does not replace going to the gym. AI does not remove the need to train your natural intelligence.


## Usage

Build with Go 1.25 or later:

```sh
make compile
```

Run with a deck:

```sh
./canon_d --deck ./decks/golang.md --limit 10
```

Or select several decks from a folder:

```sh
./canon_d --decks ./decks --limit 10
```


## Android

The Fyne app in `cmd/android` embeds all nine Markdown decks from `decks/`. It provides
scrollable deck selection, a global card limit slider (5–50 in steps of 5, default 10),
typed answers, reading cards,
explicit feedback, round summaries, and missed-card retries in a portrait layout.

Press Enter or tap Submit to replace the input with feedback. Press Enter again
or tap Continue to clear the feedback and focus the next answer field.

Choose **New Session** during practice or on the summary screen to save progress
and return to deck selection. All decks start unchecked and the limit resets to 10.

Run a development window:

```sh
make android-run
```

Card statistics are saved in the app's private on-device storage and reused on the
next launch. Backgrounding checkpoints current results synchronously. A restart
restores totals, not the card or answer position; a process killed after the last
checkpoint loses only later work. This history is independent of the terminal
history; no account, network service, or external storage is involved. Clearing app
data or uninstalling removes it.

`FyneApp.toml`, `AndroidManifest.xml`, and the Canon D app icon `Icon.png` are
source inputs in `cmd/android`; normal development builds do not generate an APK.

### Pinned debug APK

The APK is a developer-built debug package — no release signing, Play Store, or production
claim. `scripts/android` refuses to build unless the pinned toolchain is in place, removes
any stale `Canon_D.apk`, and runs plain `fyne package` from `cmd/android`. It also passes
`CGO_LDFLAGS=-Wl,-z,max-page-size=16384` so every ABI is 16 KB page-aligned, as Android 15+
requires for native libraries (the Fyne CLI applies this only to `-release` builds).

Install the pinned tools once (use a dedicated `GOBIN` if an older `fyne` is on `PATH`):

```sh
go install golang.org/dl/go1.25.0@latest
go1.25.0 download
go install fyne.io/tools/cmd/fyne@v1.7.4
```

Set the Android environment for the build:

```sh
export ANDROID_HOME=/path/to/Android/Sdk
export ANDROID_NDK_HOME="$ANDROID_HOME/ndk-bundle"  # NDK 22.1.7171670
export CGO_ENABLED=1
sdkmanager "platform-tools" "platforms;android-29" "build-tools;29.0.3"
```

Build and verify:

```sh
make check            # formatting, line widths, documentation links
make test             # unit tests and go vet
make race             # go test -race ./...
make compile          # unchanged terminal build

make android-apk      # all four ABIs -> cmd/android/Canon_D.apk
make android-arm64    # arm64 smoke -> cmd/android/Canon_D_android_arm64.apk

apksigner verify --verbose cmd/android/Canon_D.apk
adb devices
make android-install  # install the existing four-ABI APK with adb
adb shell am start -n com.github.yzh44yzh.canond/org.golang.app.GoNativeActivity
adb logcat -d -t 200  # check for crashes or startup errors
```

The arm64 smoke writes a separate file and leaves the four-ABI package untouched. Fyne's
debug signature verifies with the v1 JAR scheme; no v2/v3 or production signing is used.

The package declares `minSdkVersion=21`, `targetSdkVersion=29`, locks portrait, and requests
no network or external-storage permission. All nine decks are embedded and card statistics
stay app-private. The generated `Canon_D.apk` is ignored by Git. A successful package or
install does not by itself prove physical-device acceptance.


## Documentation

- [Deck and card syntax](./docs/adr/0001-deck-syntax-and-parsing.md)
- [User sessions, answer checking](./docs/adr/0002-user-session.md)
- [UI layout, controls](./docs/adr/0003-ui-and-color-scheme.md)
- [Multi-deck learning](./docs/adr/0004-multi-deck-learning.md)
- [Saved card statistics](./docs/adr/0005-saved-answer-totals.md)
- [Priority-weighted selection](./docs/adr/0006-priority-weighted-card-selection.md)
- [Deck validation](./docs/adr/0007-deck-validation.md)
- [History CSV validation](./docs/adr/0008-history-csv-validation.md)
- [Domain glossary](./GLOSSARY.md)


## Future Plans

Planned improvements include spaced repetition scheduling, persistent learning progress, and reports.

There may also be a multi-user web version and an Obsidian plugin.
