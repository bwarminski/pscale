package arcade

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	qt "github.com/frankban/quicktest"
	"github.com/muesli/termenv"
	live "github.com/planetscale/cli/internal/connections"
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
}

func TestModelInitFetchesInitialSnapshot(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		connectionSnapshot(10, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)

	msg := runFetchCommand(t, model.Init())
	updated, _ := model.Update(msg)
	got := updated.(Model)

	c.Assert(client.calls, qt.DeepEquals, []live.SortMode{live.SortByDuration})
	c.Assert(got.loadingSnapshot, qt.IsFalse)
	c.Assert(got.hasSnapshot, qt.IsTrue)
	c.Assert(got.connectionCount(), qt.Equals, 1)
}

func TestModelRefreshTickFetchesNextSnapshot(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		connectionSnapshot(10, live.SortByDuration),
		connectionSnapshot(20, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)

	updated, cmd := model.Update(snapshotTickMsg{})
	model = updated.(Model)
	c.Assert(model.loadingSnapshot, qt.IsTrue)
	updated, _ = model.Update(runFetchCommand(t, cmd))
	model = updated.(Model)

	c.Assert(client.calls, qt.DeepEquals, []live.SortMode{live.SortByDuration, live.SortByDuration})
	c.Assert(model.connectionCount(), qt.Equals, 1)
	c.Assert(model.lastSnapshot.Connections[0].PID, qt.Equals, 20)
}

func TestModelSnapshotTickDoesNotStartOverlappingFetch(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		connectionSnapshot(10, live.SortByDuration),
		connectionSnapshot(20, live.SortByDuration),
		connectionSnapshot(30, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)

	updated, firstRefresh := model.Update(snapshotTickMsg{})
	model = updated.(Model)
	updated, secondRefresh := model.Update(snapshotTickMsg{})
	model = updated.(Model)
	c.Assert(runFetchCommandOK(t, secondRefresh), qt.IsFalse)
	updated, _ = model.Update(runFetchCommand(t, firstRefresh))
	model = updated.(Model)

	c.Assert(client.calls, qt.DeepEquals, []live.SortMode{live.SortByDuration, live.SortByDuration})
	c.Assert(model.lastSnapshot.Connections[0].PID, qt.Equals, 20)
}

func TestModelInitialSnapshotTickDoesNotOverlapInitialFetch(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		connectionSnapshot(10, live.SortByDuration),
		connectionSnapshot(20, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)

	updated, cmd := model.Update(snapshotTickMsg{})
	model = updated.(Model)

	c.Assert(model.loadingSnapshot, qt.IsTrue)
	c.Assert(runFetchCommandOK(t, cmd), qt.IsFalse)
	c.Assert(client.calls, qt.HasLen, 0)
}

func TestModelSnapshotRefreshIsSeparateFromFrameAnimation(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		connectionSnapshot(10, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)

	updated, cmd := model.Update(FrameMsg{At: time.Unix(1, 0)})
	model = updated.(Model)

	c.Assert(runFetchCommandOK(t, cmd), qt.IsFalse)
	c.Assert(client.calls, qt.DeepEquals, []live.SortMode{live.SortByDuration})
	c.Assert(model.connectionCount(), qt.Equals, 1)
}

func TestModelDegradedRefreshKeepsLastGoodSnapshot(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		connectionSnapshot(10, live.SortByDuration),
		degradedSnapshot(20, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)

	updated, cmd := model.Update(snapshotTickMsg{})
	model = updated.(Model)
	updated, _ = model.Update(runFetchCommand(t, cmd))
	model = updated.(Model)

	c.Assert(model.connectionCount(), qt.Equals, 1)
	c.Assert(model.lastSnapshot.Connections[0].PID, qt.Equals, 10)
	c.Assert(model.consecutiveErrors, qt.Equals, 1)
	c.Assert(model.lastSnapshotError, qt.Not(qt.Equals), "")
}

func TestModelDegradedRefreshKeepsLastGoodCombatProjection(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		connectionSnapshot(10, live.SortByDuration),
		degradedSnapshot(20, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)
	model.titleVisible = false
	model.syncCombatProjection()
	c.Assert(model.combatEnemies, qt.HasLen, 1)

	model.combatEnemies = nil

	updated, cmd := model.Update(snapshotTickMsg{})
	model = updated.(Model)
	updated, _ = model.Update(runFetchCommand(t, cmd))
	model = updated.(Model)

	c.Assert(model.lastSnapshot.Connections[0].PID, qt.Equals, 10)
	c.Assert(model.combatEnemies, qt.HasLen, 1)
}

func TestModelInitialDegradedSnapshotCanRender(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		degradedSnapshot(20, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)

	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)

	c.Assert(model.hasSnapshot, qt.IsTrue)
	c.Assert(model.connectionCount(), qt.Equals, 1)
	c.Assert(model.lastSnapshot.Connections[0].PID, qt.Equals, 20)
	c.Assert(model.consecutiveErrors, qt.Equals, 1)
	c.Assert(model.lastSnapshotError, qt.Not(qt.Equals), "")
	c.Assert(stripANSI(model.View()), qt.Contains, "CONNECTIONS 001")
}

func TestHUDShowsSnapshotFreshness(t *testing.T) {
	c := qt.New(t)
	capturedAt := time.Unix(10, 0)
	model := newModelWithSnapshot(t, live.NewConnectionList(capturedAt, []live.Connection{{
		PID:       10,
		Instance:  "primary",
		State:     "active",
		QueryText: "select 1",
	}}, live.SortByDuration))
	model.now = func() time.Time {
		return capturedAt.Add(2 * time.Second)
	}

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "CONNECTIONS 001")
	c.Assert(view, qt.Contains, "2s AGO")
}

func TestHUDKeepsLastSnapshotAfterRefreshError(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{
		lists: []live.ConnectionList{
			connectionSnapshot(10, live.SortByDuration),
		},
		errs: []error{nil, errors.New("refresh failed")},
	}
	model := newLiveTestModel(t, client, live.SortByDuration)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)

	updated, cmd := model.Update(snapshotTickMsg{})
	model = updated.(Model)
	updated, _ = model.Update(runFetchCommand(t, cmd))
	model = updated.(Model)

	c.Assert(model.connectionCount(), qt.Equals, 1)
	c.Assert(stripANSI(model.View()), qt.Contains, "REFRESH ERROR")
}

func TestSnapshotDoesNotCreateEnemiesBeforeWaveSystem(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		connectionSnapshot(10, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)

	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = resizeModel(t, updated.(Model), 80, 24)

	c.Assert(model.hasSnapshot, qt.IsTrue)
	c.Assert(model.connectionCount(), qt.Equals, 1)
	c.Assert(model.enemies, qt.HasLen, 0)
	c.Assert(stripANSI(model.View()), qt.Not(qt.Contains), defaultGlyphSet().EnemyBasic)
}

func TestQuietCruiseIncludesEmptyIdleAndSleepSnapshots(t *testing.T) {
	for _, tt := range []struct {
		name        string
		connections []live.Connection
	}{
		{name: "empty"},
		{name: "blank state", connections: []live.Connection{{PID: 10, Instance: "primary"}}},
		{name: "idle", connections: []live.Connection{{PID: 10, Instance: "primary", State: " idle "}}},
		{name: "sleep", connections: []live.Connection{{PID: 10, Instance: "primary", State: "SLEEP"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := qt.New(t)
			forceUnicodeForTest(t)
			model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), tt.connections, live.SortByDuration))
			model.titleVisible = false
			view := stripANSI(model.View())

			c.Assert(model.cruiseStatus(), qt.Equals, cruiseQuiet)
			c.Assert(view, qt.Contains, "QUIET")
			c.Assert(view, qt.Not(qt.Contains), defaultGlyphSet().EnemyBasic)
		})
	}
}

func TestProjectCombatEntitiesClassifiesRows(t *testing.T) {
	c := qt.New(t)
	start := time.Unix(10, 0)
	xactID := "tx-10"
	queryID := "query-30"
	list := live.NewConnectionList(start, []live.Connection{
		{PID: 10, Instance: "primary", State: "active", TransactionID: &xactID, QueryText: "select pg_sleep(10)"},
		{PID: 20, Instance: "primary", State: "active", BlockedBy: []int{10}, WaitEventType: "Lock", WaitEvent: "transactionid"},
		{PID: 30, Instance: "primary", State: "active", QueryID: &queryID, WaitEventType: "Client", WaitEvent: "ClientRead"},
		{PID: 40, Instance: "primary", State: "idle in transaction"},
		{PID: 50, Instance: "primary", State: "active", WaitEventType: "IO", WaitEvent: "DataFileRead"},
		{PID: 60, Instance: "primary", State: "active", WaitEventType: "LWLock", WaitEvent: "BufferContent"},
	}, live.SortByBlocked)

	entities := projectCombatEntities(list)

	c.Assert(entities, qt.HasLen, 6)
	c.Assert(entities[0].Class, qt.Equals, enemyClassBlocker)
	c.Assert(entities[1].Class, qt.Equals, enemyClassBlocked)
	c.Assert(entities[2].Class, qt.Equals, enemyClassClientWait)
	c.Assert(entities[3].Class, qt.Equals, enemyClassIdleTransaction)
	c.Assert(entities[4].Class, qt.Equals, enemyClassIOWait)
	c.Assert(entities[5].Class, qt.Equals, enemyClassInternalWait)
	c.Assert(entities[0].ID, qt.Not(qt.Equals), "")
	c.Assert(entities[0].ColorKey, qt.Not(qt.Equals), "")
}

