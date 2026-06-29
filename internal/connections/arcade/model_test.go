package arcade

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	qt "github.com/frankban/quicktest"
	"github.com/muesli/termenv"
)

func stripANSI(s string) string {
	return ansi.Strip(s)
}

func TestModelInitialViewShowsTargetAndReadOnlyMode(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	updated := newTestModel(t, 80, 24)
	glyphs := defaultGlyphSet()

	view := stripANSI(updated.View())

	c.Assert(view, qt.Contains, "PGLOAD")
	c.Assert(view, qt.Contains, "MAIN")
	c.Assert(view, qt.Contains, "READ-ONLY")
	c.Assert(view, qt.Contains, glyphs.Player)
	c.Assert(view, qt.Contains, glyphs.EnemyBasic)
}

func TestModelMovementAliasesMovePlayer(t *testing.T) {
	tests := []struct {
		name      string
		key       tea.KeyMsg
		wantDelta int
	}{
		{name: "left arrow", key: tea.KeyMsg{Type: tea.KeyLeft}, wantDelta: -1},
		{name: "h", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")}, wantDelta: -1},
		{name: "a", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}, wantDelta: -1},
		{name: "right arrow", key: tea.KeyMsg{Type: tea.KeyRight}, wantDelta: 1},
		{name: "l", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")}, wantDelta: 1},
		{name: "d", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")}, wantDelta: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := qt.New(t)
			model := newTestModel(t, 80, 16)
			start := model.playerColumn()

			updated := updateKey(t, model, tt.key)

			c.Assert(updated.playerColumn(), qt.Equals, start+tt.wantDelta)
		})
	}
}

func TestModelMovementStaysWithinBoard(t *testing.T) {
	c := qt.New(t)
	model := newTestModel(t, 40, 16)

	for i := 0; i < 100; i++ {
		model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	}
	c.Assert(model.playerColumn(), qt.Equals, 1)

	for i := 0; i < 100; i++ {
		model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	}
	c.Assert(model.playerColumn(), qt.Equals, model.boardWidth()-2)
}

func TestModelFireCreatesBulletAndFrameMovesIt(t *testing.T) {
	c := qt.New(t)
	model := newTestModel(t, 40, 16)

	fired := updateKey(t, model, tea.KeyMsg{Type: tea.KeySpace})
	c.Assert(fired.bulletCount(), qt.Equals, 1)
	startRow := fired.firstBulletRow()

	updated := updateFrame(t, fired, time.Unix(1, 0))
	updated = updateFrame(t, updated, time.Unix(1, int64(100*time.Millisecond)))

	c.Assert(updated.bulletCount(), qt.Equals, 1)
	c.Assert(updated.firstBulletRow() < startRow, qt.IsTrue)
}

func TestModelFrameMovementUsesElapsedTime(t *testing.T) {
	c := qt.New(t)
	delta100ms := bulletDeltaAfter(t, 100*time.Millisecond)
	delta200ms := bulletDeltaAfter(t, 200*time.Millisecond)

	c.Assert(delta100ms > 0, qt.IsTrue)
	c.Assert(delta200ms > delta100ms, qt.IsTrue)
	c.Assert(delta200ms > delta100ms*1.9, qt.IsTrue)
	c.Assert(delta200ms < delta100ms*2.1, qt.IsTrue)
}

func TestModelPauseKeysTogglePause(t *testing.T) {
	tests := []struct {
		name string
		key  tea.KeyMsg
	}{
		{name: "esc", key: tea.KeyMsg{Type: tea.KeyEsc}},
		{name: "p", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := qt.New(t)
			model := newTestModel(t, 40, 16)

			paused := updateKey(t, model, tt.key)
			resumed := updateKey(t, paused, tt.key)

			c.Assert(paused.paused, qt.IsTrue)
			c.Assert(resumed.paused, qt.IsFalse)
		})
	}
}

func TestModelPauseStopsAndResumesFrameMovement(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newTestModel(t, 40, 16)
	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeySpace})
	paused := updateKey(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	startRow := paused.firstBulletRow()

	updated := updateFrame(t, paused, time.Unix(1, 0))

	c.Assert(updated.firstBulletRow(), qt.Equals, startRow)
	c.Assert(stripANSI(updated.View()), qt.Contains, "PAUSED")

	resumed := updateKey(t, updated, tea.KeyMsg{Type: tea.KeyEsc})
	updated = updateFrame(t, resumed, time.Unix(1, int64(100*time.Millisecond)))

	c.Assert(updated.firstBulletRow() < startRow, qt.IsTrue)
}

