package mobile

import (
	"maps"
	"testing"

	"com.github.yzh44yzh/canon_d/internal/model"
	"com.github.yzh44yzh/canon_d/internal/parser"
	"com.github.yzh44yzh/canon_d/internal/session"
	"fyne.io/fyne/v2"
	mobiledriver "fyne.io/fyne/v2/driver/mobile"
	fynetest "fyne.io/fyne/v2/test"
	"github.com/google/go-cmp/cmp"
)

// mobileDriver adds the mobile GoBack capability to a test driver.
type mobileDriver struct {
	fyne.Driver
	backCalled bool
}

func (d *mobileDriver) GoBack() { d.backCalled = true }

var _ mobiledriver.Driver = (*mobileDriver)(nil)

func TestExitFuncUsesGoBackOnMobile(t *testing.T) {
	application := fynetest.NewApp()
	t.Cleanup(application.Quit)

	window := application.NewWindow("test")
	driver := &mobileDriver{Driver: application.Driver()}

	exitFunc(driver, window)()

	if !driver.backCalled {
		t.Fatal("mobile Quit must leave through GoBack, not window.Close")
	}
}

func TestExitFuncClosesWindowOnDesktop(t *testing.T) {
	application := fynetest.NewApp()
	t.Cleanup(application.Quit)

	driver := application.Driver()
	if _, ok := driver.(mobiledriver.Driver); ok {
		t.Fatal("the test driver must not advertise mobile GoBack")
	}

	window := application.NewWindow("test")
	window.Show()
	before := len(driver.AllWindows())

	exitFunc(driver, window)()

	if len(driver.AllWindows()) != before-1 {
		t.Fatal("desktop Quit must close the window")
	}
}

func TestStartupStatisticsArePassedToSession(t *testing.T) {
	want := map[model.CardIdentity]model.CardStatistics{
		{Deck: "a.md", Header: "Card"}: {
			Shows: 3, IncorrectAnswers: 2,
		},
	}
	var received map[model.CardIdentity]model.CardStatistics
	start := func(
		decks []model.Deck, limit int,
		stats map[model.CardIdentity]model.CardStatistics,
	) (*session.Session, error) {
		received = maps.Clone(stats)

		return session.NewMultiSession(decks, limit, stats)
	}

	snapshot := []model.Deck{
		parser.MakeDeck("a.md", "# Card\n`answer`\n"),
	}
	u, err := newWindow(fynetest.NewApp(), snapshot, windowOptions{
		start: start, startupStatistics: want,
	})
	if err != nil {
		t.Fatal(err)
	}

	u.selected[0] = true
	u.startPractice("1")
	if diff := cmp.Diff(want, received); diff != "" {
		t.Fatalf("session startup statistics (-want +got):\n%s", diff)
	}

	u.practice.Advance("answer")
	u.practice.Advance("")

	if diff := cmp.Diff(want, received); diff != "" {
		t.Fatalf("current-run results changed startup statistics: %s", diff)
	}
}