func TestProjectCombatEntitiesClassifiesLockWaitWithoutBlockingGraph(t *testing.T) {
	c := qt.New(t)
	list := live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", WaitEventType: "Lock", WaitEvent: "tuple"},
	}, live.SortByDuration)

	entities := projectCombatEntities(list)

	c.Assert(entities, qt.HasLen, 1)
	c.Assert(entities[0].Class, qt.Equals, enemyClassLockWait)
}

func TestProjectCombatEntitiesIgnoresQuietRows(t *testing.T) {
	c := qt.New(t)
	list := live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "idle"},
		{PID: 11, Instance: "primary", State: "sleep"},
		{PID: 12, Instance: "primary"},
	}, live.SortByDuration)

	c.Assert(projectCombatEntities(list), qt.HasLen, 0)
}

func TestCombatHitScoresExplodesAndSuppressesEnemy(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	model.syncCombatProjection()
	c.Assert(model.combatEnemies, qt.HasLen, 1)
	enemy := model.combatEnemies[0]
	model.bullets = []bullet{{row: float64(enemy.Row + enemy.Hitbox.Row), col: enemy.Col + enemy.Hitbox.Col}}

	model.advanceCombat(50 * time.Millisecond)

	c.Assert(model.score, qt.Equals, 100)
	c.Assert(model.bullets, qt.HasLen, 0)
	c.Assert(model.effects, qt.HasLen, 1)
	c.Assert(model.effects[0].Col, qt.Equals, enemy.Col+enemy.Hitbox.Col+enemy.Hitbox.Width/2)
	c.Assert(model.suppressedEnemies[enemy.ID].Remaining > 0, qt.IsTrue)
}

func TestCombatHitScoresEnemyOncePerResolvePass(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	model.syncCombatProjection()
	c.Assert(model.combatEnemies, qt.HasLen, 1)
	enemy := model.combatEnemies[0]
	hit := bullet{row: float64(enemy.Row + enemy.Hitbox.Row), col: enemy.Col + enemy.Hitbox.Col}
	model.bullets = []bullet{hit, hit}

	model.advanceCombat(50 * time.Millisecond)

	c.Assert(model.score, qt.Equals, hitScore)
	c.Assert(model.effects, qt.HasLen, 1)
	c.Assert(model.bullets, qt.HasLen, 0)
}

func TestCombatHitResolvesBeforeBulletMovement(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	model.syncCombatProjection()
	enemy := model.combatEnemies[0]
	model.bullets = []bullet{{row: float64(enemy.Row + enemy.Hitbox.Row), col: enemy.Col + enemy.Hitbox.Col}}

	model.advanceCombat(250 * time.Millisecond)

	c.Assert(model.score, qt.Equals, hitScore)
	c.Assert(model.bullets, qt.HasLen, 0)
	c.Assert(model.effects, qt.HasLen, 1)
	c.Assert(model.effects[0].Col, qt.Equals, enemy.Col+enemy.Hitbox.Col+enemy.Hitbox.Width/2)
}

func TestCombatSweptBulletHitCatchesOneRowHitbox(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	model.syncCombatProjection()
	c.Assert(model.combatEnemies, qt.HasLen, 1)

	enemy := model.combatEnemies[0]
	enemy.Hitbox = rect{
		Row:    enemy.Hitbox.Row + enemy.Hitbox.Height - 1,
		Col:    enemy.Hitbox.Col,
		Width:  enemy.Hitbox.Width,
		Height: 1,
	}
	model.combatEnemies[0] = enemy
	model.bullets = []bullet{{
		row: float64(enemy.Row + enemy.Hitbox.Row + 3),
		col: enemy.Col + enemy.Hitbox.Col,
	}}

	model.advanceCombat(250 * time.Millisecond)

	c.Assert(model.score, qt.Equals, hitScore)
	c.Assert(model.bullets, qt.HasLen, 0)
	c.Assert(model.effects, qt.HasLen, 1)
	c.Assert(model.suppressedEnemies[enemy.ID].Remaining > 0, qt.IsTrue)
	c.Assert(model.combatEnemies, qt.HasLen, 0)
}

func TestCombatSweptBulletMotionCanHitBeforeLeavingBoard(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	model.syncCombatProjection()
	c.Assert(model.combatEnemies, qt.HasLen, 1)

	enemy := model.combatEnemies[0]
	enemy.Row = 1
	enemy.Hitbox = rect{
		Row:    0,
		Col:    enemy.Hitbox.Col,
		Width:  enemy.Hitbox.Width,
		Height: 1,
	}
	model.combatEnemies[0] = enemy
	model.bullets = []bullet{{
		row: 3.0,
		col: enemy.Col + enemy.Hitbox.Col,
	}}

	motions := model.advanceBullets(250 * time.Millisecond)
	model.resolveBulletPathHits(motions)

	c.Assert(model.score, qt.Equals, hitScore)
	c.Assert(model.bullets, qt.HasLen, 0)
	c.Assert(model.effects, qt.HasLen, 1)
	c.Assert(model.combatEnemies, qt.HasLen, 0)
}

func TestCombatViewShowsScoreFireAndEnemySprite(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	model.syncCombatProjection()

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "SCORE")
	c.Assert(view, qt.Contains, "SPACE FIRE")
	c.Assert(view, qt.Contains, "▼")
}

func TestCombatViewSuppressesQuietStatusAndMessage(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model.quietMessage = "No meaningful traffic detected. Enjoy the stars."
	model.combatEnemies = []combatEnemy{{
		ID:       "debug-1",
		Class:    enemyClassActive,
		ColorKey: "debug-1",
		Row:      4,
		Col:      4,
		Hitbox:   enemySpriteFor(enemyClassActive, spriteTierNormal).Hitbox,
	}}
	model.score = hitScore

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "COMBAT")
	c.Assert(view, qt.Contains, "SCORE 000100")
	c.Assert(view, qt.Not(qt.Contains), "QUIET")
	c.Assert(view, qt.Not(qt.Contains), "No meaningful traffic detected")
}

func TestScoreOnlyViewAllowsQuietStatusAndMessage(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model.quietMessage = "No meaningful traffic detected. Enjoy the stars."
	model.score = hitScore

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "QUIET")
	c.Assert(view, qt.Contains, "No meaningful traffic detected")
	c.Assert(view, qt.Contains, "SCORE 000100")
	c.Assert(view, qt.Not(qt.Contains), "COMBAT")
}

func TestCombatViewKeepsRefreshErrorStatus(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model.lastSnapshotError = "refresh failed"
	model.combatEnemies = []combatEnemy{{
		ID:       "debug-1",
		Class:    enemyClassActive,
		ColorKey: "debug-1",
		Row:      4,
		Col:      4,
		Hitbox:   enemySpriteFor(enemyClassActive, spriteTierNormal).Hitbox,
	}}

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "REFRESH ERROR")
	c.Assert(view, qt.Not(qt.Contains), "COMBAT")
	c.Assert(view, qt.Contains, "SCORE")
}

func TestCompactCombatViewUsesOneCellEnemy(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 50, 18)
	model.syncCombatProjection()

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "▼")
	c.Assert(view, qt.Not(qt.Contains), "\\█/")
}

func TestCombatExplosionRendersMultiCellFramesAndExpires(t *testing.T) {
	c := qt.New(t)

	frame1 := explosionCells(combatEffect{Row: 8, Col: 8, Remaining: effectDuration, Age: 0})
	c.Assert(explosionGlyphsByPoint(frame1), qt.DeepEquals, map[point]string{
		{row: 8, col: 8}: "✦",
	})

	frame2 := explosionCells(combatEffect{Row: 8, Col: 8, Remaining: effectDuration / 2, Age: effectDuration / 2})
	c.Assert(explosionGlyphsByPoint(frame2), qt.DeepEquals, map[point]string{
		{row: 7, col: 7}: "╲",
		{row: 7, col: 8}: "│",
		{row: 7, col: 9}: "╱",
		{row: 8, col: 7}: "─",
		{row: 8, col: 8}: "✦",
		{row: 8, col: 9}: "─",
		{row: 9, col: 7}: "╱",
		{row: 9, col: 8}: "│",
		{row: 9, col: 9}: "╲",
	})

	frame3 := explosionCells(combatEffect{Row: 8, Col: 8, Remaining: effectDuration / 6, Age: effectDuration - effectDuration/6})
	c.Assert(explosionGlyphsByPoint(frame3), qt.DeepEquals, map[point]string{
		{row: 7, col: 7}: ".",
		{row: 7, col: 9}: ".",
		{row: 8, col: 8}: ".",
		{row: 9, col: 7}: ".",
		{row: 9, col: 9}: ".",
	})
}

func explosionGlyphsByPoint(cells []explosionCell) map[point]string {
	glyphs := make(map[point]string, len(cells))
	for _, cell := range cells {
		glyphs[cell.point] = cell.glyph
	}
	return glyphs
}

