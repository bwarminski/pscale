package arcade

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	live "github.com/planetscale/cli/internal/connections"
)

const (
	defaultWidth  = 80
	defaultHeight = 24
	minBoardWidth = 20

	defaultFrameInterval  = 50 * time.Millisecond
	wideFrameInterval     = 75 * time.Millisecond
	veryWideFrameInterval = 100 * time.Millisecond
	maxFrameElapsed       = 250 * time.Millisecond
	bulletRowsPerSecond   = 18
	starCruiseDuration    = 4 * time.Second
	starSpawnInterval     = 50 * time.Millisecond
	quietMessageDelay     = 6 * time.Second
	quietMessageInterval  = 9 * time.Second
)

var quietMessages = []string{
	"All is quiet...",
	"No meaningful traffic detected. Enjoy the stars.",
	"Space is calm without queries",
	"No queries on radar.",
	"The database is experiencing inner peace.",
	"Query activity is below arcade threshold.",
	"Nothing to shoot. This is probably good news.",
}

type Target struct {
	Database string
	Branch   string
	Keyspace string
	Shard    string
}

type FrameMsg struct {
	At time.Time
}

type snapshotMsg struct {
	list live.ConnectionList
	err  error
}

type snapshotTickMsg struct {
	At time.Time
}

type durationDoneMsg struct{}

type cruiseStatus int

const (
	cruiseLoading cruiseStatus = iota
	cruiseQuiet
	cruiseActivity
	cruiseError
)

type enemy struct {
	row int
	col int
}

type bullet struct {
	row float64
	col int
}

type cruiseStar struct {
	row     float64
	col     int
	visible bool
	bright  bool
}

type Model struct {
	ctx                 context.Context
	client              ConnectionsClient
	sort                live.SortMode
	target              Target
	refreshInterval     time.Duration
	now                 func() time.Time
	loadingSnapshot     bool
	lastSnapshot        live.ConnectionList
	hasSnapshot         bool
	lastSnapshotError   string
	consecutiveErrors   int
	frameInterval       time.Duration
	lastFrame           time.Time
	starScrollRows      float64
	starRandState       uint64
	cruiseStars         []cruiseStar
	quietMessage        string
	quietMessageAge     time.Duration
	quietMessageCycle   int
	frameBucket         int
	width               int
	height              int
	playerCol           int
	bullets             []bullet
	enemies             []enemy
	combatEnemies       []combatEnemy
	debugScenarios      bool
	debugScenarioClass  enemyClass
	debugScenarioSerial int
	scenarioEnemies     []scenarioEnemy
	effects             []combatEffect
	suppressedEnemies   map[string]suppressedEnemy
	titleVisible        bool
	paused              bool
	score               int
	duration            time.Duration
}

type ConnectionsClient interface {
	List(context.Context, live.SortMode) (live.ConnectionList, error)
}

func NewModel(ctx context.Context, client ConnectionsClient, sort live.SortMode, target Target, refreshInterval time.Duration) Model {
	width := defaultWidth
	height := defaultHeight
	m := Model{
		ctx:               ctx,
		client:            client,
		sort:              sort,
		target:            target,
		refreshInterval:   refreshInterval,
		now:               time.Now,
		loadingSnapshot:   client != nil,
		frameInterval:     frameIntervalForWidth(width),
		width:             width,
		height:            height,
		playerCol:         width / 2,
		suppressedEnemies: map[string]suppressedEnemy{},
		titleVisible:      true,
	}
	m.resetCruiseStars()
	return m
}

func FixtureSnapshots() []live.ConnectionList {
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	return []live.ConnectionList{
		live.NewConnectionList(now, []live.Connection{
			{PID: 101, Instance: "primary", State: "active", QueryText: "select 1"},
			{PID: 102, Instance: "primary", State: "active", WaitEventType: "Lock", WaitEvent: "transactionid", QueryText: "update checkout set status = 'paid'"},
			{PID: 103, Instance: "primary", State: "idle in transaction", QueryText: "begin"},
		}, live.SortByTransactionStart),
	}
}

