package arcade

import (
	"fmt"
	"hash/fnv"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type GlyphSet struct {
	Player           string
	PlayerThrust     string
	EnemyBasic       string
	Bullet           string
	TitleLine1       string
	TitleLine2       string
	TitleLine3       string
	StarDim          string
	StarBright       string
	FrameHorizontal  string
	FrameVertical    string
	FrameTopLeft     string
	FrameTopRight    string
	FrameBottomLeft  string
	FrameBottomRight string
}

func (g GlyphSet) all() []string {
	return []string{
		g.Player,
		g.PlayerThrust,
		g.EnemyBasic,
		g.Bullet,
		g.StarDim,
		g.StarBright,
		g.FrameHorizontal,
		g.FrameVertical,
		g.FrameTopLeft,
		g.FrameTopRight,
		g.FrameBottomLeft,
		g.FrameBottomRight,
	}
}

type Styles struct {
	Frame       lipgloss.Style
	Player      lipgloss.Style
	Enemy       lipgloss.Style
	Bullet      lipgloss.Style
	StarDim     lipgloss.Style
	StarHot     lipgloss.Style
	HUDLabel    lipgloss.Style
	HUDValue    lipgloss.Style
	Score       lipgloss.Style
	Safety      lipgloss.Style
	Status      lipgloss.Style
	TitleEdge   lipgloss.Style
	TitleFace   lipgloss.Style
	TitleAccent lipgloss.Style
	TitleShadow lipgloss.Style
}

type rendererOptions struct {
	ASCII bool
}

type renderer struct {
	glyphs GlyphSet
	styles Styles
	ascii  bool
}

type titleRow struct {
	rowOffset int
	text      string
	style     lipgloss.Style
}

const (
	marqueeTitleMaxOffset     = 16
	marqueeTitlePlayerGapRows = 1
)

func newRenderer(options rendererOptions) renderer {
	glyphs := defaultGlyphSet()
	if options.ASCII {
		glyphs = asciiGlyphSet()
	}
	return renderer{
		glyphs: glyphs,
		styles: defaultStyles(),
		ascii:  options.ASCII,
	}
}

func defaultGlyphSet() GlyphSet {
	return GlyphSet{
		Player:           "▲",
		PlayerThrust:     "╵",
		EnemyBasic:       "◆",
		Bullet:           "•",
		TitleLine1:       "QUERY BLAST",
		TitleLine2:       "LIVE DATABASE ARCADE",
		TitleLine3:       "PRESS ENTER TO START",
		StarDim:          ".",
		StarBright:       "·",
		FrameHorizontal:  "═",
		FrameVertical:    "║",
		FrameTopLeft:     "╔",
		FrameTopRight:    "╗",
		FrameBottomLeft:  "╚",
		FrameBottomRight: "╝",
	}
}

func asciiGlyphSet() GlyphSet {
	return GlyphSet{
		Player:           "A",
		PlayerThrust:     "|",
		EnemyBasic:       "W",
		Bullet:           "|",
		TitleLine1:       "QUERY BLAST",
		TitleLine2:       "LIVE DATABASE ARCADE",
		TitleLine3:       "PRESS ENTER TO START",
		StarDim:          ".",
		StarBright:       "*",
		FrameHorizontal:  "-",
		FrameVertical:    "|",
		FrameTopLeft:     "+",
		FrameTopRight:    "+",
		FrameBottomLeft:  "+",
		FrameBottomRight: "+",
	}
}

func defaultStyles() Styles {
	return Styles{
		Frame:       lipgloss.NewStyle().Foreground(lipgloss.Color("63")).Faint(true),
		Player:      lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true),
		Enemy:       lipgloss.NewStyle().Foreground(lipgloss.Color("201")).Bold(true),
		Bullet:      lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true),
		StarDim:     lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Faint(true),
		StarHot:     lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Bold(true),
		HUDLabel:    lipgloss.NewStyle().Foreground(lipgloss.Color("45")).Bold(true),
		HUDValue:    lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true),
		Score:       lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true),
		Safety:      lipgloss.NewStyle().Foreground(lipgloss.Color("118")).Bold(true),
		Status:      lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true),
		TitleEdge:   lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true),
		TitleFace:   lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true),
		TitleAccent: lipgloss.NewStyle().Foreground(lipgloss.Color("202")).Bold(true),
		TitleShadow: lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Bold(true),
	}
}

