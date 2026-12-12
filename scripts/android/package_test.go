package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestPackageCommandUsesPlainDebugPackaging(t *testing.T) {
	tests := []struct {
		name   string
		target string
		want   []string
	}{
		{
			name:   "all ABIs",
			target: "android",
			want: []string{
				"package", "-os", "android",
				"-app-id", "com.github.yzh44yzh.canond",
				"-name", "Canon D",
				"-icon", "Icon.png",
			},
		},
		{
			name:   "arm64 smoke",
			target: "android/arm64",
			want: []string{
				"package", "-os", "android/arm64",
				"-app-id", "com.github.yzh44yzh.canond",
				"-name", "Canon D",
				"-icon", "Icon.png",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if diff := cmp.Diff(test.want, packageArgs(test.target)); diff != "" {
				t.Errorf("package args differ (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPackagingRequests16KPageAlignment(t *testing.T) {
	env := packageEnv()
	found := false

	for _, entry := range env {
		if entry == "CGO_LDFLAGS="+pageSizeLDFlag {
			found = true

			break
		}
	}

	if !found {
		t.Fatalf("packaging env must set CGO_LDFLAGS=%s, got %v", pageSizeLDFlag, env)
	}
}

func TestPackageOutputNamesKeepArtifactsSeparate(t *testing.T) {
	tests := []struct {
		target string
		want   string
	}{
		{target: "android", want: "Canon_D.apk"},
		{target: "android/arm64", want: "Canon_D_android_arm64.apk"},
	}

	for _, test := range tests {
		t.Run(test.target, func(t *testing.T) {
			if got := packageOutput(test.target); got != test.want {
				t.Errorf("output for %q = %q, want %q", test.target, got, test.want)
			}
		})
	}
}

func TestValidateEnvironmentPinsToolchain(t *testing.T) {
	tests := []struct {
		name   string
		change func(*environment)
	}{
		{name: "valid pins", change: func(*environment) {}},
		{
			name:   "missing Android home",
			change: func(env *environment) { env.androidHome = "" },
		},
		{
			name:   "missing NDK home",
			change: func(env *environment) { env.androidNDKHome = "" },
		},
		{
			name: "wrong NDK revision",
			change: func(env *environment) {
				env.androidNDKHome = writeNDK(t, env.androidHome, "25.2.9519653")
			},
		},
		{
			name: "missing platform 29",
			change: func(env *environment) {
				jar := filepath.Join(env.androidHome, "platforms", wantPlatform)
				os.Remove(filepath.Join(jar, "android.jar"))
			},
		},
		{
			name: "missing build tools",
			change: func(env *environment) {
				dir := filepath.Join(env.androidHome, "build-tools", wantBuildTools)
				os.Remove(filepath.Join(dir, "aapt2"))
			},
		},
		{
			name:   "CGO disabled",
			change: func(env *environment) { env.cgoEnabled = "0" },
		},
		{
			name:   "wrong Go version",
			change: func(env *environment) { env.goVersion = "go1.26.8" },
		},
		{
			name:   "wrong Fyne CLI version",
			change: func(env *environment) { env.fyneVersion = "v2.8.1" },
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			env := validEnvironment(t)
			test.change(&env)

			err := env.validate()
			if test.name == "valid pins" {
				if err != nil {
					t.Fatalf("env.validate = %v, want nil", err)
				}

				return
			}

			if err == nil {
				t.Fatal("env.validate = nil, want an error")
			}
		})
	}
}

func TestFyneCLIVersionParsing(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   string
	}{
		{
			name:   "pinned CLI",
			output: "NOTE: deprecated tool\nfyne cli version: v1.7.4\n",
			want:   "v1.7.4",
		},
		{
			name:   "different CLI",
			output: "fyne cli version: v2.8.1\n",
			want:   "v2.8.1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fyneCLIVersion(test.output); got != test.want {
				t.Errorf("fyneCLIVersion = %q, want %q", got, test.want)
			}
		})
	}
}

func TestRemoveStaleAPK(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Canon_D.apk")
	writeFile(t, path, "stale package")

	if err := removeGeneratedFile(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("stale APK still present: %v", err)
	}

	if err := removeGeneratedFile(path); err != nil {
		t.Fatalf("removing an absent APK must be a no-op: %v", err)
	}
}

func TestRestoreMetadataAfterPackaging(t *testing.T) {
	path := filepath.Join(t.TempDir(), "FyneApp.toml")
	original := []byte("[Details]\nName = \"Canon D\"\nBuild = 1\n")
	writeFile(t, path, string(original))
	writeFile(t, path, strings.ReplaceAll(string(original), "Build = 1", "Build = 2"))

	if err := restoreFile(path, original); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(original), string(got)); diff != "" {
		t.Errorf("restored metadata differs (-want +got):\n%s", diff)
	}
}

func TestGeneratedAPKIsIgnored(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}

	want := []string{packageOutput("android"), packageOutput("android/arm64")}
	for _, name := range want {
		found := false
		for _, line := range strings.Split(string(content), "\n") {
			if strings.TrimSpace(line) == name {
				found = true

				break
			}
		}
		if !found {
			t.Errorf(".gitignore does not ignore %s", name)
		}
	}
}

func validEnvironment(t *testing.T) environment {
	t.Helper()

	root := t.TempDir()
	for _, path := range []string{
		filepath.Join("build-tools", wantBuildTools, "aapt2"),
		filepath.Join("build-tools", wantBuildTools, "apksigner"),
		filepath.Join("platforms", wantPlatform, "android.jar"),
	} {
		writeFile(t, filepath.Join(root, path), "tool")
	}

	return environment{
		androidHome:    root,
		androidNDKHome: writeNDK(t, root, wantNDK),
		cgoEnabled:     "1",
		goVersion:      wantGo,
		fyneVersion:    wantFyneCLI,
	}
}

func writeNDK(t *testing.T, root, revision string) string {
	t.Helper()

	directory := filepath.Join(root, "ndk")
	writeFile(t, filepath.Join(directory, "source.properties"),
		"Pkg.Desc = Android NDK\nPkg.Revision = "+revision+"\n")

	return directory
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
