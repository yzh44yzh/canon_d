package main

import (
	"bytes"
	"image"
	_ "image/png"
	"os"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

type appMetadata struct {
	Details struct {
		Name    string
		ID      string
		Version string
		Build   int
		Icon    string
	}
	Migrations struct {
		FyneDo bool `toml:"fyneDo"`
	}
}

func TestAndroidMetadataAndAssets(t *testing.T) {
	const wantID = "com.github.yzh44yzh.canond"
	if appID != wantID {
		t.Errorf("application ID = %q, want %q", appID, wantID)
	}

	content, err := os.ReadFile("FyneApp.toml")
	if err != nil {
		t.Fatal(err)
	}

	var metadata appMetadata
	if err := toml.Unmarshal(content, &metadata); err != nil {
		t.Fatal(err)
	}

	if metadata.Details.Name != "Canon D" || metadata.Details.ID != wantID {
		t.Errorf("app metadata = %+v", metadata.Details)
	}

	if metadata.Details.Version != "1.0.0" || metadata.Details.Build != 1 {
		t.Errorf("version metadata = %+v", metadata.Details)
	}

	if metadata.Details.Icon != "Icon.png" || !metadata.Migrations.FyneDo {
		t.Errorf("icon or fyneDo metadata is incorrect: %+v", metadata)
	}

	icon, err := os.ReadFile(metadata.Details.Icon)
	if err != nil {
		t.Fatal(err)
	}

	configuration, format, err := image.DecodeConfig(bytes.NewReader(icon))
	if err != nil {
		t.Fatal(err)
	}

	if format != "png" || configuration.Width != 512 || configuration.Height != 512 {
		t.Errorf("icon = %s %dx%d, want PNG 512x512",
			format, configuration.Width, configuration.Height)
	}
}

func TestAndroidManifestLocksPortrait(t *testing.T) {
	content, err := os.ReadFile("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}

	manifest := string(content)
	for _, want := range []string{
		`android:name="org.golang.app.GoNativeActivity"`,
		`android:screenOrientation="portrait"`,
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("AndroidManifest.xml does not contain %q", want)
		}
	}

	if strings.Contains(manifest, "<uses-sdk") {
		t.Error("Fyne generates SDK levels; a custom manifest must not declare uses-sdk")
	}
}