func (r renderer) render(m Model) string {
	lines := r.headerLines(m)
	lines = append(lines, r.boardLines(m)...)
	return strings.Join(lines, "\n")
}

func (r renderer) headerLines(m Model) []string {
	status := r.cruiseStatusText(m)
	statusStyle := r.styles.Status
	if m.paused {
		statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	}
	target := strings.ToUpper(m.target.Database)
	branch := strings.ToUpper(m.target.Branch)
	width := m.boardWidth()

	if width < 60 {
		return []string{
			fitStyledLine(r.styles.HUDValue.Render(fmt.Sprintf("%s  %s", target, branch)), width),
			fitStyledLine(strings.Join([]string{
				r.styles.Safety.Render("READ-ONLY"),
				r.styles.HUDLabel.Render("A/D"),
				r.styles.HUDLabel.Render("ESC/Q"),
			}, " "), width),
			fitStyledLine(statusStyle.Render(status), width),
			fitStyledLine(r.styles.HUDLabel.Render(connectionHUDText(m, false)), width),
		}
	}

	return []string{
		fitStyledLine(strings.Join([]string{
			r.styles.HUDValue.Render(fmt.Sprintf("%-14s", target)),
			r.styles.HUDValue.Render(fmt.Sprintf("%-10s", branch)),
			r.styles.Safety.Render("READ-ONLY"),
			statusStyle.Render(status),
		}, "  "), width),
		fitStyledLine(strings.Join([]string{
			r.styles.HUDLabel.Render(connectionHUDText(m, true)),
			r.styles.HUDLabel.Render("A/D MOVE"),
			r.styles.HUDLabel.Render("ESC PAUSE"),
			r.styles.HUDLabel.Render("Q QUIT"),
		}, "   "), width),
	}
}

func (r renderer) cruiseStatusText(m Model) string {
	if m.paused {
		return "PAUSED"
	}
	if m.lastSnapshotError != "" {
		return "REFRESH ERROR"
	}
	switch m.cruiseStatus() {
	case cruiseActivity:
		return "ACTIVITY DETECTED"
	case cruiseError:
		return "REFRESH ERROR"
	case cruiseLoading:
		return "CONNECTING"
	case cruiseQuiet:
		if m.titleVisible {
			return "TITLE"
		}
		return "QUIET"
	default:
		return "CONNECTING"
	}
}

func connectionHUDText(m Model, wide bool) string {
	text := fmt.Sprintf("%03d CONNS", m.connectionCount())
	if wide {
		text = fmt.Sprintf("CONNECTIONS %03d", m.connectionCount())
	}
	if age := m.snapshotAgeText(); age != "" {
		text = fmt.Sprintf("%s %s", text, age)
	}
	return text
}

func (r renderer) boardLines(m Model) []string {
	width := m.boardWidth()
	height := m.boardHeight()
	lines := make([]string, 0, height)
	lines = append(lines, r.frameLine(r.glyphs.FrameTopLeft, r.glyphs.FrameTopRight, width))
	for row := 1; row < height-1; row++ {
		var line strings.Builder
		line.WriteString(r.styles.Frame.Render(r.glyphs.FrameVertical))
		for col := 1; col < width-1; col++ {
			line.WriteString(r.cell(m, row, col, width, height))
		}
		line.WriteString(r.styles.Frame.Render(r.glyphs.FrameVertical))
		lines = append(lines, fitStyledLine(line.String(), width))
	}
	if height > 1 {
		lines = append(lines, r.frameLine(r.glyphs.FrameBottomLeft, r.glyphs.FrameBottomRight, width))
	}
	return lines
}

func (r renderer) frameLine(left, right string, width int) string {
	if width <= 1 {
		return fitStyledLine(r.styles.Frame.Render(left), width)
	}
	return r.styles.Frame.Render(left + strings.Repeat(r.glyphs.FrameHorizontal, width-2) + right)
}