func TestAdvanceEffectsIncrementsAgeAndExpires(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.effects = []combatEffect{{Row: 8, Col: 8, Remaining: effectDuration, Age: 0}}

	model.advanceEffects(50 * time.Millisecond)
	c.Assert(model.effects, qt.HasLen, 1)
	c.Assert(model.effects[0].Remaining, qt.Equals, effectDuration-50*time.Millisecond)
	c.Assert(model.effects[0].Age, qt.Equals, 50*time.Millisecond)

	model.advanceEffects(effectDuration)
	c.Assert(model.effects, qt.HasLen, 0)
}

func TestCombatExplosionFrameStaysInsideBoard(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 30, 12)
	model.effects = []combatEffect{{Row: 1, Col: 1, Remaining: effectDuration / 2, Age: effectDuration / 2}}

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "✦")
	assertViewWithinWidth(c, view, model.boardWidth())
}

func TestCombatViewDistinguishesClassesWithoutANSIColor(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
		{PID: 20, Instance: "primary", State: "active", WaitEventType: "Lock", WaitEvent: "tuple"},
		{PID: 30, Instance: "primary", State: "active", WaitEventType: "Client", WaitEvent: "ClientRead"},
		{PID: 40, Instance: "primary", State: "idle in transaction"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 100, 28)
	model.syncCombatProjection()

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "▼")
	c.Assert(view, qt.Contains, "◆█◆")
	c.Assert(view, qt.Contains, "≋█≋")
	c.Assert(view, qt.Contains, "~█~")
}

func TestEnemySpritePulseChangesRenderedFrameWithoutChangingHitbox(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	spec := enemySpriteFor(enemyClassActive, spriteTierForBoard(model.boardWidth(), model.boardHeight()))
	model.combatEnemies = []combatEnemy{
		{ID: "enemy-a", Class: enemyClassActive, ColorKey: "fingerprint-a", Row: 4, Col: 4, Hitbox: spec.Hitbox},
	}

	first := model
	first.frameBucket = 0
	second := model
	second.frameBucket = 10

	firstView := stripANSI(first.View())
	secondView := stripANSI(second.View())

	c.Assert(firstView, qt.Contains, "\\█/")
	c.Assert(secondView, qt.Contains, "<█>")
	c.Assert(enemySpriteFor(enemyClassActive, spriteTierNormal).Hitbox, qt.DeepEquals, spec.Hitbox)
}

func TestEnemySpritePulseDoesNotMismatchASCIIFallback(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	spec := enemySpriteFor(enemyClassActive, spriteTierForBoard(model.boardWidth(), model.boardHeight()))
	model.combatEnemies = []combatEnemy{
		{ID: "enemy-a", Class: enemyClassActive, ColorKey: "fingerprint-a", Row: 4, Col: 4, Hitbox: spec.Hitbox},
	}
	model.frameBucket = 10

	view := stripANSI(newRenderer(rendererOptions{ASCII: true}).render(model))

	c.Assert(view, qt.Contains, "/#/")
	c.Assert(view, qt.Contains, " V ")
	c.Assert(view, qt.Not(qt.Contains), "<█>")
}

func TestCombatSpriteUsesMultipleANSIStylesWithinSingleEnemy(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()

	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	spec := enemySpriteFor(enemyClassLockWait, spriteTierForBoard(model.boardWidth(), model.boardHeight()))
	model.combatEnemies = []combatEnemy{
		{ID: "enemy-a", Class: enemyClassLockWait, ColorKey: "fingerprint-a", Row: 4, Col: 4, Hitbox: spec.Hitbox},
	}

	renderer := newRenderer(rendererOptions{})
	view := model.View()
	shell := renderer.spriteStyle("fingerprint-a", spriteRoleShell).Render("◆")
	core := renderer.spriteStyle("fingerprint-a", spriteRoleCoreHot).Render("█")
	stripped := stripANSI(view)

	c.Assert(shell, qt.Not(qt.Equals), core)
	c.Assert(view, qt.Contains, shell)
	c.Assert(view, qt.Contains, core)
	c.Assert(stripped, qt.Contains, "◆█◆")
}

func TestFingerprintColorRendersDifferentShellStylesForSameClass(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()

	renderer := newRenderer(rendererOptions{})
	shellA := renderer.spriteStyle("fingerprint-a", spriteRoleShell).Render("▼")
	shellB := renderer.spriteStyle("fingerprint-b", spriteRoleShell).Render("▼")

	c.Assert(shellA, qt.Not(qt.Equals), shellB)
}

func TestPlayerSpriteRendersCompactAndNormalTiers(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	compact := resizeModel(t, newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration)), 50, 18)
	normal := resizeModel(t, newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration)), 80, 24)
	compact.titleVisible = false
	normal.titleVisible = false

	compactView := stripANSI(compact.View())
	normalView := stripANSI(normal.View())

	c.Assert(compactView, qt.Contains, "▲")
	c.Assert(normalView, qt.Contains, " ▲ ")
	c.Assert(normalView, qt.Contains, "/█\\")
	c.Assert(normalView, qt.Not(qt.Contains), "╭▲╮")
	c.Assert(normalView, qt.Not(qt.Contains), "╰█╯")
	c.Assert(normalView, qt.Not(qt.Contains), "╨╨")
}

func TestPlayerNormalSpriteUsesRequestedFighterGeometry(t *testing.T) {
	c := qt.New(t)
	player := playerSpriteFor(spriteTierNormal)

	c.Assert(player.Rows, qt.DeepEquals, []string{" ▲ ", "/█\\"})
	c.Assert(player.Width, qt.Equals, 3)
	c.Assert(player.Height, qt.Equals, 2)
	c.Assert(player.Hitbox, qt.DeepEquals, rect{Row: 0, Col: 0, Width: 3, Height: 2})
	c.Assert(player.Muzzle, qt.DeepEquals, spritePoint{Row: 0, Col: 1})
	c.Assert(player.Cells[0][1].Role, qt.Equals, spriteRolePlayerNose)
	c.Assert(player.Cells[1][0].Role, qt.Equals, spriteRolePlayerWing)
	c.Assert(player.Cells[1][1].Role, qt.Equals, spriteRolePlayerBody)
	c.Assert(player.Cells[1][2].Role, qt.Equals, spriteRolePlayerWing)
}

func TestPlayerNormalSpriteUsesMultipleANSIStyles(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()

	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)

	renderer := newRenderer(rendererOptions{})
	view := renderer.render(model)

	nose := renderer.playerStyle(spriteRolePlayerNose).Render("▲")
	body := renderer.playerStyle(spriteRolePlayerBody).Render("█")
	wingLeft := renderer.playerStyle(spriteRolePlayerWing).Render("/")
	wingRight := renderer.playerStyle(spriteRolePlayerWing).Render("\\")
	stripped := stripANSI(view)

	c.Assert(view, qt.Contains, nose)
	c.Assert(view, qt.Contains, body)
	c.Assert(view, qt.Contains, wingLeft)
	c.Assert(view, qt.Contains, wingRight)
	c.Assert(nose, qt.Not(qt.Equals), body)
	c.Assert(wingLeft, qt.Not(qt.Equals), body)
	c.Assert(stripped, qt.Contains, " ▲ ")
	c.Assert(stripped, qt.Contains, "/█\\")
}

func TestSuppressedLiveEnemyReappearsAfterTTL(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select pg_sleep(10)"},
	}, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	model.syncCombatProjection()
	enemy := model.combatEnemies[0]
	model.suppressedEnemies = map[string]suppressedEnemy{enemy.ID: {Remaining: enemySuppressionDuration}}

	model.advanceCombat(enemySuppressionDuration + time.Millisecond)
	model.syncCombatProjection()

	c.Assert(model.combatEnemies, qt.HasLen, 1)
}

func TestDebugScenarioKeysRequireDebugMode(t *testing.T) {
	c := qt.New(t)
	baseModel := func() Model {
		model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
		model.titleVisible = false
		model = resizeModel(t, model, 80, 24)
		model.scenarioEnemies = []scenarioEnemy{{ID: "debug-1", Class: enemyClassLockWait}}
		model.effects = []combatEffect{{Row: 5, Col: 5, Remaining: effectDuration}}
		model.suppressedEnemies = map[string]suppressedEnemy{"debug-1": {Remaining: enemySuppressionDuration}}
		model.debugScenarioClass = enemyClassClientWait
		model.debugScenarioSerial = 1
		model.syncCombatProjection()
		return model
	}

	spawnAttempt := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})
	cycleAttempt := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("]")})
	clearAttempt := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("0")})

	c.Assert(spawnAttempt.debugScenarioSerial, qt.Equals, 1)
	c.Assert(spawnAttempt.scenarioEnemies, qt.HasLen, 1)
	c.Assert(cycleAttempt.debugScenarioClass, qt.Equals, enemyClassClientWait)
	c.Assert(clearAttempt.scenarioEnemies, qt.HasLen, 1)
	c.Assert(clearAttempt.effects, qt.HasLen, 1)
	c.Assert(clearAttempt.suppressedEnemies["debug-1"].Remaining, qt.Equals, enemySuppressionDuration)
}