func (m Model) Init() tea.Cmd {
	if m.client == nil {
		return tea.Batch(m.frameTick(), m.durationTimer())
	}
	return tea.Batch(m.fetchSnapshot(), m.snapshotTick(), m.frameTick(), m.durationTimer())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = maxInt(msg.Width, minBoardWidth)
		m.height = maxInt(msg.Height, 4)
		m.frameInterval = frameIntervalForWidth(m.width)
		m.playerCol = clampInt(m.playerCol, 1, m.playerMaxCol())
		m.resetCruiseStars()
		m.syncCombatProjection()
		return m, nil
	case snapshotTickMsg:
		if m.client == nil {
			return m, nil
		}
		if m.loadingSnapshot {
			return m, m.snapshotTick()
		}
		m.loadingSnapshot = true
		return m, tea.Batch(m.fetchSnapshot(), m.snapshotTick())
	case snapshotMsg:
		m.loadingSnapshot = false
		if msg.err != nil {
			m.consecutiveErrors++
			m.lastSnapshotError = msg.err.Error()
			m.clearQuietMessage()
			return m, nil
		}
		if msg.list.HasUnreachableInstance() {
			m.consecutiveErrors++
			m.lastSnapshotError = "one or more instances unreachable"
			if m.hasSnapshot {
				m.syncCombatProjection()
				return m, nil
			}
		} else {
			m.consecutiveErrors = 0
			m.lastSnapshotError = ""
		}
		m.lastSnapshot = msg.list
		m.hasSnapshot = true
		m.syncCombatProjection()
		if !listIsQuiet(msg.list) {
			m.clearQuietMessage()
		}
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	case FrameMsg:
		elapsed := m.frameElapsed(msg.At)
		if m.paused {
			return m, m.frameTick()
		}
		m.advanceStars(elapsed)
		m.advanceQuietMessage(elapsed)
		m.frameBucket++
		m.advanceCombat(elapsed)
		return m, m.frameTick()
	case durationDoneMsg:
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) WithDuration(duration time.Duration) Model {
	m.duration = duration
	return m
}

func (m Model) WithDebugScenarios(enabled bool) Model {
	m.debugScenarios = enabled
	if enabled && m.debugScenarioClass == "" {
		m.debugScenarioClass = enemyClassActive
	}
	return m
}

func (m Model) View() string {
	return newRenderer(rendererOptions{ASCII: useASCIIFallback()}).render(m)
}

func (m Model) playerSprite() spriteSpec {
	return playerSpriteFor(spriteTierForBoard(m.boardWidth(), m.boardHeight()))
}

func (m Model) playerMaxCol() int {
	return maxInt(1, m.boardWidth()-1-m.playerSprite().Width)
}

func (m Model) playerBullet() bullet {
	spec := m.playerSprite()
	return bullet{
		row: float64(m.playerRow() + spec.Muzzle.Row - 1),
		col: m.playerCol + spec.Muzzle.Col,
	}
}

func (m Model) playerColumn() int {
	return m.playerCol
}

func (m Model) bulletCount() int {
	return len(m.bullets)
}

func (m Model) firstBulletRow() int {
	if len(m.bullets) == 0 {
		return -1
	}
	return int(math.Round(m.bullets[0].row))
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.titleVisible {
		switch msg.String() {
		case "q", "Q", "ctrl+c":
			return m, tea.Quit
		case "enter":
			m.titleVisible = false
			m.syncCombatProjection()
			return m, nil
		case "p", "P", "esc":
			m.paused = !m.paused
			return m, nil
		default:
			return m, nil
		}
	}
	if m.paused {
		switch msg.String() {
		case "q", "Q", "ctrl+c":
			return m, tea.Quit
		case "p", "P", "esc":
			m.paused = false
		}
		return m, nil
	}
	switch msg.String() {
	case "q", "Q", "ctrl+c":
		return m, tea.Quit
	case "1":
		if m.debugScenarios {
			m.debugScenarioSerial++
			m.scenarioEnemies = append(m.scenarioEnemies, scenarioEnemy{
				ID:    fmt.Sprintf("debug-%d", m.debugScenarioSerial),
				Class: m.selectedDebugScenarioClass(),
			})
			m.syncCombatProjection()
			return m, nil
		}
	case "left", "h", "a", "A":
		m.playerCol = clampInt(m.playerCol-1, 1, m.playerMaxCol())
	case "]":
		if m.debugScenarios {
			m.debugScenarioClass = nextDebugScenarioClass(m.selectedDebugScenarioClass())
			m.syncCombatProjection()
			return m, nil
		}
	case "right", "l", "d", "D":
		m.playerCol = clampInt(m.playerCol+1, 1, m.playerMaxCol())
	case " ":
		m.bullets = append(m.bullets, m.playerBullet())
		return m, nil
	case "0":
		if m.debugScenarios {
			m.scenarioEnemies = nil
			m.effects = nil
			m.suppressedEnemies = map[string]suppressedEnemy{}
			m.syncCombatProjection()
			return m, nil
		}
	case "enter":
		return m, nil
	case "p", "P", "esc":
		m.paused = !m.paused
	}
	return m, nil
}

