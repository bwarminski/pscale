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

	defaultFrameInterval = 50 * time.Millisecond
	maxFrameElapsed      = 250 * time.Millisecond
	bulletRowsPerSecond  = 18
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

type durationDoneMsg struct{}

type enemy struct {
	row int
	col int
}

type bullet struct {
	row float64
	col int
}

type Model struct {
	ctx           context.Context
	target        Target
	snapshots     []live.ConnectionList
	frameInterval time.Duration
	lastFrame     time.Time
	width         int
	height        int
	playerCol     int
	bullets       []bullet
	enemies       []enemy
	paused        bool
	score         int
	duration      time.Duration
}

func NewModel(ctx context.Context, target Target, snapshots []live.ConnectionList) Model {
	width := defaultWidth
	height := defaultHeight
	return Model{
		ctx:           ctx,
		target:        target,
		snapshots:     append([]live.ConnectionList(nil), snapshots...),
		frameInterval: defaultFrameInterval,
		width:         width,
		height:        height,
		playerCol:     width / 2,
		enemies: []enemy{
			{row: 3, col: width/2 - 8},
			{row: 3, col: width / 2},
			{row: 3, col: width/2 + 8},
		},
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
	return tea.Batch(m.frameTick(), m.durationTimer())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = maxInt(msg.Width, minBoardWidth)
		m.height = maxInt(msg.Height, 4)
		m.playerCol = clampInt(m.playerCol, 1, m.boardWidth()-2)
		m.placeFixtureEnemies()
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	case FrameMsg:
		elapsed := m.frameElapsed(msg.At)
		if m.paused {
			return m, m.frameTick()
		}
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
	var out strings.Builder
	for _, line := range m.headerLines() {
		out.WriteString(line)
		out.WriteByte('\n')
	}

	board := m.board()
	for i, row := range board {
		out.WriteString(string(row))
		if i < len(board)-1 {
			out.WriteByte('\n')
		}
	}
	return out.String()
}

func (m Model) headerLines() []string {
	status := "live"
	if m.paused {
		status = "paused"
	}
	if m.boardWidth() < 60 {
		return []string{
			fitLine(fmt.Sprintf("%s / %s", m.target.Database, m.target.Branch), m.boardWidth()),
			fitLine(fmt.Sprintf("read-only arcade | %s | score %d", status, m.score), m.boardWidth()),
			fitLine(fmt.Sprintf("%d conns | a/d move | space fire | p/q", m.connectionCount()), m.boardWidth()),
		}
	}
	return []string{
		fitLine(fmt.Sprintf("%s / %s | read-only arcade | %s | score %d", m.target.Database, m.target.Branch, status, m.score), m.boardWidth()),
		fitLine(fmt.Sprintf("connections %d | controls: a/d move, space fire, p pause, q quit", m.connectionCount()), m.boardWidth()),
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
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "left", "h", "a":
		m.playerCol = clampInt(m.playerCol-1, 1, m.boardWidth()-2)
	case "right", "l", "d":
		m.playerCol = clampInt(m.playerCol+1, 1, m.boardWidth()-2)
	case " ", "enter":
		m.bullets = append(m.bullets, bullet{row: float64(m.playerRow() - 1), col: m.playerCol})
	case "p", "esc":
		m.paused = !m.paused
	}
	return m, nil
}

func (m Model) frameTick() tea.Cmd {
	if m.frameInterval <= 0 {
		return nil
	}
	return tea.Tick(m.frameInterval, func(t time.Time) tea.Msg {
		return FrameMsg{At: t}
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

func (m *Model) placeFixtureEnemies() {
	center := m.boardWidth() / 2
	m.enemies = []enemy{
		{row: 3, col: clampInt(center-8, 1, m.boardWidth()-2)},
		{row: 3, col: clampInt(center, 1, m.boardWidth()-2)},
		{row: 3, col: clampInt(center+8, 1, m.boardWidth()-2)},
	}
}

func (m Model) board() [][]rune {
	width := m.boardWidth()
	height := m.boardHeight()
	board := make([][]rune, height)
	for row := range board {
		board[row] = []rune(strings.Repeat(" ", width))
		board[row][0] = '|'
		board[row][width-1] = '|'
	}
	for col := 0; col < width; col++ {
		board[0][col] = '-'
		board[height-1][col] = '-'
	}
	for _, enemy := range m.enemies {
		if inBounds(enemy.row, enemy.col, width, height) {
			board[enemy.row][enemy.col] = 'W'
		}
	}
	for _, bullet := range m.bullets {
		row := int(math.Round(bullet.row))
		if inBounds(row, bullet.col, width, height) {
			board[row][bullet.col] = '|'
		}
	}
	board[m.playerRow()][m.playerCol] = '^'
	return board
}

func (m Model) boardWidth() int {
	return maxInt(m.width, minBoardWidth)
}

func (m Model) boardHeight() int {
	return maxInt(m.height-len(m.headerLines()), 2)
}

func (m Model) playerRow() int {
	return m.boardHeight() - 2
}

func (m Model) connectionCount() int {
	if len(m.snapshots) == 0 {
		return 0
	}
	return len(m.snapshots[0].Connections)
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

func fitLine(s string, width int) string {
	if len(s) <= width {
		return s
	}
	if width <= 1 {
		return s[:maxInt(width, 0)]
	}
	return s[:width-1] + "~"
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