func TestPausedGameplayKeysDoNotMutateState(t *testing.T) {
	c := qt.New(t)
	baseModel := func() Model {
		model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration)).WithDebugScenarios(true)
		model.titleVisible = false
		model.paused = true
		model = resizeModel(t, model, 80, 24)
		model.scenarioEnemies = []scenarioEnemy{{ID: "debug-1", Class: enemyClassLockWait}}
		model.debugScenarioClass = enemyClassClientWait
		model.debugScenarioSerial = 1
		model.syncCombatProjection()
		return model
	}

	left := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	right := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	space := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeySpace})
	spawn := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})
	cycle := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("]")})
	clear := updateKey(t, baseModel(), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("0")})

	c.Assert(left.playerCol, qt.Equals, baseModel().playerCol)
	c.Assert(right.playerCol, qt.Equals, baseModel().playerCol)
	c.Assert(space.bullets, qt.HasLen, 0)
	c.Assert(spawn.debugScenarioSerial, qt.Equals, 1)
	c.Assert(spawn.scenarioEnemies, qt.HasLen, 1)
	c.Assert(cycle.debugScenarioClass, qt.Equals, enemyClassClientWait)
	c.Assert(clear.scenarioEnemies, qt.HasLen, 1)
}

func TestPausedStateStillAllowsQuitAndPauseToggle(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model.paused = true
	model = resizeModel(t, model, 80, 24)

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	unpaused := updated.(Model)
	quitModel, quitCmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	quitMsg, ok := commandMsg(t, quitCmd)
	_, isQuit := quitMsg.(tea.QuitMsg)

	c.Assert(unpaused.paused, qt.IsFalse)
	c.Assert(quitModel.(Model).paused, qt.IsTrue)
	c.Assert(ok, qt.IsTrue)
	c.Assert(isQuit, qt.IsTrue)
	c.Assert(cmd, qt.IsNil)
}

func TestDebugScenarioEnemySurvivesFrameAndCanBeHitWithoutLiveActivity(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration)).WithDebugScenarios(true)
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})

	c.Assert(model.debugScenarioClass, qt.Equals, enemyClassActive)
	c.Assert(model.scenarioEnemies, qt.HasLen, 1)
	c.Assert(model.combatEnemies, qt.HasLen, 1)

	model = updateFrame(t, model, time.Unix(12, 0))
	model = updateFrame(t, model, time.Unix(12, int64(50*time.Millisecond)))
	c.Assert(model.combatEnemies, qt.HasLen, 1)

	updated, _ := model.Update(snapshotMsg{list: live.NewConnectionList(time.Unix(13, 0), nil, live.SortByDuration)})
	model = updated.(Model)
	c.Assert(model.scenarioEnemies, qt.HasLen, 1)
	c.Assert(model.combatEnemies, qt.HasLen, 1)

	enemy := model.combatEnemies[0]
	model.bullets = []bullet{{
		row: float64(enemy.Row + enemy.Hitbox.Row),
		col: enemy.Col + enemy.Hitbox.Col,
	}}

	model.advanceCombat(50 * time.Millisecond)

	c.Assert(model.score, qt.Equals, hitScore)
	c.Assert(model.effects, qt.HasLen, 1)
	c.Assert(model.suppressedEnemies[enemy.ID].Remaining > 0, qt.IsTrue)
}

func TestDebugScenarioCycleCanSpawnWaitClassSprites(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration)).WithDebugScenarios(true)
	model.titleVisible = false
	model = resizeModel(t, model, 100, 28)

	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("]")})
	c.Assert(model.debugScenarioClass, qt.Equals, enemyClassLockWait)
	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})

	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("]")})
	c.Assert(model.debugScenarioClass, qt.Equals, enemyClassClientWait)
	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})

	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("]")})
	c.Assert(model.debugScenarioClass, qt.Equals, enemyClassIOWait)
	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})

	view := stripANSI(model.View())

	c.Assert(model.scenarioEnemies, qt.HasLen, 3)
	c.Assert(model.scenarioEnemies[0].Class, qt.Equals, enemyClassLockWait)
	c.Assert(model.scenarioEnemies[1].Class, qt.Equals, enemyClassClientWait)
	c.Assert(model.scenarioEnemies[2].Class, qt.Equals, enemyClassIOWait)
	c.Assert(view, qt.Contains, "◆█◆")
	c.Assert(view, qt.Contains, "≋█≋")
	c.Assert(view, qt.Contains, "◜█◝")
}

func TestActiveSnapshotShowsActivityDetectedBeforeWaveSystem(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select 1"},
		{PID: 11, Instance: "primary", State: "idle in transaction"},
	}, live.SortByDuration))
	view := stripANSI(model.View())

	c.Assert(model.cruiseStatus(), qt.Equals, cruiseActivity)
	c.Assert(view, qt.Contains, "ACTIVITY DETECTED")
	c.Assert(view, qt.Not(qt.Contains), defaultGlyphSet().EnemyBasic)
}

func TestQuietCruiseMessageAppearsAfterQuietPeriod(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 100, 28)

	c.Assert(stripANSI(model.View()), qt.Not(qt.Contains), "No queries on radar.")

	updated := updateFrame(t, model, time.Unix(1, 0))
	for i := 1; i <= 300; i++ {
		updated = updateFrame(t, updated, time.Unix(1, 0).Add(time.Duration(i)*50*time.Millisecond))
		if containsQuietMessage(stripANSI(updated.View())) {
			break
		}
	}

	c.Assert(containsQuietMessage(stripANSI(updated.View())), qt.IsTrue)
}

func TestQuietCruiseMessageDisappearsWhenActivityArrives(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 100, 28)
	model.quietMessage = "No queries on radar."

	updated, _ := model.Update(snapshotMsg{list: live.NewConnectionList(time.Unix(11, 0), []live.Connection{
		{PID: 10, Instance: "primary", State: "active", QueryText: "select 1"},
	}, live.SortByDuration)})
	model = updated.(Model)

	view := stripANSI(model.View())
	c.Assert(model.cruiseStatus(), qt.Equals, cruiseActivity)
	c.Assert(view, qt.Contains, "COMBAT")
	c.Assert(view, qt.Not(qt.Contains), "ACTIVITY DETECTED")
	c.Assert(containsQuietMessage(view), qt.IsFalse)
}

func TestQuietCruiseMessageDoesNotRenderDuringRefreshError(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model.quietMessage = "No queries on radar."
	model.lastSnapshotError = "refresh failed"

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "REFRESH ERROR")
	c.Assert(containsQuietMessage(view), qt.IsFalse)
}

func TestTitleAbsorbsGameplayKeysUntilStart(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	start := model.playerColumn()

	space := updateKey(t, model, tea.KeyMsg{Type: tea.KeySpace})
	left := updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})

	c.Assert(space.bulletCount(), qt.Equals, 0)
	c.Assert(left.playerColumn(), qt.Equals, start)
}

func TestTitleRemainsVisibleUntilStartAcrossSnapshotStates(t *testing.T) {
	tests := []struct {
		name  string
		model Model
	}{
		{
			name:  "connecting",
			model: resizeModel(t, NewModel(context.Background(), &arcadeClientStub{}, live.SortByDuration, Target{Database: "pgload", Branch: "main"}, time.Second), 80, 24),
		},
		{
			name:  "activity",
			model: newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), []live.Connection{{PID: 10, Instance: "primary", State: "active"}}, live.SortByDuration)),
		},
		{
			name: "refresh error with last good",
			model: func() Model {
				model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
				model.lastSnapshotError = "refresh failed"
				return model
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := qt.New(t)
			forceUnicodeForTest(t)

			view := stripANSI(tt.model.View())

			c.Assert(titleHasQueryBlastBrand(view), qt.IsTrue)
			c.Assert(view, qt.Contains, "LIVE DATABASE ARCADE")
			c.Assert(view, qt.Contains, "PRESS ENTER TO START")
		})
	}
}

func queryBlastMarqueeSubstrings() []string {
	return []string{
		"██████╗ ██╗   ██╗███████╗██████╗ ██╗   ██╗",
		"██╔═══██╗██║   ██║██╔════╝██╔══██╗╚██╗ ██╔╝",
		"██║   ██║██║   ██║█████╗  ██████╔╝ ╚████╔╝ ",
		"██║▄▄ ██║██║   ██║██╔══╝  ██╔══██╗  ╚██╔╝  ",
		"╚██████╔╝╚██████╔╝███████╗██║  ██║   ██║   ",
		" ╚══▀▀═╝ ╚═════╝ ╚══════╝╚═╝  ╚═╝   ╚═╝   ",
		"██████╗ ██╗      █████╗ ███████╗████████╗",
		"██╔══██╗██║     ██╔══██╗██╔════╝╚══██╔══╝",
		"██████╔╝██║     ███████║███████╗   ██║   ",
		"██╔══██╗██║     ██╔══██║╚════██║   ██║   ",
		"██████╔╝███████╗██║  ██║███████║   ██║   ",
		"╚═════╝ ╚══════╝╚═╝  ╚═╝╚══════╝   ╚═╝   ",
		"LIVE DATABASE ARCADE",
		"PRESS ENTER TO START",
	}
}

func titleHasQueryBlastBrand(view string) bool {
	return strings.Contains(view, "QUERY BLAST") || strings.Contains(view, queryBlastMarqueeSubstrings()[0])
}

