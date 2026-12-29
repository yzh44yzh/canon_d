package mobile

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// textScale multiplies every text size so the app stays readable on a phone.
const textScale = 1.5

const answerPlaceholder fyne.ThemeColorName = "answerPlaceholder"

type scaledTheme struct {
	fyne.Theme
}

func (t scaledTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name != answerPlaceholder {
		return t.Theme.Color(name, variant)
	}

	if variant == theme.VariantLight {
		return color.NRGBA{R: 0x00, G: 0x73, B: 0x38, A: 0xff}
	}

	return color.NRGBA{R: 0x53, G: 0xe6, B: 0x8c, A: 0xff}
}

// Size scales text sizes and passes other sizes through unchanged.
func (t scaledTheme) Size(name fyne.ThemeSizeName) float32 {
	size := t.Theme.Size(name)
	switch name {
	case theme.SizeNameHeadingText:
		return t.Size(theme.SizeNameText) + 3
	case theme.SizeNameText, theme.SizeNameSubHeadingText, theme.SizeNameCaptionText:
		return size * textScale
	}

	return size
}

// applyTheme installs the larger-text theme over the system light/dark colors.
func applyTheme(application fyne.App) {
	application.Settings().SetTheme(scaledTheme{Theme: theme.DefaultTheme()})
}

// headingLabel builds a prominent, primary-colored heading at the theme heading size.
func headingLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.TextStyle.Bold = true
	label.Importance = widget.HighImportance
	label.SizeName = theme.SizeNameHeadingText

	return label
}

// primaryButton builds a prominent, colored action button with larger padding.
func primaryButton(text string, tapped func()) *widget.Button {
	button := widget.NewButton(text, tapped)
	button.Importance = widget.HighImportance

	return button
}