func (m Model) cruiseStatus() cruiseStatus {
	if !m.hasSnapshot && m.lastSnapshotError != "" {
		return cruiseError
	}
	if !m.hasSnapshot {
		return cruiseLoading
	}
	if !listIsQuiet(m.lastSnapshot) {
		return cruiseActivity
	}
	return cruiseQuiet
}

func listIsQuiet(list live.ConnectionList) bool {
	for _, conn := range list.Connections {
		if !connectionIsQuiet(conn) {
			return false
		}
	}
	return true
}

func connectionIsQuiet(conn live.Connection) bool {
	state := strings.ToLower(strings.TrimSpace(conn.State))
	return state == "" || state == "idle" || state == "sleep"
}

func (m Model) frameTick() tea.Cmd {
	if m.frameInterval <= 0 {
		return nil
	}
	return tea.Tick(m.frameInterval, func(t time.Time) tea.Msg {
		return FrameMsg{At: t}
	})
}

func frameIntervalForWidth(width int) time.Duration {
	switch {
	case width >= 160:
		return veryWideFrameInterval
	case width >= 100:
		return wideFrameInterval
	default:
		return defaultFrameInterval
	}
}

func (m Model) fetchSnapshot() tea.Cmd {
	if m.client == nil {
		return nil
	}
	return func() tea.Msg {
		list, err := m.client.List(m.ctx, m.sort)
		return snapshotMsg{list: list, err: err}
	}
}

func (m Model) snapshotTick() tea.Cmd {
	if m.refreshInterval <= 0 {
		return nil
	}
	return tea.Tick(m.refreshInterval, func(t time.Time) tea.Msg {
		return snapshotTickMsg{At: t}
	})
}

func (m *Model) frameElapsed(at time.Time) time.Duration {
	if m.lastFrame.IsZero() {
		m.lastFrame = at
		return 0
	}
	elapsed := at.Sub(m.lastFrame)
	m.lastFrame = at
	if elapsed < 0 {
		return 0
	}
	if elapsed > maxFrameElapsed {
		return maxFrameElapsed
	}
	return elapsed
}

func (m Model) durationTimer() tea.Cmd {
	if m.duration <= 0 {
		return nil
	}
	return tea.Tick(m.duration, func(time.Time) tea.Msg {
		return durationDoneMsg{}
	})
}

func (m *Model) advanceBullets(elapsed time.Duration) []bulletMotion {
	if elapsed <= 0 {
		return nil
	}
	distance := elapsed.Seconds() * bulletRowsPerSecond
	kept := m.bullets[:0]
	motions := make([]bulletMotion, 0, len(m.bullets))
	for _, b := range m.bullets {
		moved := b
		moved.row -= distance
		motions = append(motions, bulletMotion{start: b, end: moved})
		if moved.row > 0 {
			kept = append(kept, moved)
		}
	}
	m.bullets = kept
	return motions
}

func (m *Model) syncCombatProjection() {
	if m.titleVisible {
		m.combatEnemies = nil
		return
	}
	tier := spriteTierForBoard(m.boardWidth(), m.boardHeight())
	projected := make([]projectedEnemy, 0, len(m.scenarioEnemies)+len(m.lastSnapshot.Connections))
	if m.hasSnapshot && m.cruiseStatus() == cruiseActivity {
		projected = append(projected, projectCombatEntities(m.lastSnapshot)...)
	}
	for _, scenario := range m.scenarioEnemies {
		projected = append(projected, projectedEnemy{
			ID:       scenario.ID,
			Class:    scenario.Class,
			ColorKey: scenario.ID,
		})
	}
	enemies := make([]combatEnemy, 0, len(projected))
	for i, entity := range projected {
		if suppressed, ok := m.suppressedEnemies[entity.ID]; ok && suppressed.Remaining > 0 {
			continue
		}
		spec := enemySpriteFor(entity.Class, tier)
		columns := maxInt((m.boardWidth()-8)/maxInt(spec.Width+2, 1), 1)
		col := 4 + (i%columns)*(spec.Width+2)
		row := 4 + (i/columns)*(spec.Height+1)
		if row+spec.Height >= m.playerRow()-2 {
			break
		}
		enemies = append(enemies, combatEnemy{
			ID:       entity.ID,
			Class:    entity.Class,
			ColorKey: entity.ColorKey,
			Row:      row,
			Col:      col,
			Hitbox:   spec.Hitbox,
		})
	}
	m.combatEnemies = enemies
}