func TestModelPausedTimeDoesNotAccumulateIntoResume(t *testing.T) {
	c := qt.New(t)
	model := newTestModel(t, 40, 16)
	fired := updateKey(t, model, tea.KeyMsg{Type: tea.KeySpace})
	startRow := float64(fired.bullets[0].row)

	updated := updateFrame(t, fired, time.Unix(1, 0))
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeyEsc})
	updated = updateFrame(t, updated, time.Unix(3, 0))
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeyEsc})
	updated = updateFrame(t, updated, time.Unix(3, int64(100*time.Millisecond)))

	resumedDelta := startRow - float64(updated.bullets[0].row)
	c.Assert(resumedDelta > 0, qt.IsTrue)
	c.Assert(resumedDelta < bulletDeltaAfter(t, 200*time.Millisecond), qt.IsTrue)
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
	updated := newTestModel(t, 40, 16)
	glyphs := defaultGlyphSet()

	view := updated.View()

	c.Assert(strings.Count(stripANSI(view), glyphs.Player), qt.Equals, 1)
}

func TestViewFitsVisibleTerminalHeight(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	for _, height := range []int{8, 24} {
		updated := newTestModel(t, 80, height)

		lines := strings.Split(stripANSI(updated.View()), "\n")

		c.Assert(lines, qt.HasLen, height)
		c.Assert(lines[0], qt.Contains, "PGLOAD")
		c.Assert(lines[0], qt.Contains, "READ-ONLY")
	}
}

func TestViewFitsNarrowTerminalWidth(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	updated := newTestModelWithTarget(t, Target{Database: "db-specialist", Branch: "main"}, 40, 12)

	view := stripANSI(updated.View())
	lines := strings.Split(view, "\n")

	for _, line := range lines {
		c.Assert(len(line), qt.Not(qt.Equals), 0)
		c.Assert(ansi.StringWidth(line) <= 40, qt.IsTrue, qt.Commentf("%q", line))
	}
	c.Assert(view, qt.Contains, "DB-SPECIALIST")
	c.Assert(view, qt.Contains, "READ-ONLY")
	c.Assert(view, qt.Contains, "SCORE 000000")
	c.Assert(view, qt.Contains, "SPACE")
	c.Assert(view, qt.Contains, "ESC/Q")
}

func TestViewUsesANSIStyleAndStrippedOutputStaysMeaningful(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()
	updated := newTestModelWithTarget(t, Target{Database: "db-specialist", Branch: "main"}, 80, 24)
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeySpace})
	glyphs := defaultGlyphSet()

	view := updated.View()
	stripped := stripANSI(view)

	c.Assert(view, qt.Matches, `(?s).*\x1b\[[0-9;]*m.*`)
	c.Assert(stripped, qt.Contains, "DB-SPECIALIST")
	c.Assert(stripped, qt.Contains, "MAIN")
	c.Assert(stripped, qt.Contains, "READ-ONLY")
	c.Assert(stripped, qt.Contains, "SCORE 000000")
	c.Assert(stripped, qt.Contains, glyphs.Player)
	c.Assert(stripped, qt.Contains, glyphs.EnemyBasic)
	c.Assert(stripped, qt.Contains, glyphs.Bullet)
}

func TestCoreGlyphsAreOneCellWide(t *testing.T) {
	c := qt.New(t)
	for _, glyph := range append(defaultGlyphSet().all(), asciiGlyphSet().all()...) {
		c.Assert(lipgloss.Width(glyph), qt.Equals, 1, qt.Commentf("%q", glyph))
	}
}

func TestStarGlyphsAvoidDominantGameplaySprites(t *testing.T) {
	c := qt.New(t)
	glyphs := defaultGlyphSet()
	styles := defaultStyles()

	for _, star := range []string{glyphs.StarDim, glyphs.StarBright} {
		c.Assert(lipgloss.Width(star), qt.Equals, 1)
		c.Assert(star, qt.Not(qt.Equals), glyphs.Player)
		c.Assert(star, qt.Not(qt.Equals), glyphs.EnemyBasic)
		c.Assert(star, qt.Not(qt.Equals), glyphs.Bullet)
	}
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
		updated := newTestModelWithTarget(t, Target{Database: "db-specialist", Branch: "main"}, width, 12)

		for _, line := range strings.Split(updated.View(), "\n") {
			c.Assert(ansi.StringWidth(line) <= width, qt.IsTrue, qt.Commentf("width=%d line=%q", width, line))
		}
	}
}

func TestASCIIRendererUsesFallbackGlyphs(t *testing.T) {
	c := qt.New(t)
	updated := newTestModel(t, 40, 16)
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeySpace})

	view := stripANSI(newRenderer(rendererOptions{ASCII: true}).render(updated))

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
	firstUpdated := newTestModelWithTarget(t, target, 80, 24)
	secondUpdated := newTestModelWithTarget(t, target, 80, 24)

	firstView := stripANSI(firstUpdated.View())
	secondView := stripANSI(secondUpdated.View())

	c.Assert(firstView, qt.Equals, secondView)
	c.Assert(firstView, qt.Contains, ".")
}