func TestInitialViewShowsTitleAndStartAffordance(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	view := stripANSI(model.View())

	c.Assert(titleHasQueryBlastBrand(view), qt.IsTrue)
	c.Assert(view, qt.Contains, "LIVE DATABASE ARCADE")
	c.Assert(view, qt.Contains, "PRESS ENTER TO START")
	c.Assert(view, qt.Contains, "READ-ONLY")
}

func TestTallWideViewShowsFullQueryBlastTitle(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model = resizeModel(t, model, 140, 42)

	view := stripANSI(model.View())

	for _, row := range queryBlastMarqueeSubstrings() {
		c.Assert(view, qt.Contains, row, qt.Commentf("missing row %q", row))
	}
	c.Assert(view, qt.Not(qt.Contains), "QUERY BLAST")
}

func TestShortUsableWideViewShowsFullQueryBlastTitle(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()

	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model = resizeModel(t, model, 110, 26)

	view := stripANSI(model.View())

	for _, row := range queryBlastMarqueeSubstrings() {
		c.Assert(view, qt.Contains, row, qt.Commentf("missing row %q", row))
	}
	c.Assert(view, qt.Contains, defaultGlyphSet().Player)
	c.Assert(titleHasBlankRowBeforePlayer(t, view), qt.IsTrue)
	c.Assert(view, qt.Not(qt.Contains), "QUERY BLAST\n")
}

func TestTooShortWideViewUsesCompactTitle(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)

	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model = resizeModel(t, model, 110, 23)

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "QUERY BLAST")
	c.Assert(view, qt.Contains, "LIVE DATABASE ARCADE")
	c.Assert(view, qt.Contains, "PRESS ENTER TO START")
	c.Assert(view, qt.Not(qt.Contains), "██████╗ ██╗   ██╗███████╗██████╗ ██╗   ██╗")
	c.Assert(view, qt.Contains, defaultGlyphSet().Player)
}

func titleHasBlankRowBeforePlayer(t *testing.T, view string) bool {
	t.Helper()
	lines := strings.Split(view, "\n")
	lastTitle := -1
	player := -1
	for i, line := range lines {
		if strings.Contains(line, "PRESS ENTER TO START") {
			lastTitle = i
		}
		if strings.Contains(line, defaultGlyphSet().Player) {
			player = i
		}
	}
	if lastTitle < 0 || player < 0 || lastTitle+1 >= player {
		return false
	}
	separator := strings.Trim(lines[lastTitle+1], " ║|")
	return separator == ""
}

func TestWideShortViewUsesCompactQueryBlastTitle(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model = resizeModel(t, model, 140, 23)

	view := stripANSI(model.View())

	c.Assert(view, qt.Contains, "QUERY BLAST")
	c.Assert(view, qt.Contains, "LIVE DATABASE ARCADE")
	c.Assert(view, qt.Contains, "PRESS ENTER TO START")
	c.Assert(view, qt.Not(qt.Contains), "██████╗ ██╗   ██╗███████╗██████╗ ██╗   ██╗")
}

func TestMinimumTallTitleViewUsesCompactTitleAndShowsPlayer(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	glyphs := defaultGlyphSet()
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model = resizeModel(t, model, 80, 23)

	view := stripANSI(model.View())

	c.Assert(model.boardHeight(), qt.Equals, 21)
	c.Assert(view, qt.Contains, "QUERY BLAST")
	c.Assert(view, qt.Contains, glyphs.Player)
	c.Assert(view, qt.Not(qt.Contains), "██████╗ ██╗   ██╗███████╗██████╗ ██╗   ██╗")
}

func TestCruiseHUDOmitsCombatLabelsAndSpaceCreatesLocalBullets(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false

	view := stripANSI(model.View())

	c.Assert(view, qt.Not(qt.Contains), "SCORE")
	c.Assert(view, qt.Not(qt.Contains), "FIRE")

	space := updateKey(t, model, tea.KeyMsg{Type: tea.KeySpace})
	enter := updateKey(t, model, tea.KeyMsg{Type: tea.KeyEnter})

	c.Assert(space.bulletCount(), qt.Equals, 1)
	c.Assert(space.score, qt.Equals, 0)
	c.Assert(space.enemies, qt.HasLen, 0)
	c.Assert(enter.bulletCount(), qt.Equals, 0)
}

func TestPlayerBulletStartsAtSpriteMuzzle(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	spec := playerSpriteFor(spriteTierForBoard(model.boardWidth(), model.boardHeight()))

	model = updateKey(t, model, tea.KeyMsg{Type: tea.KeySpace})

	c.Assert(model.bullets, qt.HasLen, 1)
	c.Assert(model.bullets[0].row, qt.Equals, float64(model.playerRow()+spec.Muzzle.Row-1))
	c.Assert(model.bullets[0].col, qt.Equals, model.playerCol+spec.Muzzle.Col)
}

func TestPlayerMovementClampsWholeSpriteInsideBoard(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 80, 24)
	spec := playerSpriteFor(spriteTierForBoard(model.boardWidth(), model.boardHeight()))

	for i := 0; i < 200; i++ {
		model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	}

	c.Assert(model.playerCol+spec.Width, qt.Equals, model.boardWidth()-1)
}

func TestCruiseStarfieldMovesAcrossFrames(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	glyphs := defaultGlyphSet()
	before := stripANSI(model.View())

	updated := updateFrame(t, model, time.Unix(1, 0))
	for i := 1; i <= 8; i++ {
		updated = updateFrame(t, updated, time.Unix(1, int64(time.Duration(i)*50*time.Millisecond)))
	}
	after := stripANSI(updated.View())

	c.Assert(after, qt.Not(qt.Equals), before)
	c.Assert(after, qt.Contains, glyphs.Player)
}

func TestCruiseStarfieldMovesAtReferenceSpeed(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model = resizeModel(t, model, 80, 24)
	startOffset := model.starScrollOffset()
	at := time.Unix(1, 0)

	model = updateFrame(t, model, at)
	for i := 1; i <= 20; i++ {
		model = updateFrame(t, model, at.Add(time.Duration(i)*50*time.Millisecond))
	}

	moved := model.starScrollOffset() - startOffset
	c.Assert(moved >= 5, qt.IsTrue, qt.Commentf("moved=%d", moved))
	c.Assert(moved <= 6, qt.IsTrue, qt.Commentf("moved=%d", moved))
}

func TestCruiseStarfieldSparklesDeterministicallyForSameFrame(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	target := Target{Database: "pgload", Branch: "main"}
	first := newTestModelWithTarget(t, target, 100, 28)
	second := newTestModelWithTarget(t, target, 100, 28)
	first.titleVisible = false
	second.titleVisible = false
	first.frameBucket = 13
	second.frameBucket = 13
	glyphs := defaultGlyphSet()

	firstView := stripANSI(first.View())
	secondView := stripANSI(second.View())

	c.Assert(firstView, qt.Equals, secondView)
	c.Assert(firstView, qt.Contains, glyphs.StarBright)
}

func TestCruiseStarfieldTwinklesPerStarWithoutGlobalFlicker(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 100, 28)
	twinkled := updateFrame(t, model, time.Unix(1, 0))
	for i := 1; i <= 100; i++ {
		twinkled = updateFrame(t, twinkled, time.Unix(1, 0).Add(time.Duration(i)*time.Millisecond))
	}

	before := starCells(stripANSI(model.View()))
	after := starCells(stripANSI(twinkled.View()))

	presenceChanged := changedStarPresence(before, after)
	visible := len(before) + len(after)

	c.Assert(twinkled.starScrollOffset(), qt.Equals, model.starScrollOffset())
	c.Assert(presenceChanged > 0, qt.IsTrue, qt.Commentf("changed=%d", presenceChanged))
	c.Assert(presenceChanged < visible/2, qt.IsTrue, qt.Commentf("changed=%d visible=%d", presenceChanged, visible))
}

func TestCruiseStarfieldPauseFreezesRandomSparkle(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 100, 28)
	model = updateFrame(t, model, time.Unix(1, 0))
	paused := updateKey(t, model, tea.KeyMsg{Type: tea.KeyEsc})

	before := stripANSI(paused.View())
	for i := 1; i <= 20; i++ {
		paused = updateFrame(t, paused, time.Unix(1, 0).Add(time.Duration(i)*50*time.Millisecond))
	}

	c.Assert(stripANSI(paused.View()), qt.Equals, before)
}

func TestCruiseStarfieldDensityStaysQuiet(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.titleVisible = false
	model = resizeModel(t, model, 100, 28)

	view := stripANSI(model.View())
	stars := starCells(view)
	boardCells := (model.boardWidth() - 2) * (model.boardHeight() - 2)

	c.Assert(len(stars) > 0, qt.IsTrue)
	c.Assert(len(stars) < boardCells*2/100, qt.IsTrue, qt.Commentf("stars=%d cells=%d", len(stars), boardCells))
}

func starCells(view string) map[string]string {
	glyphs := defaultGlyphSet()
	cells := map[string]string{}
	for row, line := range strings.Split(view, "\n") {
		for col, cell := range strings.Split(line, "") {
			if cell == glyphs.StarDim || cell == glyphs.StarBright {
				cells[fmt.Sprintf("%d:%d", row, col)] = cell
			}
		}
	}
	return cells
}

