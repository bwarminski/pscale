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
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots(), time.Second)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	view := updated.(Model).View()

	c.Assert(view, qt.Contains, "pgload / main")
	c.Assert(view, qt.Contains, "read-only arcade")
	c.Assert(view, qt.Contains, "^")
	c.Assert(view, qt.Contains, "W")
}

func TestModelMovementKeysMovePlayerWithinBoard(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots(), time.Second)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	start := updated.(Model).PlayerColumn()

	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	left := updated.(Model).PlayerColumn()
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	right := updated.(Model).PlayerColumn()

	c.Assert(left, qt.Equals, start-1)
	c.Assert(right, qt.Equals, start)

	for i := 0; i < 100; i++ {
		updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	}
	c.Assert(updated.(Model).PlayerColumn(), qt.Equals, 1)
}

func TestModelFireCreatesBulletAndFrameMovesIt(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots(), time.Second)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})

	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})
	fired := updated.(Model)
	c.Assert(fired.BulletCount(), qt.Equals, 1)
	startRow := fired.FirstBulletRow()

	updated, _ = fired.Update(FrameMsg{At: time.Unix(1, 0)})

	c.Assert(updated.(Model).BulletCount(), qt.Equals, 1)
	c.Assert(updated.(Model).FirstBulletRow(), qt.Equals, startRow-1)
}

func TestModelPauseStopsAndResumesFrameMovement(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots(), time.Second)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeySpace})
	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	paused := updated.(Model)
	startRow := paused.FirstBulletRow()

	updated, _ = paused.Update(FrameMsg{At: time.Unix(1, 0)})

	c.Assert(updated.(Model).FirstBulletRow(), qt.Equals, startRow)
	c.Assert(updated.(Model).View(), qt.Contains, "paused")

	updated, _ = updated.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	resumed := updated.(Model)
	updated, _ = resumed.Update(FrameMsg{At: time.Unix(2, 0)})

	c.Assert(updated.(Model).FirstBulletRow(), qt.Equals, startRow-1)
}

func TestModelQuitReturnsCommand(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots(), time.Second)

	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})

	c.Assert(cmd, qt.Not(qt.IsNil))
	msg := cmd()
	_, ok := msg.(tea.QuitMsg)
	c.Assert(ok, qt.IsTrue)
}

func TestRenderKeepsOnePlayerShip(t *testing.T) {
	c := qt.New(t)
	model := NewModel(context.Background(), Target{Database: "pgload", Branch: "main"}, FixtureSnapshots(), time.Second)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 16})

	view := updated.(Model).View()

	c.Assert(strings.Count(view, "^"), qt.Equals, 1)
}