func (r renderer) cell(m Model, row, col, width, height int) string {
	if titleCell, ok := r.titleCell(m, row, col, width, height); ok {
		return titleCell
	}
	if messageCell, ok := r.quietMessageCell(m, row, col, width, height); ok {
		return messageCell
	}
	if inBounds(row, col, width, height) && row == m.playerRow() && col == m.playerCol {
		return r.styles.Player.Render(r.glyphs.Player)
	}
	for _, enemy := range m.enemies {
		if row == enemy.row && col == enemy.col {
			return r.styles.Enemy.Render(r.glyphs.EnemyBasic)
		}
	}
	for _, bullet := range m.bullets {
		if int(bullet.row) == row && bullet.col == col {
			return r.styles.Bullet.Render(r.glyphs.Bullet)
		}
	}
	star := r.star(m, row, col, width, height)
	switch star {
	case brightStar:
		return r.styles.StarHot.Render(r.glyphs.StarBright)
	case dimStar:
		return r.styles.StarDim.Render(r.glyphs.StarDim)
	default:
		return " "
	}
}

func (r renderer) titleCell(m Model, row, col, width, height int) (string, bool) {
	if !m.titleVisible {
		return "", false
	}
	top := r.titleTop(width, height)
	for _, titleRow := range r.titleRows(width, height) {
		if row != top+titleRow.rowOffset {
			continue
		}
		runes := []rune(titleRow.text)
		start := maxInt(1, (width-len(runes))/2)
		index := col - start
		if index >= 0 && index < len(runes) {
			return titleRow.style.Render(string(runes[index])), true
		}
	}
	return "", false
}

func (r renderer) quietMessageCell(m Model, row, col, width, height int) (string, bool) {
	if m.titleVisible || m.quietMessage == "" || m.cruiseStatus() != cruiseQuiet {
		return "", false
	}
	messageRow := maxInt(2, height/2)
	if row != messageRow {
		return "", false
	}
	runes := []rune(m.quietMessage)
	if len(runes) > width-2 {
		runes = runes[:maxInt(width-2, 0)]
	}
	start := maxInt(1, (width-len(runes))/2)
	index := col - start
	if index >= 0 && index < len(runes) {
		return r.styles.Status.Render(string(runes[index])), true
	}
	return "", false
}

func (r renderer) titleTop(width, height int) int {
	if r.usesMarqueeTitle(width, height) {
		return r.marqueeTitleTop(width, height)
	}
	return maxInt(2, height/3)
}

func (r renderer) marqueeTitleTop(width, height int) int {
	centered := maxInt(2, height/3-1)
	lastSafeTop := r.lastSafeMarqueeTitleTop(height)
	return minInt(centered, lastSafeTop)
}

func (r renderer) lastSafeMarqueeTitleTop(height int) int {
	playerRow := height - 2
	return playerRow - marqueeTitlePlayerGapRows - 1 - marqueeTitleMaxOffset
}

func (r renderer) titleRows(width, height int) []titleRow {
	if !r.usesMarqueeTitle(width, height) {
		return []titleRow{
			{rowOffset: 0, text: r.glyphs.TitleLine1, style: r.styles.Score},
			{rowOffset: 2, text: r.glyphs.TitleLine2, style: r.styles.Status},
			{rowOffset: 4, text: r.glyphs.TitleLine3, style: r.styles.Status},
		}
	}
	return []titleRow{
		{rowOffset: 0, text: "██████╗ ██╗   ██╗███████╗██████╗ ██╗   ██╗", style: r.styles.TitleEdge},
		{rowOffset: 1, text: "██╔═══██╗██║   ██║██╔════╝██╔══██╗╚██╗ ██╔╝", style: r.styles.TitleFace},
		{rowOffset: 2, text: "██║   ██║██║   ██║█████╗  ██████╔╝ ╚████╔╝ ", style: r.styles.TitleFace},
		{rowOffset: 3, text: "██║▄▄ ██║██║   ██║██╔══╝  ██╔══██╗  ╚██╔╝  ", style: r.styles.TitleAccent},
		{rowOffset: 4, text: "╚██████╔╝╚██████╔╝███████╗██║  ██║   ██║   ", style: r.styles.TitleEdge},
		{rowOffset: 5, text: " ╚══▀▀═╝ ╚═════╝ ╚══════╝╚═╝  ╚═╝   ╚═╝   ", style: r.styles.TitleShadow},
		{rowOffset: 7, text: "██████╗ ██╗      █████╗ ███████╗████████╗", style: r.styles.TitleFace},
		{rowOffset: 8, text: "██╔══██╗██║     ██╔══██╗██╔════╝╚══██╔══╝", style: r.styles.TitleAccent},
		{rowOffset: 9, text: "██████╔╝██║     ███████║███████╗   ██║   ", style: r.styles.TitleAccent},
		{rowOffset: 10, text: "██╔══██╗██║     ██╔══██║╚════██║   ██║   ", style: r.styles.TitleFace},
		{rowOffset: 11, text: "██████╔╝███████╗██║  ██║███████║   ██║   ", style: r.styles.TitleEdge},
		{rowOffset: 12, text: "╚═════╝ ╚══════╝╚═╝  ╚═╝╚══════╝   ╚═╝   ", style: r.styles.TitleShadow},
		{rowOffset: 14, text: r.glyphs.TitleLine2, style: r.styles.Status},
		{rowOffset: 16, text: r.glyphs.TitleLine3, style: r.styles.Status},
	}
}