func changedStarPresence(before, after map[string]string) int {
	changed := 0
	for key := range before {
		if _, ok := after[key]; !ok {
			changed++
		}
	}
	for key := range after {
		if _, ok := before[key]; !ok {
			changed++
		}
	}
	return changed
}

func containsQuietMessage(view string) bool {
	for _, message := range quietMessages {
		if strings.Contains(view, message) {
			return true
		}
	}
	return false
}

func TestASCIIQuietCruiseRendersTitleStarsAndPlayer(t *testing.T) {
	c := qt.New(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))

	view := stripANSI(newRenderer(rendererOptions{ASCII: true}).render(model))

	c.Assert(view, qt.Contains, "QUERY BLAST")
	c.Assert(view, qt.Contains, "LIVE DATABASE ARCADE")
	c.Assert(view, qt.Contains, "PRESS ENTER TO START")
	c.Assert(view, qt.Contains, "A")
	c.Assert(view, qt.Contains, ".")
	c.Assert(view, qt.Not(qt.Contains), "▲")
}

func TestPausedCruiseViewStaysStableAcrossFrames(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	model.now = func() time.Time { return time.Unix(12, 0) }
	model.titleVisible = false
	paused := updateKey(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	before := stripANSI(paused.View())

	updated := updateFrame(t, paused, time.Unix(1, 0))
	updated = updateFrame(t, updated, time.Unix(1, int64(50*time.Millisecond)))
	after := stripANSI(updated.View())

	c.Assert(after, qt.Equals, before)
	c.Assert(after, qt.Contains, "PAUSED")
}

func TestStartDismissesTitleWithoutFetchingSnapshot(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: []live.ConnectionList{
		live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration),
	}}
	model := newLiveTestModel(t, client, live.SortByDuration)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	c.Assert(client.calls, qt.DeepEquals, []live.SortMode{live.SortByDuration})
	c.Assert(cmd, qt.IsNil)
	c.Assert(model.titleVisible, qt.IsFalse)
	c.Assert(model.bulletCount(), qt.Equals, 0)
	c.Assert(stripANSI(model.View()), qt.Not(qt.Contains), "PRESS ENTER")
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
		{name: "A", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")}, wantDelta: -1},
		{name: "right arrow", key: tea.KeyMsg{Type: tea.KeyRight}, wantDelta: 1},
		{name: "l", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")}, wantDelta: 1},
		{name: "d", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")}, wantDelta: 1},
		{name: "D", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("D")}, wantDelta: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := qt.New(t)
			model := newTestModel(t, 80, 16)
			model.titleVisible = false
			start := model.playerColumn()

			updated := updateKey(t, model, tt.key)

			c.Assert(updated.playerColumn(), qt.Equals, start+tt.wantDelta)
		})
	}
}

func TestModelMovementStaysWithinBoard(t *testing.T) {
	c := qt.New(t)
	model := newTestModel(t, 40, 16)
	model.titleVisible = false

	for i := 0; i < 100; i++ {
		model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	}
	c.Assert(model.playerColumn(), qt.Equals, 1)

	for i := 0; i < 100; i++ {
		model = updateKey(t, model, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	}
	c.Assert(model.playerColumn(), qt.Equals, model.boardWidth()-2)
}

func TestModelSpaceCreatesLocalBulletsInCruise(t *testing.T) {
	c := qt.New(t)
	model := newTestModel(t, 40, 16)
	model.titleVisible = false

	space := updateKey(t, model, tea.KeyMsg{Type: tea.KeySpace})
	enter := updateKey(t, model, tea.KeyMsg{Type: tea.KeyEnter})

	c.Assert(space.bulletCount(), qt.Equals, 1)
	c.Assert(space.firstBulletRow(), qt.Equals, model.playerRow()-1)
	c.Assert(space.score, qt.Equals, 0)
	c.Assert(space.enemies, qt.HasLen, 0)
	c.Assert(enter.bulletCount(), qt.Equals, 0)
}

func TestModelFrameMessagesAdvanceCruiseAnimation(t *testing.T) {
	c := qt.New(t)
	model := newTestModel(t, 40, 16)

	updated := updateFrame(t, model, time.Unix(1, 0))
	updated = updateFrame(t, updated, time.Unix(1, int64(100*time.Millisecond)))

	c.Assert(updated.frameBucket, qt.Equals, model.frameBucket+2)
}

func TestModelFrameIntervalAdaptsToViewportWidth(t *testing.T) {
	tests := []struct {
		name  string
		width int
		want  time.Duration
	}{
		{name: "normal", width: 80, want: 50 * time.Millisecond},
		{name: "wide", width: 120, want: 75 * time.Millisecond},
		{name: "very wide", width: 180, want: 100 * time.Millisecond},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := qt.New(t)
			model := newTestModel(t, 80, 24)

			updated := resizeModel(t, model, tt.width, 24)

			c.Assert(updated.frameInterval, qt.Equals, tt.want)
		})
	}
}

func TestModelPauseKeysTogglePause(t *testing.T) {
	tests := []struct {
		name string
		key  tea.KeyMsg
	}{
		{name: "esc", key: tea.KeyMsg{Type: tea.KeyEsc}},
		{name: "p", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")}},
		{name: "P", key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("P")}},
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

func TestModelQuitKeysReturnQuitCommand(t *testing.T) {
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("q")},
		{Type: tea.KeyRunes, Runes: []rune("Q")},
		{Type: tea.KeyCtrlC},
	} {
		t.Run(key.String(), func(t *testing.T) {
			c := qt.New(t)
			model := newTestModel(t, 40, 16)

			_, cmd := model.Update(key)

			c.Assert(cmd, qt.IsNotNil)
		})
	}
}

func TestModelPauseStopsAndResumesFrameAnimation(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	model := newTestModel(t, 40, 16)
	paused := updateKey(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	startBucket := paused.frameBucket

	updated := updateFrame(t, paused, time.Unix(1, 0))

	c.Assert(updated.frameBucket, qt.Equals, startBucket)
	c.Assert(stripANSI(updated.View()), qt.Contains, "PAUSED")

	resumed := updateKey(t, updated, tea.KeyMsg{Type: tea.KeyEsc})
	updated = updateFrame(t, resumed, time.Unix(1, int64(100*time.Millisecond)))

	c.Assert(updated.frameBucket, qt.Equals, startBucket+1)
}

func TestModelPausedTimeDoesNotAccumulateIntoResume(t *testing.T) {
	c := qt.New(t)
	model := newTestModel(t, 40, 16)
	startBucket := model.frameBucket

	updated := updateFrame(t, model, time.Unix(1, 0))
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeyEsc})
	updated = updateFrame(t, updated, time.Unix(3, 0))
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeyEsc})
	updated = updateFrame(t, updated, time.Unix(3, int64(100*time.Millisecond)))

	c.Assert(updated.frameBucket, qt.Equals, startBucket+2)
}

func TestModelQuitReturnsCommand(t *testing.T) {
	c := qt.New(t)
	client := &arcadeClientStub{lists: FixtureSnapshots()}
	model := NewModel(context.Background(), client, live.SortByTransactionStart, Target{Database: "pgload", Branch: "main"}, time.Second)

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
	c.Assert(view, qt.Contains, "ESC/Q")
}

func TestViewUsesANSIStyleAndStrippedOutputStaysMeaningful(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()
	updated := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
	updated.target = Target{Database: "db-specialist", Branch: "main"}
	updated = resizeModel(t, updated, 80, 24)
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeyEnter})
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeySpace})
	glyphs := defaultGlyphSet()

	view := updated.View()
	stripped := stripANSI(view)

	c.Assert(view, qt.Matches, `(?s).*\x1b\[[0-9;]*m.*`)
	c.Assert(stripped, qt.Contains, "DB-SPECIALIST")
	c.Assert(stripped, qt.Contains, "MAIN")
	c.Assert(stripped, qt.Contains, "READ-ONLY")
	c.Assert(stripped, qt.Not(qt.Contains), "SCORE")
	c.Assert(stripped, qt.Not(qt.Contains), "FIRE")
	c.Assert(stripped, qt.Contains, glyphs.Player)
}

func TestCoreGlyphsAreOneCellWide(t *testing.T) {
	c := qt.New(t)
	for _, glyph := range append(defaultGlyphSet().all(), asciiGlyphSet().all()...) {
		c.Assert(lipgloss.Width(glyph), qt.Equals, 1, qt.Commentf("%q", glyph))
	}
}

func TestSpriteTierSelectionUsesCompactFallbackOnSmallBoards(t *testing.T) {
	c := qt.New(t)
	c.Assert(spriteTierForBoard(50, 18), qt.Equals, spriteTierCompact)
	c.Assert(enemySpriteFor(enemyClassActive, spriteTierCompact).Width, qt.Equals, 1)
	c.Assert(playerSpriteFor(spriteTierCompact).Width, qt.Equals, 1)
}

