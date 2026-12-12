.PHONY: compile run check test race android android-arm64

compile:
	go build -o canon_d ./cmd/tui

run: compile
	./canon_d --deck ./decks/golang.md

check:
	go run ./scripts/check

test: check
	go test ./...
	go vet ./...

race:
	go test -race ./...

# Build the pinned debug APK from the repository root; go1.25.0 and fyne v1.7.4
# must be first on PATH, with ANDROID_HOME, ANDROID_NDK_HOME and CGO_ENABLED set.
android:
	go run ./scripts/android

# Smaller arm64-only smoke package; same pins and app identity.
android-arm64:
	go run ./scripts/android -target android/arm64

android-local:
	go build -o canon_d_android_local ./cmd/android