func (m *Model) advanceCombat(elapsed time.Duration) {
	if elapsed <= 0 {
		return
	}
	m.resolveBulletHits()
	motions := m.advanceBullets(elapsed)
	m.resolveBulletPathHits(motions)
	m.advanceEffects(elapsed)
	m.advanceSuppression(elapsed)
}

func (m *Model) resolveBulletHits() {
	keptBullets := m.bullets[:0]
	hitEnemies := map[string]struct{}{}
	for _, b := range m.bullets {
		hit := false
		for _, enemy := range m.combatEnemies {
			if !bulletHitsEnemy(b, enemy) {
				continue
			}
			hit = true
			if _, alreadyHit := hitEnemies[enemy.ID]; alreadyHit {
				break
			}
			hitEnemies[enemy.ID] = struct{}{}
			m.score += hitScore
			m.effects = append(m.effects, combatEffectForEnemy(enemy))
			m.suppressedEnemies[enemy.ID] = suppressedEnemy{Remaining: enemySuppressionDuration}
			break
		}
		if !hit {
			keptBullets = append(keptBullets, b)
		}
	}
	m.bullets = keptBullets
	m.syncCombatProjection()
}

func (m *Model) resolveBulletPathHits(motions []bulletMotion) {
	if len(motions) == 0 {
		return
	}

	keptBullets := m.bullets[:0]
	hitEnemies := map[string]struct{}{}
	for _, motion := range motions {
		hit := false
		for _, enemy := range m.combatEnemies {
			if !bulletPathHitsEnemy(motion, enemy) {
				continue
			}
			hit = true
			if _, alreadyHit := hitEnemies[enemy.ID]; alreadyHit {
				break
			}
			hitEnemies[enemy.ID] = struct{}{}
			m.score += hitScore
			m.effects = append(m.effects, combatEffectForEnemy(enemy))
			m.suppressedEnemies[enemy.ID] = suppressedEnemy{Remaining: enemySuppressionDuration}
			break
		}
		if !hit && motion.end.row > 0 {
			keptBullets = append(keptBullets, motion.end)
		}
	}
	m.bullets = keptBullets
	m.syncCombatProjection()
}

func combatEffectForEnemy(enemy combatEnemy) combatEffect {
	return combatEffect{
		Row:       enemy.Row,
		Col:       enemy.Col + enemy.Hitbox.Col + enemy.Hitbox.Width/2,
		Remaining: effectDuration,
	}
}

func (m *Model) advanceEffects(elapsed time.Duration) {
	kept := m.effects[:0]
	for _, effect := range m.effects {
		effect.Remaining -= elapsed
		effect.Age += elapsed
		if effect.Remaining > 0 {
			kept = append(kept, effect)
		}
	}
	m.effects = kept
}

func (m *Model) advanceSuppression(elapsed time.Duration) {
	reappeared := false
	for id, suppressed := range m.suppressedEnemies {
		suppressed.Remaining -= elapsed
		if suppressed.Remaining <= 0 {
			delete(m.suppressedEnemies, id)
			reappeared = true
			continue
		}
		m.suppressedEnemies[id] = suppressed
	}
	if reappeared {
		m.syncCombatProjection()
	}
}

func (m *Model) advanceStars(elapsed time.Duration) {
	if elapsed <= 0 || starCruiseDuration <= 0 {
		return
	}
	m.starScrollRows += elapsed.Seconds() * float64(m.starInteriorHeight()) / starCruiseDuration.Seconds()
	if len(m.cruiseStars) == 0 {
		m.resetCruiseStars()
	}
	distance := elapsed.Seconds() * float64(m.starInteriorHeight()) / starCruiseDuration.Seconds()
	kept := make([]cruiseStar, 0, len(m.cruiseStars))
	for _, star := range m.cruiseStars {
		star.row += distance
		if m.nextStarFloat() < 0.01 {
			star.visible = !star.visible
		}
		if star.row <= float64(m.boardHeight()-2) {
			kept = append(kept, star)
		}
	}
	m.cruiseStars = kept
	if len(m.cruiseStars) < m.maxCruiseStars() && m.nextStarFloat() < elapsed.Seconds()/starSpawnInterval.Seconds() {
		m.cruiseStars = append(m.cruiseStars, m.newCruiseStar(1))
	}
}