func TestStarfieldStaysSparseOnLargeBoard(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	updated := newTestModelWithTarget(t, Target{Database: "db-specialist", Branch: "main"}, 100, 28)
	glyphs := defaultGlyphSet()

	view := stripANSI(updated.View())

	dimStars := strings.Count(view, glyphs.StarDim)
	brightStars := strings.Count(view, glyphs.StarBright)
	boardCells := (updated.boardWidth() - 2) * (updated.boardHeight() - 2)
	c.Assert(dimStars+brightStars < boardCells*3/100, qt.IsTrue, qt.Commentf("stars=%d cells=%d", dimStars+brightStars, boardCells))
	c.Assert(dimStars > brightStars, qt.IsTrue, qt.Commentf("dim=%d bright=%d", dimStars, brightStars))
	c.Assert(brightStars > 0, qt.IsTrue, qt.Commentf("bright stars=%d", brightStars))
	c.Assert(strings.Count(view, glyphs.EnemyBasic), qt.Equals, len(updated.enemies))
	c.Assert(strings.Count(view, glyphs.Player), qt.Equals, 1)
}

func TestStarfieldAvoidsInitialFormationAndPlayerLane(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	rendered := newTestModelWithTarget(t, Target{Database: "db-specialist", Branch: "main"}, 100, 28)
	glyphs := defaultGlyphSet()

	lines := strings.Split(stripANSI(rendered.View()), "\n")
	boardTop := rendered.headerLineCount()
	for _, enemy := range rendered.enemies {
		for row := enemy.row - 1; row <= enemy.row+1; row++ {
			for col := enemy.col - 2; col <= enemy.col+2; col++ {
				cell := string([]rune(lines[boardTop+row])[col])
				c.Assert(cell, qt.Not(qt.Equals), glyphs.StarDim, qt.Commentf("row=%d col=%d", row, col))
				c.Assert(cell, qt.Not(qt.Equals), glyphs.StarBright, qt.Commentf("row=%d col=%d", row, col))
			}
		}
	}
	for row := rendered.playerRow() - 2; row <= rendered.playerRow(); row++ {
		for col := rendered.playerCol - 2; col <= rendered.playerCol+2; col++ {
			cell := string([]rune(lines[boardTop+row])[col])
			c.Assert(cell, qt.Not(qt.Equals), glyphs.StarDim, qt.Commentf("row=%d col=%d", row, col))
			c.Assert(cell, qt.Not(qt.Equals), glyphs.StarBright, qt.Commentf("row=%d col=%d", row, col))
		}
	}
}

func TestResizeKeepsPlayerWithinBoardAndViewWithinBounds(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newTestModel(t, 100, 28)
	for i := 0; i < 80; i++ {
		model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	}

	resized := resizeModel(t, model, 40, 12)
	lines := strings.Split(resized.View(), "\n")

	c.Assert(resized.playerColumn() < resized.boardWidth()-1, qt.IsTrue)
	c.Assert(resized.playerColumn() >= 1, qt.IsTrue)
	c.Assert(lines, qt.HasLen, 12)
	for _, line := range lines {
		c.Assert(ansi.StringWidth(line) <= 40, qt.IsTrue, qt.Commentf("%q", line))
	}
}

func newTestModel(t *testing.T, width, height int) Model {
	t.Helper()
	return newTestModelWithTarget(t, Target{Database: "pgload", Branch: "main"}, width, height)
}

func newTestModelWithTarget(t *testing.T, target Target, width, height int) Model {
	t.Helper()
	model := NewModel(context.Background(), target, FixtureSnapshots())
	return resizeModel(t, model, width, height)
}

func resizeModel(t *testing.T, model Model, width, height int) Model {
	t.Helper()
	updated, _ := model.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return updated.(Model)
}

func updateKey(t *testing.T, model Model, msg tea.KeyMsg) Model {
	t.Helper()
	updated, _ := model.Update(msg)
	return updated.(Model)
}

func updateFrame(t *testing.T, model Model, at time.Time) Model {
	t.Helper()
	updated, _ := model.Update(FrameMsg{At: at})
	return updated.(Model)
}

func bulletDeltaAfter(t *testing.T, elapsed time.Duration) float64 {
	t.Helper()
	model := newTestModel(t, 40, 16)
	fired := updateKey(t, model, tea.KeyMsg{Type: tea.KeySpace})
	startRow := fired.bullets[0].row
	updated := updateFrame(t, fired, time.Unix(1, 0))
	updated = updateFrame(t, updated, time.Unix(1, int64(elapsed)))
	return startRow - updated.bullets[0].row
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