func (r renderer) usesMarqueeTitle(width, height int) bool {
	return !r.ascii && width >= 72 && r.lastSafeMarqueeTitleTop(height) >= 2
}

type starKind int

const (
	noStar starKind = iota
	dimStar
	brightStar
)

func (r renderer) star(m Model, row, col, width, height int) starKind {
	if row <= 0 || row >= height-1 || col <= 0 || col >= width-1 {
		return noStar
	}
	if r.inCruiseClearLane(m, row, col, width, height) {
		return noStar
	}
	for _, star := range m.cruiseStars {
		if !star.visible || int(star.row) != row || star.col != col {
			continue
		}
		if star.bright {
			return brightStar
		}
		return dimStar
	}
	return noStar
}

func starHash(m Model, width, height, sourceRow, col int) uint32 {
	h := fnv.New32a()
	_, _ = fmt.Fprintf(h, "%s/%s/%s/%s/%d/%d/%d/%d", m.target.Database, m.target.Branch, m.target.Keyspace, m.target.Shard, width, height, sourceRow, col)
	return h.Sum32()
}

func starSparkleBucket(frameBucket int) int {
	if starSparkleFrames <= 1 {
		return frameBucket
	}
	return frameBucket / starSparkleFrames
}

func starSourceRow(row, height, offset int) int {
	interiorHeight := height - 2
	if interiorHeight <= 0 {
		return row
	}
	return positiveMod(row-1-offset, interiorHeight) + 1
}

func positiveMod(value, divisor int) int {
	result := value % divisor
	if result < 0 {
		return result + divisor
	}
	return result
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (r renderer) inCruiseClearLane(m Model, row, col, width, height int) bool {
	if m.titleVisible && m.cruiseStatus() == cruiseQuiet {
		top := r.titleTop(width, height)
		titleWidth := 0
		lastTitleRow := 0
		for _, titleRow := range r.titleRows(width, height) {
			titleWidth = maxInt(titleWidth, len([]rune(titleRow.text)))
			lastTitleRow = maxInt(lastTitleRow, titleRow.rowOffset)
		}
		titleStart := maxInt(1, (width-titleWidth)/2-1)
		titleEnd := titleStart + titleWidth + 1
		if titleEnd > width-2 {
			titleEnd = width - 2
		}
		if row >= top && row <= top+lastTitleRow && col >= titleStart && col <= titleEnd {
			return true
		}
		if row == top+lastTitleRow+1 {
			return true
		}
	}

	playerRow := m.playerRow()
	return row >= playerRow-2 && row <= playerRow && col >= m.playerCol-3 && col <= m.playerCol+3
}

func fitStyledLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "")
}

func useASCIIFallback() bool {
	if os.Getenv("TERM") == "dumb" {
		return true
	}
	for _, name := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		value := os.Getenv(name)
		if value == "C" || value == "POSIX" {
			return true
		}
	}
	return false
}
