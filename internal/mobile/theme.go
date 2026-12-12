package mobile

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// textScale multiplies every text size so the app stays readable on a phone.
const textScale = 1.5

// scaledTheme doubles text sizes while keeping the system light/dark colors.
type scaledTheme struct {
	fyne.Theme
}

// Size returns doubled text sizes and passes other sizes through unchanged.
func (t scaledTheme) Size(name fyne.ThemeSizeName) float32 {
	size := t.Theme.Size(name)
	switch name {
	case theme.SizeNameText, theme.SizeNameHeadingText,
		theme.SizeNameSubHeadingText, theme.SizeNameCaptionText:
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

// dangerButton builds a colored button for destructive or leaving actions.
func dangerButton(text string, tapped func()) *widget.Button {
	button := widget.NewButton(text, tapped)
	button.Importance = widget.DangerImportance

	return button
}
