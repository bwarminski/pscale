package arcade

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	qt "github.com/frankban/quicktest"
	"github.com/muesli/termenv"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRE.ReplaceAllString(s, "")
}

func TestModelInitialViewShowsTargetAndReadOnlyMode(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	view := stripANSI(updated.(Model).View())

	c.Assert(view, qt.Contains, "PGLOAD")
	c.Assert(view, qt.Contains, "MAIN")
	c.Assert(view, qt.Contains, "READ-ONLY")
	c.Assert(view, qt.Contains, "▲")
	c.Assert(view, qt.Contains, "◆")
}

func TestModelMovementKeysMovePlayerWithinBoard(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	start := updated.(Model).playerColumn()

	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	left := updated.(Model).playerColumn()
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	right := updated.(Model).playerColumn()

	c.Assert(left, qt.Equals, start-1)
	c.Assert(right, qt.Equals, start)

	for i := 0; i < 100; i++ {
		updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	}
	c.Assert(updated.(Model).playerColumn(), qt.Equals, 1)
}

func TestModelFireCreatesBulletAndFrameMovesIt(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})

	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})
	fired := updated.(Model)
	c.Assert(fired.bulletCount(), qt.Equals, 1)
	startRow := fired.firstBulletRow()

	updated, _ = fired.Update(FrameMsg{At: time.Unix(1, 0)})
	updated, _ = updated.(Model).Update(FrameMsg{At: time.Unix(1, int64(100*time.Millisecond))})

	c.Assert(updated.(Model).bulletCount(), qt.Equals, 1)
	c.Assert(updated.(Model).firstBulletRow(), qt.Equals, startRow-2)
}

func TestModelFrameMovementUsesElapsedTime(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})
	fired := updated.(Model)
	startRow := float64(fired.bullets[0].row)

	updated, _ = fired.Update(FrameMsg{At: time.Unix(1, 0)})
	updated, _ = updated.(Model).Update(FrameMsg{At: time.Unix(1, int64(100*time.Millisecond))})

	c.Assert(float64(updated.(Model).bullets[0].row), qt.Equals, startRow-1.8)
}

func TestModelPauseStopsAndResumesFrameMovement(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	paused := updated.(Model)
	startRow := paused.firstBulletRow()

	updated, _ = paused.Update(FrameMsg{At: time.Unix(1, 0)})

	c.Assert(updated.(Model).firstBulletRow(), qt.Equals, startRow)
	c.Assert(stripANSI(updated.(Model).View()), qt.Contains, "PAUSED")

	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	resumed := updated.(Model)
	updated, _ = resumed.Update(FrameMsg{At: time.Unix(1, int64(100*time.Millisecond))})

	c.Assert(updated.(Model).firstBulletRow(), qt.Equals, startRow-2)
}

func TestModelPausedTimeDoesNotAccumulateIntoResume(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})
	fired := updated.(Model)
	startRow := float64(fired.bullets[0].row)

	updated, _ = fired.Update(FrameMsg{At: time.Unix(1, 0)})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	updated, _ = updated.(Model).Update(FrameMsg{At: time.Unix(3, 0)})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	updated, _ = updated.(Model).Update(FrameMsg{At: time.Unix(3, int64(100*time.Millisecond))})

	c.Assert(float64(updated.(Model).bullets[0].row), qt.Equals, startRow-1.8)
}

func TestModelQuitReturnsCommand(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())

	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})

	c.Assert(cmd, qt.Not(qt.IsNil))
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	c.Assert(ok, qt.IsTrue)
}

func TestRenderKeepsOnePlayerShip(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})

	view := updated.(Model).View()

	c.Assert(strings.Count(stripANSI(view), "▲"), qt.Equals, 1)
}

func TestViewFitsVisibleTerminalHeight(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	for _, height := range []int{8, 24} {
		model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
		updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: height})

		lines := strings.Split(stripANSI(updated.(Model).View()), "\n")

		c.Assert(lines, qt.HasLen, height)
		c.Assert(lines[0], qt.Contains, "PGLOAD")
		c.Assert(lines[0], qt.Contains, "READ-ONLY")
	}
}