func TestSpriteTierSelectionUsesNormalOnStandardBoards(t *testing.T) {
	c := qt.New(t)
	enemy := enemySpriteFor(enemyClassActive, spriteTierForBoard(80, 24))
	player := playerSpriteFor(spriteTierForBoard(80, 24))
	c.Assert(enemy.Tier, qt.Equals, spriteTierNormal)
	c.Assert(enemy.Width > 1, qt.IsTrue)
	c.Assert(enemy.Height > 1, qt.IsTrue)
	c.Assert(enemy.Hitbox.Width > 0, qt.IsTrue)
	c.Assert(enemy.Origin.Col >= 0, qt.IsTrue)
	c.Assert(player.Tier, qt.Equals, spriteTierNormal)
	c.Assert(player.Width > 1, qt.IsTrue)
	c.Assert(player.Height > 1, qt.IsTrue)
	c.Assert(player.Muzzle.Row, qt.Equals, 0)
	c.Assert(player.Muzzle.Col >= 0, qt.IsTrue)
}

func TestSpriteRowsUseSingleCellGlyphs(t *testing.T) {
	c := qt.New(t)
	for _, tier := range []spriteTier{spriteTierCompact, spriteTierNormal} {
		assertSpriteRowsUseSingleCellGlyphs(c, playerSpriteFor(tier))
	}
	for _, class := range []enemyClass{enemyClassActive, enemyClassBlocked, enemyClassBlocker, enemyClassIdleTransaction, enemyClassLockWait, enemyClassClientWait, enemyClassIOWait, enemyClassInternalWait, enemyClassUnknown} {
		for _, tier := range []spriteTier{spriteTierCompact, spriteTierNormal} {
			assertSpriteRowsUseSingleCellGlyphs(c, enemySpriteFor(class, tier))
		}
	}
}

func TestNormalEnemySpritesUsePerCellColorRoles(t *testing.T) {
	c := qt.New(t)

	for _, class := range normalEnemyClasses() {
		spec := enemySpriteFor(class, spriteTierNormal)
		roles := spriteRoles(spec.Cells)

		c.Assert(hasAnyCoreRole(roles), qt.Equals, true, qt.Commentf("%s has no core/body role", class))
		c.Assert(roles[spriteRoleShell], qt.Equals, true, qt.Commentf("%s has no fingerprint shell role", class))
	}
}

func TestAllNormalEnemySpritesHaveAlternateFrames(t *testing.T) {
	c := qt.New(t)

	for _, class := range normalEnemyClasses() {
		spec := enemySpriteFor(class, spriteTierNormal)
		baseRows := expectedNormalEnemyBaseRows()[class]
		expectedHitbox := expectedNormalEnemyHitboxes()[class]

		c.Assert(spec.Rows, qt.DeepEquals, baseRows, qt.Commentf("%s base rows", class))
		c.Assert(len(spec.AlternateRows) > 0, qt.IsTrue, qt.Commentf("%s alternate rows", class))
		c.Assert(spec.AlternateCells, qt.HasLen, len(spec.AlternateRows), qt.Commentf("%s alternate cells", class))
		c.Assert(spec.AlternateRows, qt.Not(qt.DeepEquals), spec.Rows, qt.Commentf("%s alternate rows match base", class))
		c.Assert(spec.AlternateRows, qt.HasLen, spec.Height, qt.Commentf("%s alternate height", class))
		c.Assert(spec.Hitbox, qt.DeepEquals, expectedHitbox, qt.Commentf("%s hitbox", class))

		for rowIndex, row := range spec.AlternateRows {
			c.Assert(lipgloss.Width(row), qt.Equals, spec.Width, qt.Commentf("%s alternate row %d width", class, rowIndex))
			c.Assert(spec.AlternateCells[rowIndex], qt.HasLen, len([]rune(row)), qt.Commentf("%s alternate row %d cells", class, rowIndex))
		}

		baseFrameRows, baseFrameCells := renderedSpriteCells(spec, 0, false)
		alternateFrameRows, alternateFrameCells := renderedSpriteCells(spec, 10, false)
		c.Assert(alternateFrameRows, qt.Not(qt.DeepEquals), baseFrameRows, qt.Commentf("%s rendered rows", class))
		c.Assert(alternateFrameRows, qt.HasLen, len(baseFrameRows), qt.Commentf("%s rendered row count", class))
		c.Assert(alternateFrameCells, qt.HasLen, len(baseFrameCells), qt.Commentf("%s rendered cell rows", class))

		for rowIndex := range baseFrameRows {
			c.Assert(lipgloss.Width(alternateFrameRows[rowIndex]), qt.Equals, lipgloss.Width(baseFrameRows[rowIndex]), qt.Commentf("%s rendered row %d width", class, rowIndex))
			c.Assert(alternateFrameCells[rowIndex], qt.HasLen, len(baseFrameCells[rowIndex]), qt.Commentf("%s rendered row %d cells", class, rowIndex))
		}
	}
}

func TestNormalEnemyAlternateFramesPreserveBaseShapeCompatibility(t *testing.T) {
	c := qt.New(t)

	for class, rows := range expectedNormalEnemyBaseRows() {
		spec := enemySpriteFor(class, spriteTierNormal)

		c.Assert(spec.Rows, qt.DeepEquals, rows, qt.Commentf("%s base rows", class))
	}
}

func TestNormalEnemyAlternateFramesRenderForNonActiveClasses(t *testing.T) {
	c := qt.New(t)

	expected := map[enemyClass][]string{
		enemyClassLockWait:     {"◇▓◇", "╲▓╱"},
		enemyClassClientWait:   {"≈▒≈", " ╨ "},
		enemyClassIOWait:       {"◝◉◜", "◞═◟"},
		enemyClassInternalWait: {"╋▓╋", "╲╱ "},
		enemyClassUnknown:      {"▒░▒", " ╨ "},
	}

	for class, alternateRows := range expected {
		spec := enemySpriteFor(class, spriteTierNormal)
		baseRows, baseCells := renderedSpriteCells(spec, 0, false)
		renderedRows, renderedCells := renderedSpriteCells(spec, 10, false)

		c.Assert(renderedRows, qt.DeepEquals, alternateRows, qt.Commentf("%s alternate frame", class))
		c.Assert(renderedRows, qt.Not(qt.DeepEquals), baseRows, qt.Commentf("%s alternate frame matches base", class))
		c.Assert(renderedCells, qt.HasLen, len(baseCells), qt.Commentf("%s alternate cell row count", class))
		for rowIndex := range renderedRows {
			c.Assert(renderedCells[rowIndex], qt.HasLen, len(baseCells[rowIndex]), qt.Commentf("%s alternate row %d cells", class, rowIndex))
		}
	}
}

func normalEnemyClasses() []enemyClass {
	return []enemyClass{
		enemyClassActive,
		enemyClassBlocked,
		enemyClassBlocker,
		enemyClassIdleTransaction,
		enemyClassLockWait,
		enemyClassClientWait,
		enemyClassIOWait,
		enemyClassInternalWait,
		enemyClassUnknown,
	}
}

func expectedNormalEnemyBaseRows() map[enemyClass][]string {
	return map[enemyClass][]string{
		enemyClassActive:          {"\\█/", " ▼ "},
		enemyClassBlocked:         {" ◦ ", "/█\\"},
		enemyClassBlocker:         {"╔█╗", "╚╩╝"},
		enemyClassIdleTransaction: {"~█~", " ╨ "},
		enemyClassLockWait:        {"◆█◆", "╱█╲"},
		enemyClassClientWait:      {"≋█≋", " ╨ "},
		enemyClassIOWait:          {"◜█◝", "◟═◞"},
		enemyClassInternalWait:    {"╳█╳", "╱╲ "},
		enemyClassUnknown:         {"░█░", " ╨ "},
	}
}

func expectedNormalEnemyHitboxes() map[enemyClass]rect {
	return map[enemyClass]rect{
		enemyClassActive:          {Row: 0, Col: 0, Width: 3, Height: 2},
		enemyClassBlocked:         {Row: 0, Col: 0, Width: 3, Height: 2},
		enemyClassBlocker:         {Row: 0, Col: 0, Width: 3, Height: 2},
		enemyClassIdleTransaction: {Row: 0, Col: 0, Width: 3, Height: 2},
		enemyClassLockWait:        {Row: 0, Col: 0, Width: 3, Height: 2},
		enemyClassClientWait:      {Row: 0, Col: 0, Width: 3, Height: 2},
		enemyClassIOWait:          {Row: 0, Col: 0, Width: 3, Height: 2},
		enemyClassInternalWait:    {Row: 0, Col: 0, Width: 3, Height: 2},
		enemyClassUnknown:         {Row: 0, Col: 0, Width: 3, Height: 2},
	}
}

func TestNormalEnemySpritesUseVariedCoreRoles(t *testing.T) {
	c := qt.New(t)

	expected := map[enemyClass]spriteRole{
		enemyClassActive:          spriteRoleCoreCool,
		enemyClassBlocked:         spriteRoleCoreMuted,
		enemyClassBlocker:         spriteRoleCoreHot,
		enemyClassIdleTransaction: spriteRoleCoreMuted,
		enemyClassLockWait:        spriteRoleCoreHot,
		enemyClassClientWait:      spriteRoleCoreSignal,
		enemyClassIOWait:          spriteRoleCoreCool,
		enemyClassInternalWait:    spriteRoleCoreHot,
		enemyClassUnknown:         spriteRoleCoreMuted,
	}

	for class, role := range expected {
		spec := enemySpriteFor(class, spriteTierNormal)
		c.Assert(spriteRoles(spec.Cells)[role], qt.Equals, true, qt.Commentf("%s missing %s", class, role))
	}
}

