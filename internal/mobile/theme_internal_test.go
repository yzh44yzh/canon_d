package mobile

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestScaledThemeEnlargesTextSizes(t *testing.T) {
	base := theme.DefaultTheme()
	scaled := scaledTheme{Theme: base}

	for _, name := range []fyne.ThemeSizeName{
		theme.SizeNameText, theme.SizeNameHeadingText,
		theme.SizeNameSubHeadingText, theme.SizeNameCaptionText,
	} {
		want := base.Size(name) * textScale
		if got := scaled.Size(name); got != want {
			t.Errorf("Size(%q) = %v, want %v", name, got, want)
		}
		if scaled.Size(name) <= base.Size(name) {
			t.Errorf("Size(%q) must be larger than the default", name)
		}
	}
}

func TestScaledThemeLeavesOtherSizesUnchanged(t *testing.T) {
	base := theme.DefaultTheme()
	scaled := scaledTheme{Theme: base}

	for _, name := range []fyne.ThemeSizeName{
		theme.SizeNamePadding, theme.SizeNameInnerPadding,
		theme.SizeNameLineSpacing, theme.SizeNameInlineIcon,
	} {
		if got, want := scaled.Size(name), base.Size(name); got != want {
			t.Errorf("Size(%q) = %v, want unchanged %v", name, got, want)
		}
	}
}

func TestHeadingLabelIsProminentAndLarge(t *testing.T) {
	label := headingLabel("Round complete")

	if label.Text != "Round complete" {
		t.Fatalf("heading text = %q", label.Text)
	}
	if !label.TextStyle.Bold {
		t.Error("heading must be bold")
	}
	if label.Importance != widget.HighImportance {
		t.Error("heading must use the primary (high) importance color")
	}
	if label.SizeName != theme.SizeNameHeadingText {
		t.Errorf("heading size name = %q, want %q",
			label.SizeName, theme.SizeNameHeadingText)
	}
}

func TestActionButtonsCarryColor(t *testing.T) {
	primary := primaryButton("Submit", nil)
	if primary.Importance != widget.HighImportance {
		t.Error("primary action must use the high importance color")
	}

	danger := dangerButton("Quit", nil)
	if danger.Importance != widget.DangerImportance {
		t.Error("quit action must use the danger importance color")
	}
}