func TestViewFitsNarrowTerminalWidth(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := NewModel(context.Background(), Target{Database: "db-specialist", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 12})

	view := stripANSI(updated.(Model).View())
	lines := strings.Split(view, "\n")

	for _, line := range lines {
		c.Assert(len(line), qt.Not(qt.Equals), 0)
		c.Assert(ansi.StringWidth(line) <= 40, qt.IsTrue, qt.Commentf("%q", line))
	}
	c.Assert(view, qt.Contains, "DB-SPECIALIST")
	c.Assert(view, qt.Contains, "READ-ONLY")
	c.Assert(view, qt.Contains, "SCORE 000000")
	c.Assert(view, qt.Contains, "SPACE FIRE")
	c.Assert(view, qt.Contains, "P/Q")
}

func TestViewUsesANSIStyleAndStrippedOutputStaysMeaningful(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()
	model := NewModel(context.Background(), Target{Database: "db-specialist", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})

	view := updated.(Model).View()
	stripped := stripANSI(view)

	c.Assert(view, qt.Matches, `(?s).*\x1b\[[0-9;]*m.*`)
	c.Assert(stripped, qt.Contains, "DB-SPECIALIST")
	c.Assert(stripped, qt.Contains, "MAIN")
	c.Assert(stripped, qt.Contains, "READ-ONLY")
	c.Assert(stripped, qt.Contains, "SCORE 000000")
	c.Assert(stripped, qt.Contains, "▲")
	c.Assert(stripped, qt.Contains, "◆")
	c.Assert(stripped, qt.Contains, "•")
}

func TestCoreGlyphsAreOneCellWide(t *testing.T) {
	c := qt.New(t)
	for _, glyph := range append(defaultGlyphSet().all(), asciiGlyphSet().all()...) {
		c.Assert(lipgloss.Width(glyph), qt.Equals, 1, qt.Commentf("%q", glyph))
	}
}

func TestStarGlyphsAndStylesStaySubordinateToGameplaySprites(t *testing.T) {
	c := qt.New(t)
	glyphs := defaultGlyphSet()
	styles := defaultStyles()

	c.Assert(glyphs.StarDim, qt.Equals, ".")
	c.Assert(glyphs.StarBright, qt.Equals, "·")
	c.Assert(glyphs.StarBright, qt.Not(qt.Equals), "✦")
	c.Assert(glyphs.StarBright, qt.Not(qt.Equals), "∙")
	c.Assert(glyphs.StarDim, qt.Not(qt.Equals), glyphs.EnemyBasic)
	c.Assert(glyphs.StarBright, qt.Not(qt.Equals), glyphs.EnemyBasic)
	c.Assert(styles.StarDim.GetFaint(), qt.IsTrue)
	c.Assert(styles.StarDim.GetBold(), qt.IsFalse)
	c.Assert(styles.StarHot.GetBold(), qt.IsTrue)
	c.Assert(styles.StarHot.GetFaint(), qt.IsFalse)
}

func TestStyledViewDoesNotOverflowTerminalWidth(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()
	for _, width := range []int{20, 40, 80} {
		model := NewModel(context.Background(), Target{Database: "db-specialist", Branch: "main"}, FixtureSnapshots())
		updated, _ := model.Update(tea.WindowSizeMsg{Width: width, Height: 12})

		for _, line := range strings.Split(updated.(Model).View(), "\n") {
			c.Assert(ansi.StringWidth(line) <= width, qt.IsTrue, qt.Commentf("width=%d line=%q", width, line))
		}
	}
}

