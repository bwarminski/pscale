package arcade

import (
	"context"
	"fmt"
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
	starSparkleFrames     = 8
)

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

type Model struct {
	ctx               context.Context
	client            ConnectionsClient
	sort              live.SortMode
	target            Target
	refreshInterval   time.Duration
	now               func() time.Time
	loadingSnapshot   bool
	lastSnapshot      live.ConnectionList
	hasSnapshot       bool
	lastSnapshotError string
	consecutiveErrors int
	frameInterval     time.Duration
	lastFrame         time.Time
	starScrollRows    float64
	frameBucket       int
	width             int
	height            int
	playerCol         int
	bullets           []bullet
	enemies           []enemy
	titleVisible      bool
	paused            bool
	score             int
	duration          time.Duration
}

type ConnectionsClient interface {
	List(context.Context, live.SortMode) (live.ConnectionList, error)
}

func NewModel(ctx context.Context, client ConnectionsClient, sort live.SortMode, target Target, refreshInterval time.Duration) Model {
	width := defaultWidth
	height := defaultHeight
	return Model{
		ctx:             ctx,
		client:          client,
		sort:            sort,
		target:          target,
		refreshInterval: refreshInterval,
		now:             time.Now,
		loadingSnapshot: client != nil,
		frameInterval:   frameIntervalForWidth(width),
		width:           width,
		height:          height,
		playerCol:       width / 2,
		titleVisible:    true,
	}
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
		m.playerCol = clampInt(m.playerCol, 1, m.boardWidth()-2)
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
			return m, nil
		}
		if msg.list.HasUnreachableInstance() {
			m.consecutiveErrors++
			m.lastSnapshotError = "one or more instances unreachable"
			if m.hasSnapshot {
				return m, nil
			}
		} else {
			m.consecutiveErrors = 0
			m.lastSnapshotError = ""
		}
		m.lastSnapshot = msg.list
		m.hasSnapshot = true
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	case FrameMsg:
		elapsed := m.frameElapsed(msg.At)
		if m.paused {
			return m, m.frameTick()
		}
		m.advanceStars(elapsed)
		m.frameBucket++
		m.advanceBullets(elapsed)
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

func (m Model) View() string {
	return newRenderer(rendererOptions{ASCII: useASCIIFallback()}).render(m)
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
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "left", "h", "a":
		m.playerCol = clampInt(m.playerCol-1, 1, m.boardWidth()-2)
	case "right", "l", "d":
		m.playerCol = clampInt(m.playerCol+1, 1, m.boardWidth()-2)
	case " ":
		return m, nil
	case "enter":
		if m.titleVisible {
			m.titleVisible = false
			return m, nil
		}
		return m, nil
	case "p", "esc":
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
	for _, conn := range m.lastSnapshot.Connections {
		state := strings.ToLower(strings.TrimSpace(conn.State))
		if state != "" && state != "idle" && state != "sleep" {
			return cruiseActivity
		}
	}
	return cruiseQuiet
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

func (m *Model) advanceBullets(elapsed time.Duration) {
	if elapsed <= 0 {
		return
	}
	distance := elapsed.Seconds() * bulletRowsPerSecond
	kept := m.bullets[:0]
	for _, b := range m.bullets {
		b.row -= distance
		if b.row > 0 {
			kept = append(kept, b)
		}
	}
	m.bullets = kept
}

func (m *Model) advanceStars(elapsed time.Duration) {
	if elapsed <= 0 || starCruiseDuration <= 0 {
		return
	}
	m.starScrollRows += elapsed.Seconds() * float64(m.starInteriorHeight()) / starCruiseDuration.Seconds()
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
