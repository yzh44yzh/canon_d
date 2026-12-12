// Command package builds a reproducible Canon D debug APK.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	wantGo         = "go1.25.0"
	wantFyneCLI    = "v1.7.4"
	wantNDK        = "22.1.7171670"
	wantBuildTools = "29.0.3"
	wantPlatform   = "android-29"

	// The Fyne CLI only adds 16 KB page alignment for -release builds, but
	// Android 15+ flags 4 KB-aligned native libraries on 16 KB-page devices.
	// Passing it for our debug package keeps every shipped ABI loadable there.
	pageSizeLDFlag = "-Wl,-z,max-page-size=16384"

	appID            = "com.github.yzh44yzh.canond"
	appName          = "Canon D"
	apkName          = "Canon_D.apk"
	iconName         = "Icon.png"
	metadataName     = "FyneApp.toml"
	metadataInitName = "fyne_metadata_init.go"
)

type environment struct {
	androidHome    string
	androidNDKHome string
	cgoEnabled     string
	goVersion      string
	fyneVersion    string
}

func packageArgs(target string) []string {
	return []string{
		"package",
		"-os", target,
		"-app-id", appID,
		"-name", appName,
		"-icon", iconName,
	}
}

func packageOutput(target string) string {
	if target == "android" {
		return apkName
	}

	return "Canon_D_" + strings.ReplaceAll(target, "/", "_") + ".apk"
}

// packageEnv extends the current environment with the 16 KB page alignment
// flag so the Fyne CLI builds every ABI loadable on 16 KB-page devices.
func packageEnv() []string {
	return append(os.Environ(), "CGO_LDFLAGS="+pageSizeLDFlag)
}

func (env environment) validate() error {
	if env.androidHome == "" {
		return errors.New("ANDROID_HOME is not set")
	}
	if env.androidNDKHome == "" {
		return errors.New("ANDROID_NDK_HOME is not set")
	}
	if env.cgoEnabled != "1" {
		return fmt.Errorf("CGO_ENABLED = %q, want 1", env.cgoEnabled)
	}
	if env.goVersion != wantGo {
		return fmt.Errorf("Go version = %q, want %s", env.goVersion, wantGo)
	}
	if env.fyneVersion != wantFyneCLI {
		return fmt.Errorf("Fyne CLI version = %q, want %s", env.fyneVersion, wantFyneCLI)
	}

	properties, err := os.ReadFile(filepath.Join(env.androidNDKHome, "source.properties"))
	if err != nil {
		return fmt.Errorf("read NDK revision: %w", err)
	}
	if !strings.Contains(string(properties), "Pkg.Revision = "+wantNDK) {
		return fmt.Errorf("NDK revision is not %s", wantNDK)
	}

	for _, file := range []string{
		filepath.Join(env.androidHome, "build-tools", wantBuildTools, "aapt2"),
		filepath.Join(env.androidHome, "build-tools", wantBuildTools, "apksigner"),
		filepath.Join(env.androidHome, "platforms", wantPlatform, "android.jar"),
	} {
		if _, err := os.Stat(file); err != nil {
			return fmt.Errorf("required SDK component %s: %w", file, err)
		}
	}

	return nil
}

func fyneCLIVersion(output string) string {
	const marker = "fyne cli version:"

	index := strings.Index(output, marker)
	if index < 0 {
		return ""
	}

	fields := strings.Fields(output[index+len(marker):])
	if len(fields) == 0 {
		return ""
	}

	return fields[0]
}

func removeGeneratedFile(path string) error {
	err := os.Remove(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

func restoreFile(path string, original []byte) error {
	if err := os.WriteFile(path, original, 0o600); err != nil {
		return fmt.Errorf("restore %s: %w", path, err)
	}

	return nil
}

func run() error {
	target := flag.String("target", "android", "Fyne build target (android or android/arm64)")
	flag.Parse()

	env := environment{
		androidHome:    os.Getenv("ANDROID_HOME"),
		androidNDKHome: os.Getenv("ANDROID_NDK_HOME"),
		cgoEnabled:     os.Getenv("CGO_ENABLED"),
	}

	goOutput, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		return fmt.Errorf("read Go version: %w", err)
	}
	env.goVersion = strings.TrimSpace(string(goOutput))

	fyneOutput, err := exec.Command("fyne", "version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("read Fyne CLI version: %w", err)
	}
	env.fyneVersion = fyneCLIVersion(string(fyneOutput))

	if err := env.validate(); err != nil {
		return err
	}
	if _, err := exec.LookPath("adb"); err != nil {
		return fmt.Errorf("adb is required: %w", err)
	}

	metadataPath, err := filepath.Abs(filepath.Join("cmd", "android", metadataName))
	if err != nil {
		return fmt.Errorf("resolve app metadata: %w", err)
	}
	original, err := os.ReadFile(metadataPath)
	if err != nil {
		return fmt.Errorf("read app metadata: %w", err)
	}

	initPath := filepath.Join(filepath.Dir(metadataPath), metadataInitName)
	originalInit, initErr := os.ReadFile(initPath)
	initExisted := initErr == nil

	defer func() {
		if err := restoreFile(metadataPath, original); err != nil {
			log.Print(err)
		}
		if initExisted {
			if err := restoreFile(initPath, originalInit); err != nil {
				log.Print(err)
			}
		} else if err := removeGeneratedFile(initPath); err != nil {
			log.Print(err)
		}
	}()

	if err := os.Chdir("cmd/android"); err != nil {
		return err
	}

	outputName := packageOutput(*target)
	if err := removeGeneratedFile(outputName); err != nil {
		return err
	}

	var universal []byte
	if outputName != apkName {
		universal, err = os.ReadFile(apkName)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read existing package: %w", err)
		}
		defer func() {
			if err := removeGeneratedFile(apkName); err != nil {
				log.Print(err)
			}
			if len(universal) > 0 {
				if err := os.WriteFile(apkName, universal, 0o600); err != nil {
					log.Print(err)
				}
			}
		}()
	}

	command := exec.Command("fyne", packageArgs(*target)...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Env = packageEnv()
	if err := command.Run(); err != nil {
		return err
	}

	if outputName != apkName {
		if err := os.Rename(apkName, outputName); err != nil {
			return err
		}
	}

	fmt.Println("built", filepath.Join("cmd", "android", outputName))

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