func (m *Model) advanceQuietMessage(elapsed time.Duration) {
	if elapsed <= 0 || m.titleVisible || m.lastSnapshotError != "" || m.cruiseStatus() != cruiseQuiet {
		return
	}
	m.quietMessageAge += elapsed
	if m.quietMessageCycle == 0 {
		if m.quietMessageAge < quietMessageDelay {
			return
		}
		m.quietMessage = quietMessages[m.nextQuietMessageIndex()]
		m.quietMessageAge = 0
		m.quietMessageCycle++
		return
	}
	if m.quietMessageAge < quietMessageInterval {
		return
	}
	if m.nextStarFloat() < 0.35 {
		m.quietMessage = ""
	} else {
		m.quietMessage = quietMessages[m.nextQuietMessageIndex()]
	}
	m.quietMessageAge = 0
	m.quietMessageCycle++
}

func (m *Model) clearQuietMessage() {
	m.quietMessage = ""
	m.quietMessageAge = 0
	m.quietMessageCycle = 0
}

func (m *Model) nextQuietMessageIndex() int {
	if len(quietMessages) == 0 {
		return 0
	}
	return int(m.nextStarFloat()*float64(len(quietMessages))) % len(quietMessages)
}

func (m *Model) resetCruiseStars() {
	m.starRandState = m.starSeed()
	m.cruiseStars = nil
	for i := 0; i < m.maxCruiseStars()/2; i++ {
		row := 1 + int(m.nextStarFloat()*float64(maxInt(m.starInteriorHeight(), 1)))
		m.cruiseStars = append(m.cruiseStars, m.newCruiseStar(row))
	}
}

func (m Model) starSeed() uint64 {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%s/%s/%s/%s/%d/%d", m.target.Database, m.target.Branch, m.target.Keyspace, m.target.Shard, m.boardWidth(), m.boardHeight())
	seed := h.Sum64()
	if seed == 0 {
		return 1
	}
	return seed
}

func (m *Model) newCruiseStar(row int) cruiseStar {
	width := maxInt(m.boardWidth()-2, 1)
	return cruiseStar{
		row:     float64(row),
		col:     1 + int(m.nextStarFloat()*float64(width)),
		visible: true,
		bright:  m.nextStarFloat() < 0.18,
	}
}

func (m Model) maxCruiseStars() int {
	boardCells := maxInt((m.boardWidth()-2)*(m.boardHeight()-2), 1)
	return maxInt(boardCells/60, 1)
}

func (m *Model) nextStarFloat() float64 {
	m.starRandState = m.starRandState*6364136223846793005 + 1442695040888963407
	return float64(m.starRandState>>11) * (1.0 / (1 << 53))
}

func (m Model) starScrollOffset() int {
	height := m.starInteriorHeight()
	if height <= 0 {
		return 0
	}
	return int(m.starScrollRows) % height
}

func (m Model) starInteriorHeight() int {
	return maxInt(m.boardHeight()-2, 0)
}

func (m Model) boardWidth() int {
	return maxInt(m.width, minBoardWidth)
}

func (m Model) boardHeight() int {
	return maxInt(m.height-m.headerLineCount(), 2)
}

func (m Model) headerLineCount() int {
	if m.boardWidth() < 60 {
		return 4
	}
	return 2
}

func (m Model) playerRow() int {
	return m.boardHeight() - 2
}

func (m Model) connectionCount() int {
	if !m.hasSnapshot {
		return 0
	}
	return len(m.lastSnapshot.Connections)
}

func (m Model) selectedDebugScenarioClass() enemyClass {
	if m.debugScenarioClass == "" {
		return enemyClassActive
	}
	return m.debugScenarioClass
}

func nextDebugScenarioClass(class enemyClass) enemyClass {
	classes := []enemyClass{
		enemyClassActive,
		enemyClassLockWait,
		enemyClassClientWait,
		enemyClassIOWait,
		enemyClassInternalWait,
		enemyClassIdleTransaction,
		enemyClassUnknown,
	}
	for i, candidate := range classes {
		if class == candidate {
			return classes[(i+1)%len(classes)]
		}
	}
	return enemyClassActive
}

func (m Model) snapshotAgeText() string {
	if !m.hasSnapshot || m.lastSnapshot.CapturedAt.IsZero() {
		return ""
	}
	now := time.Now
	if m.now != nil {
		now = m.now
	}
	age := now().Sub(m.lastSnapshot.CapturedAt)
	if age < 0 {
		age = 0
	}
	return fmt.Sprintf("%s AGO", age.Truncate(time.Second))
}

func inBounds(row, col, width, height int) bool {
	return row >= 0 && row < height && col >= 0 && col < width
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
