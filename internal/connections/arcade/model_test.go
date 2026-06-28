package arcade

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	qt "github.com/frankban/quicktest"
)

func TestModelInitialViewShowsTargetAndReadOnlyMode(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	view := updated.(Model).View()

	c.Assert(view, qt.Contains, "pgload / main")
	c.Assert(view, qt.Contains, "read-only arcade")
	c.Assert(view, qt.Contains, "^")
	c.Assert(view, qt.Contains, "W")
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
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	paused := updated.(Model)
	startRow := paused.firstBulletRow()

	updated, _ = paused.Update(FrameMsg{At: time.Unix(1, 0)})

	c.Assert(updated.(Model).firstBulletRow(), qt.Equals, startRow)
	c.Assert(updated.(Model).View(), qt.Contains, "paused")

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
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})

	view := updated.(Model).View()

	c.Assert(strings.Count(view, "^"), qt.Equals, 1)
}

func TestViewFitsVisibleTerminalHeight(t *testing.T) {
	c := qt.New(t)
	for _, height := range []int{8, 24} {
		model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots())
		updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: height})

		lines := strings.Split(updated.(Model).View(), "\n")

		c.Assert(lines, qt.HasLen, height)
		c.Assert(lines[0], qt.Contains, "pgload / main")
		c.Assert(lines[0], qt.Contains, "read-only arcade")
	}
}

func TestViewFitsNarrowTerminalWidth(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "db-specialist", Branch: "main"}, FixtureSnapshots())
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 12})

	view := updated.(Model).View()
	lines := strings.Split(view, "\n")

	for _, line := range lines {
		c.Assert(len(line), qt.Not(qt.Equals), 0)
		c.Assert(len(line) <= 40, qt.IsTrue, qt.Commentf("%q", line))
	}
	c.Assert(view, qt.Contains, "db-specialist / main")
	c.Assert(view, qt.Contains, "read-only arcade")
	c.Assert(view, qt.Contains, "score 0")
	c.Assert(view, qt.Contains, "space fire")
	c.Assert(view, qt.Contains, "p/q")
}