func TestASCIIRendererUsesFallbackGlyphs(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})

	view := stripANSI(newRenderer(rendererOptions{ASCII: true}).render(updated.(Model)))

	c.Assert(view, qt.Contains, "A")
	c.Assert(view, qt.Contains, "W")
	c.Assert(view, qt.Contains, "|")
	c.Assert(view, qt.Contains, ".")
	c.Assert(view, qt.Not(qt.Contains), "▲")
	c.Assert(view, qt.Not(qt.Contains), "◆")
	c.Assert(view, qt.Not(qt.Contains), "•")
	c.Assert(view, qt.Not(qt.Contains), "∙")
}

func TestStarfieldIsDeterministicForTargetAndBoardSize(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	target := Target{Database: "pgload", Branch: "main"}
	first := NewModel(context.Background(), target, FixtureSnapshots())
	firstUpdated, _ := first.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	second := NewModel(context.Background(), target, FixtureSnapshots())
	secondUpdated, _ := second.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	firstView := stripANSI(firstUpdated.(Model).View())
	secondView := stripANSI(secondUpdated.(Model).View())

	c.Assert(firstView, qt.Equals, secondView)
	c.Assert(firstView, qt.Contains, ".")
}

func TestStarfieldStaysSparseOnLargeBoard(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := NewModel(context.Background(), Target{Database: "db-specialist", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 100, Height: 28})

	view := stripANSI(updated.(Model).View())

	dimStars := strings.Count(view, ".")
	brightStars := strings.Count(view, "·")
	c.Assert(dimStars <= 45, qt.IsTrue, qt.Commentf("dim stars=%d", dimStars))
	c.Assert(dimStars >= 25, qt.IsTrue, qt.Commentf("dim stars=%d", dimStars))
	c.Assert(brightStars <= 5, qt.IsTrue, qt.Commentf("bright stars=%d", brightStars))
	c.Assert(brightStars >= 1, qt.IsTrue, qt.Commentf("bright stars=%d", brightStars))
	c.Assert(strings.Count(view, "◆"), qt.Equals, 3)
	c.Assert(strings.Count(view, "▲"), qt.Equals, 1)
}

func TestStarfieldAvoidsInitialFormationAndPlayerLane(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := NewModel(context.Background(), Target{Database: "db-specialist", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 100, Height: 28})
	rendered := updated.(Model)

	lines := strings.Split(stripANSI(rendered.View()), "\n")
	boardTop := rendered.headerLineCount()
	for _, enemy := range rendered.enemies {
		for row := enemy.row - 1; row <= enemy.row+1; row++ {
			for col := enemy.col - 2; col <= enemy.col+2; col++ {
				cell := string([]rune(lines[boardTop+row])[col])
				c.Assert(cell, qt.Not(qt.Equals), ".", qt.Commentf("row=%d col=%d", row, col))
				c.Assert(cell, qt.Not(qt.Equals), "·", qt.Commentf("row=%d col=%d", row, col))
			}
		}
	}
	for row := rendered.playerRow() - 2; row <= rendered.playerRow(); row++ {
		for col := rendered.playerCol - 2; col <= rendered.playerCol+2; col++ {
			cell := string([]rune(lines[boardTop+row])[col])
			c.Assert(cell, qt.Not(qt.Equals), ".", qt.Commentf("row=%d col=%d", row, col))
			c.Assert(cell, qt.Not(qt.Equals), "·", qt.Commentf("row=%d col=%d", row, col))
		}
	}
}

func forceUnicodeForTest(t *testing.T) {
	t.Helper()
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("LC_ALL", "en_US.UTF-8")
	t.Setenv("LC_CTYPE", "en_US.UTF-8")
	t.Setenv("LANG", "en_US.UTF-8")
}

func setANSI256ForTest() func() {
	prevProfile := lipgloss.ColorProfile()
	prevBackground := lipgloss.HasDarkBackground()
	lipgloss.SetColorProfile(termenv.ANSI256)
	lipgloss.SetHasDarkBackground(true)
	return func() {
		lipgloss.SetColorProfile(prevProfile)
		lipgloss.SetHasDarkBackground(prevBackground)
	}
}
