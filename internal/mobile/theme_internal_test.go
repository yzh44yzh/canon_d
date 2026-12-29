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
		theme.SizeNameText,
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

func TestHeadingLabelIsBoldAndSlightlyLargerThanBody(t *testing.T) {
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

	scaled := scaledTheme{Theme: theme.DefaultTheme()}
	want := scaled.Size(theme.SizeNameText) + 3
	if got := scaled.Size(label.SizeName); got != want {
		t.Errorf("heading size = %v, want %v", got, want)
	}
}

func TestActionButtonsCarryColor(t *testing.T) {
	primary := primaryButton("Submit", nil)
	if primary.Importance != widget.HighImportance {
		t.Error("primary action must use the high importance color")
	}
}
