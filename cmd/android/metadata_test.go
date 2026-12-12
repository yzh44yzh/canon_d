package main

import (
	"bytes"
	"encoding/xml"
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

func TestAndroidManifestRequestsNoSharedStorageOrNetwork(t *testing.T) {
	content, err := os.ReadFile("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}

	manifest := string(content)
	for _, unwanted := range []string{
		"android.permission.INTERNET",
		"android.permission.READ_EXTERNAL_STORAGE",
		"android.permission.WRITE_EXTERNAL_STORAGE",
	} {
		if strings.Contains(manifest, unwanted) {
			t.Errorf("AndroidManifest.xml declares %s", unwanted)
		}
	}
}

func TestAndroidManifestIsConcreteXML(t *testing.T) {
	content, err := os.ReadFile("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}

	var parsed struct {
		XMLName xml.Name
	}
	if err := xml.Unmarshal(content, &parsed); err != nil {
		t.Fatalf("AndroidManifest.xml is not valid XML: %v", err)
	}

	manifest := string(content)
	if strings.Contains(manifest, "{{") || strings.Contains(manifest, "}}") {
		t.Error("AndroidManifest.xml still contains template placeholders")
	}

	for _, want := range []string{
		`package="com.github.yzh44yzh.canond"`,
		`android:versionCode="1"`,
		`android:versionName="1.0.0"`,
		`android:label="Canon D"`,
		`android:value="Canon_D"`,
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("AndroidManifest.xml does not contain %q", want)
		}
	}
}

func TestAndroidManifestLeavesLauncherIconsToFyne(t *testing.T) {
	content, err := os.ReadFile("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}

	manifest := string(content)
	for _, unwanted := range []string{"android:icon", "android:roundIcon"} {
		if strings.Contains(manifest, unwanted) {
			t.Errorf("AndroidManifest.xml declares %s; icons are generated", unwanted)
		}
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