func TestEnemyCoreStylesVaryAcrossClasses(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()

	renderer := newRenderer(rendererOptions{})
	glyph := "█"
	hot := renderer.spriteStyle("fingerprint-a", spriteRoleCoreHot).Render(glyph)
	cool := renderer.spriteStyle("fingerprint-a", spriteRoleCoreCool).Render(glyph)
	signal := renderer.spriteStyle("fingerprint-a", spriteRoleCoreSignal).Render(glyph)
	muted := renderer.spriteStyle("fingerprint-a", spriteRoleCoreMuted).Render(glyph)

	c.Assert(hot, qt.Not(qt.Equals), cool)
	c.Assert(hot, qt.Not(qt.Equals), signal)
	c.Assert(cool, qt.Not(qt.Equals), muted)
	c.Assert(signal, qt.Not(qt.Equals), muted)
	c.Assert(stripANSI(hot), qt.Equals, glyph)
	c.Assert(stripANSI(cool), qt.Equals, glyph)
	c.Assert(stripANSI(signal), qt.Equals, glyph)
	c.Assert(stripANSI(muted), qt.Equals, glyph)
}

func hasAnyCoreRole(roles map[spriteRole]bool) bool {
	for _, role := range []spriteRole{
		spriteRoleCore,
		spriteRoleCoreHot,
		spriteRoleCoreCool,
		spriteRoleCoreSignal,
		spriteRoleCoreMuted,
	} {
		if roles[role] {
			return true
		}
	}
	return false
}

func spriteRoles(cells [][]spriteCellSpec) map[spriteRole]bool {
	roles := make(map[spriteRole]bool)
	for _, row := range cells {
		for _, cell := range row {
			if cell.Glyph != spriteTransparentCell {
				roles[cell.Role] = true
			}
		}
	}
	return roles
}

func assertSpriteRowsUseSingleCellGlyphs(c *qt.C, spec spriteSpec) {
	for _, row := range spec.Rows {
		for _, cell := range strings.Split(row, "") {
			if cell == spriteTransparentCell {
				continue
			}
			c.Assert(lipgloss.Width(cell), qt.Equals, 1, qt.Commentf("%s %s %q", spec.ID, spec.Tier, cell))
		}
	}
	if len(spec.AlternateRows) == 0 {
		return
	}
	c.Assert(spec.AlternateRows, qt.HasLen, len(spec.Rows), qt.Commentf("%s %s alternate row count", spec.ID, spec.Tier))
	c.Assert(spec.AlternateCells, qt.HasLen, len(spec.AlternateRows), qt.Commentf("%s %s alternate cell row count", spec.ID, spec.Tier))
	for rowIndex, row := range spec.AlternateRows {
		c.Assert(lipgloss.Width(row), qt.Equals, spec.Width, qt.Commentf("%s %s alternate row %d width", spec.ID, spec.Tier, rowIndex))
		c.Assert(spec.AlternateCells[rowIndex], qt.HasLen, len([]rune(row)), qt.Commentf("%s %s alternate row %d cells", spec.ID, spec.Tier, rowIndex))
		for _, cell := range strings.Split(row, "") {
			if cell == spriteTransparentCell {
				continue
			}
			c.Assert(lipgloss.Width(cell), qt.Equals, 1, qt.Commentf("%s %s alternate %q", spec.ID, spec.Tier, cell))
		}
	}
}

func assertViewWithinWidth(c *qt.C, view string, width int) {
	for _, line := range strings.Split(view, "\n") {
		c.Assert(ansi.StringWidth(line) <= width, qt.IsTrue, qt.Commentf("width=%d line=%q", width, line))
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

func TestQueryBlastMarqueeFitsStyledAndStrippedWidths(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	defer setANSI256ForTest()()

	for _, width := range []int{72, 140} {
		model := newModelWithSnapshot(t, live.NewConnectionList(time.Unix(10, 0), nil, live.SortByDuration))
		model = resizeModel(t, model, width, 42)

		styled := model.View()
		stripped := stripANSI(styled)

		for _, line := range strings.Split(styled, "\n") {
			c.Assert(ansi.StringWidth(line) <= width, qt.IsTrue, qt.Commentf("styled width=%d line=%q", width, line))
		}
		for _, line := range strings.Split(stripped, "\n") {
			c.Assert(ansi.StringWidth(line) <= width, qt.IsTrue, qt.Commentf("stripped width=%d line=%q", width, line))
		}
		for _, row := range queryBlastMarqueeSubstrings() {
			c.Assert(stripped, qt.Contains, row, qt.Commentf("width=%d missing row %q", width, row))
		}
	}
}

func TestASCIIRendererUsesFallbackGlyphs(t *testing.T) {
	c := qt.New(t)
	updated := newTestModel(t, 40, 16)
	updated = updateKey(t, updated, tea.KeyMsg{Type: tea.KeySpace})

	view := stripANSI(newRenderer(rendererOptions{ASCII: true}).render(updated))

	c.Assert(view, qt.Contains, "A")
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
	c.Assert(strings.Count(view, glyphs.Player), qt.Equals, 1)
}

func TestStarfieldAvoidsPlayerLane(t *testing.T) {
	c := qt.New(t)
	forceUnicodeForTest(t)
	rendered := newTestModelWithTarget(t, Target{Database: "db-specialist", Branch: "main"}, 100, 28)
	glyphs := defaultGlyphSet()

	lines := strings.Split(stripANSI(rendered.View()), "\n")
	boardTop := rendered.headerLineCount()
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
	lists := FixtureSnapshots()
	client := &arcadeClientStub{lists: lists}
	model := NewModel(context.Background(), client, live.SortByTransactionStart, target, time.Second)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)
	model.now = func() time.Time {
		return lists[0].CapturedAt.Add(5 * time.Second)
	}
	return resizeModel(t, model, width, height)
}

func newModelWithSnapshot(t *testing.T, list live.ConnectionList) Model {
	t.Helper()
	client := &arcadeClientStub{lists: []live.ConnectionList{list}}
	model := newLiveTestModel(t, client, list.Sort)
	updated, _ := model.Update(runFetchCommand(t, model.Init()))
	model = updated.(Model)
	model.now = func() time.Time {
		return list.CapturedAt.Add(5 * time.Second)
	}
	return resizeModel(t, model, 80, 24)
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

type arcadeClientStub struct {
	lists []live.ConnectionList
	errs  []error
	calls []live.SortMode
}

func (s *arcadeClientStub) List(ctx context.Context, sort live.SortMode) (live.ConnectionList, error) {
	s.calls = append(s.calls, sort)
	if len(s.errs) > 0 {
		err := s.errs[0]
		s.errs = s.errs[1:]
		if err != nil {
			return live.ConnectionList{}, err
		}
	}
	if len(s.lists) == 0 {
		return live.ConnectionList{}, errors.New("unexpected arcade list call")
	}
	list := s.lists[0]
	s.lists = s.lists[1:]
	return list, nil
}

func newLiveTestModel(t *testing.T, client *arcadeClientStub, sort live.SortMode) Model {
	t.Helper()
	return NewModel(context.Background(), client, sort, Target{Database: "pgload", Branch: "main"}, time.Millisecond)
}

func runFetchCommand(t *testing.T, cmd tea.Cmd) snapshotMsg {
	t.Helper()
	msg, ok := runFetchCommandMsg(t, cmd)
	if !ok {
		t.Fatal("fetch command did not return snapshotMsg")
	}
	return msg
}

func runFetchCommandOK(t *testing.T, cmd tea.Cmd) bool {
	t.Helper()
	_, ok := runFetchCommandMsg(t, cmd)
	return ok
}

func runFetchCommandMsg(t *testing.T, cmd tea.Cmd) (snapshotMsg, bool) {
	t.Helper()
	cmds := []tea.Cmd{cmd}
	for len(cmds) > 0 {
		next := cmds[0]
		cmds = cmds[1:]
		msg, ok := commandMsg(t, next)
		if !ok {
			continue
		}
		if batch, ok := msg.(tea.BatchMsg); ok {
			cmds = append(cmds, batch...)
			continue
		}
		if snapshot, ok := msg.(snapshotMsg); ok {
			return snapshot, true
		}
	}
	return snapshotMsg{}, false
}

func commandMsg(t *testing.T, cmd tea.Cmd) (tea.Msg, bool) {
	t.Helper()
	if cmd == nil {
		return nil, false
	}
	result := make(chan tea.Msg, 1)
	go func() {
		result <- cmd()
	}()
	select {
	case msg := <-result:
		return msg, true
	case <-time.After(100 * time.Millisecond):
		return nil, false
	}
}

func connectionSnapshot(pid int, sort live.SortMode) live.ConnectionList {
	return live.NewConnectionList(time.Unix(int64(pid), 0), []live.Connection{{
		PID:       pid,
		Instance:  "primary",
		State:     "active",
		QueryText: "select 1",
	}}, sort)
}

func degradedSnapshot(pid int, sort live.SortMode) live.ConnectionList {
	list := connectionSnapshot(pid, sort)
	list.Instances = []live.InstanceMeta{{ID: "primary", Role: "primary", Error: "timeout"}}
	return list
}
