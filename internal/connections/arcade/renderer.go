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
	Explosion        string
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
		g.Explosion,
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

type point struct {
	row int
	col int
}

type titleLayout struct {
	visible      bool
	top          int
	rows         []titleRow
	clearStart   int
	clearEnd     int
	lastTitleRow int
}

type messageLayout struct {
	visible bool
	row     int
	start   int
	runes   []rune
}

type renderContext struct {
	width         int
	height        int
	title         titleLayout
	message       messageLayout
	playerSprites map[point]spriteCellSpec
	combatSprites map[point]combatSpriteCell
	effects       map[point]string
	enemies       map[point]struct{}
	bullets       map[point]struct{}
	stars         map[point]starKind
}

type combatSpriteCell struct {
	glyph    string
	colorKey string
	role     spriteRole
}

type explosionCell struct {
	point point
	glyph string
}

var enemyPalette = []lipgloss.Color{
	lipgloss.Color("201"),
	lipgloss.Color("204"),
	lipgloss.Color("208"),
	lipgloss.Color("214"),
	lipgloss.Color("178"),
	lipgloss.Color("81"),
	lipgloss.Color("45"),
	lipgloss.Color("39"),
	lipgloss.Color("51"),
	lipgloss.Color("118"),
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
		Explosion:        "✦",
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
		Explosion:        "*",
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

	line1 := []string{
		r.styles.HUDValue.Render(fmt.Sprintf("%-14s", target)),
		r.styles.HUDValue.Render(fmt.Sprintf("%-10s", branch)),
		r.styles.Safety.Render("READ-ONLY"),
		statusStyle.Render(status),
	}
	line2 := []string{
		r.styles.HUDLabel.Render(connectionHUDText(m, true)),
		r.styles.HUDLabel.Render("A/D MOVE"),
		r.styles.HUDLabel.Render("ESC PAUSE"),
		r.styles.HUDLabel.Render("Q QUIT"),
	}
	if combatActive(m) {
		line1 = append(line1, r.styles.Score.Render(fmt.Sprintf("SCORE %06d", m.score)))
		line2 = []string{
			r.styles.HUDLabel.Render(connectionHUDText(m, true)),
			r.styles.HUDLabel.Render("A/D MOVE"),
			r.styles.HUDLabel.Render("SPACE FIRE"),
			r.styles.HUDLabel.Render("ESC PAUSE"),
			r.styles.HUDLabel.Render("Q QUIT"),
		}
	}

	return []string{
		fitStyledLine(strings.Join(line1, "  "), width),
		fitStyledLine(strings.Join(line2, "   "), width),
	}
}

func (r renderer) cruiseStatusText(m Model) string {
	if m.paused {
		return "PAUSED"
	}
	if m.lastSnapshotError != "" {
		return "REFRESH ERROR"
	}
	if combatVisualActive(m) {
		return "COMBAT"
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
	ctx := r.newRenderContext(m, width, height)
	lines := make([]string, 0, height)
	lines = append(lines, r.frameLine(r.glyphs.FrameTopLeft, r.glyphs.FrameTopRight, width))
	for row := 1; row < height-1; row++ {
		var line strings.Builder
		line.WriteString(r.styles.Frame.Render(r.glyphs.FrameVertical))
		for col := 1; col < width-1; col++ {
			line.WriteString(r.cell(m, ctx, row, col))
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

func (r renderer) newRenderContext(m Model, width, height int) renderContext {
	ctx := renderContext{
		width:         width,
		height:        height,
		title:         r.newTitleLayout(m, width, height),
		message:       r.newMessageLayout(m, width, height),
		playerSprites: make(map[point]spriteCellSpec),
		combatSprites: make(map[point]combatSpriteCell),
		effects:       make(map[point]string, len(m.effects)),
		enemies:       make(map[point]struct{}, len(m.enemies)),
		bullets:       make(map[point]struct{}, len(m.bullets)),
		stars:         make(map[point]starKind, len(m.cruiseStars)),
	}
	player := playerSpriteFor(spriteTierForBoard(width, height))
	for rowOffset, spriteRow := range r.spriteRows(player) {
		for colOffset, cell := range []rune(spriteRow) {
			if string(cell) == spriteTransparentCell {
				continue
			}
			role := spriteRolePlayerBody
			if rowOffset < len(player.Cells) && colOffset < len(player.Cells[rowOffset]) {
				role = player.Cells[rowOffset][colOffset].Role
			}
			ctx.playerSprites[point{
				row: playerTopRow(m, player) + rowOffset,
				col: m.playerCol + colOffset,
			}] = spriteCellSpec{Glyph: string(cell), Role: role}
		}
	}
	for _, enemy := range m.combatEnemies {
		spec := enemySpriteFor(enemy.Class, spriteTierForBoard(width, height))
		rows, cells := renderedSpriteCells(spec, m.frameBucket, r.ascii)
		for rowOffset, spriteRow := range rows {
			for colOffset, cell := range []rune(spriteRow) {
				if string(cell) == spriteTransparentCell {
					continue
				}
				role := spriteRoleShell
				if rowOffset < len(cells) && colOffset < len(cells[rowOffset]) {
					role = cells[rowOffset][colOffset].Role
				}
				ctx.combatSprites[point{
					row: enemy.Row + rowOffset,
					col: enemy.Col + colOffset,
				}] = combatSpriteCell{glyph: string(cell), colorKey: enemy.ColorKey, role: role}
			}
		}
	}
	for _, effect := range m.effects {
		for _, cell := range explosionCells(effect) {
			if cell.point.row <= 0 || cell.point.row >= height-1 || cell.point.col <= 0 || cell.point.col >= width-1 {
				continue
			}
			ctx.effects[cell.point] = cell.glyph
		}
	}
	for _, enemy := range m.enemies {
		ctx.enemies[point{row: enemy.row, col: enemy.col}] = struct{}{}
	}
	for _, bullet := range m.bullets {
		ctx.bullets[point{row: int(bullet.row), col: bullet.col}] = struct{}{}
	}
	for _, star := range m.cruiseStars {
		if !star.visible {
			continue
		}
		kind := dimStar
		if star.bright {
			kind = brightStar
		}
		ctx.stars[point{row: int(star.row), col: star.col}] = kind
	}
	return ctx
}

func (r renderer) cell(m Model, ctx renderContext, row, col int) string {
	if titleCell, ok := r.titleCell(ctx, row, col); ok {
		return titleCell
	}
	if messageCell, ok := r.quietMessageCell(ctx, row, col); ok {
		return messageCell
	}
	p := point{row: row, col: col}
	if playerCell, ok := ctx.playerSprites[p]; ok {
		return r.playerStyle(playerCell.Role).Render(playerCell.Glyph)
	}
	if effectGlyph, ok := ctx.effects[p]; ok {
		return r.styles.Score.Render(effectGlyph)
	}
	if spriteCell, ok := ctx.combatSprites[p]; ok {
		return r.spriteStyle(spriteCell.colorKey, spriteCell.role).Render(spriteCell.glyph)
	}
	if _, ok := ctx.enemies[p]; ok {
		return r.styles.Enemy.Render(r.glyphs.EnemyBasic)
	}
	if _, ok := ctx.bullets[p]; ok {
		return r.styles.Bullet.Render(r.glyphs.Bullet)
	}
	star := ctx.star(m, p)
	switch star {
	case brightStar:
		return r.styles.StarHot.Render(r.glyphs.StarBright)
	case dimStar:
		return r.styles.StarDim.Render(r.glyphs.StarDim)
	default:
		return " "
	}
}

func explosionCells(effect combatEffect) []explosionCell {
	frame := explosionFrame(effect)
	cells := make([]explosionCell, 0, 9)
	for rowOffset, row := range frame {
		for colOffset, glyph := range []rune(row) {
			if string(glyph) == spriteTransparentCell {
				continue
			}
			cells = append(cells, explosionCell{
				point: point{row: effect.Row + rowOffset - len(frame)/2, col: effect.Col + colOffset - lipgloss.Width(row)/2},
				glyph: string(glyph),
			})
		}
	}
	return cells
}

func explosionFrame(effect combatEffect) []string {
	if effect.Age < effectDuration/3 {
		return []string{"✦"}
	}
	if effect.Age < 2*effectDuration/3 {
		return []string{"╲│╱", "─✦─", "╱│╲"}
	}
	return []string{". .", " . ", ". ."}
}

func (r renderer) spriteStyle(colorKey string, role spriteRole) lipgloss.Style {
	switch role {
	case spriteRoleCore:
		return r.styles.Enemy.Foreground(lipgloss.Color("231"))
	case spriteRoleCoreHot:
		return r.styles.Enemy.Foreground(lipgloss.Color("214"))
	case spriteRoleCoreCool:
		return r.styles.Enemy.Foreground(lipgloss.Color("51"))
	case spriteRoleCoreSignal:
		return r.styles.Enemy.Foreground(lipgloss.Color("226"))
	case spriteRoleCoreMuted:
		return r.styles.Enemy.Foreground(lipgloss.Color("118"))
	case spriteRoleAccent:
		return r.styles.Enemy.Foreground(lipgloss.Color("226"))
	case spriteRoleDim:
		return r.styles.Enemy.Foreground(lipgloss.Color("245")).Faint(true)
	case spriteRoleShell:
		return r.enemyShellStyle(colorKey)
	default:
		return r.enemyShellStyle(colorKey)
	}
}

func (r renderer) playerStyle(role spriteRole) lipgloss.Style {
	switch role {
	case spriteRolePlayerNose:
		return r.styles.Player.Foreground(lipgloss.Color("226"))
	case spriteRolePlayerWing:
		return r.styles.Player.Foreground(lipgloss.Color("201"))
	case spriteRolePlayerBody:
		return r.styles.Player.Foreground(lipgloss.Color("51"))
	default:
		return r.styles.Player
	}
}

func (r renderer) enemyShellStyle(colorKey string) lipgloss.Style {
	if colorKey == "" || len(enemyPalette) == 0 {
		return r.styles.Enemy
	}

	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(colorKey))
	return r.styles.Enemy.Foreground(enemyPalette[int(hasher.Sum32())%len(enemyPalette)])
}

func (r renderer) newTitleLayout(m Model, width, height int) titleLayout {
	if !m.titleVisible {
		return titleLayout{}
	}
	rows := r.titleRows(width, height)
	layout := titleLayout{
		visible: true,
		top:     r.titleTop(width, height),
		rows:    rows,
	}
	titleWidth := 0
	for _, titleRow := range rows {
		titleWidth = maxInt(titleWidth, len([]rune(titleRow.text)))
		layout.lastTitleRow = maxInt(layout.lastTitleRow, titleRow.rowOffset)
	}
	layout.clearStart = maxInt(1, (width-titleWidth)/2-1)
	layout.clearEnd = layout.clearStart + titleWidth + 1
	if layout.clearEnd > width-2 {
		layout.clearEnd = width - 2
	}
	return layout
}

func (r renderer) titleCell(ctx renderContext, row, col int) (string, bool) {
	if !ctx.title.visible {
		return "", false
	}
	for _, titleRow := range ctx.title.rows {
		if row != ctx.title.top+titleRow.rowOffset {
			continue
		}
		runes := []rune(titleRow.text)
		start := maxInt(1, (ctx.width-len(runes))/2)
		index := col - start
		if index >= 0 && index < len(runes) {
			return titleRow.style.Render(string(runes[index])), true
		}
	}
	return "", false
}

func (r renderer) newMessageLayout(m Model, width, height int) messageLayout {
	if m.titleVisible || combatVisualActive(m) || m.quietMessage == "" || m.lastSnapshotError != "" || m.cruiseStatus() != cruiseQuiet {
		return messageLayout{}
	}
	runes := []rune(m.quietMessage)
	if len(runes) > width-2 {
		runes = runes[:maxInt(width-2, 0)]
	}
	return messageLayout{
		visible: true,
		row:     maxInt(2, height/2),
		start:   maxInt(1, (width-len(runes))/2),
		runes:   runes,
	}
}

func (r renderer) quietMessageCell(ctx renderContext, row, col int) (string, bool) {
	if !ctx.message.visible || row != ctx.message.row {
		return "", false
	}
	index := col - ctx.message.start
	if index >= 0 && index < len(ctx.message.runes) {
		return r.styles.Status.Render(string(ctx.message.runes[index])), true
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
	lastSafeTop := r.lastSafeMarqueeTitleTop(width, height)
	return minInt(centered, lastSafeTop)
}

func (r renderer) lastSafeMarqueeTitleTop(width, height int) int {
	playerRow := height - 2
	playerHeight := playerSpriteFor(spriteTierForBoard(width, height)).Height
	return playerRow - (playerHeight - 1) - marqueeTitlePlayerGapRows - 1 - marqueeTitleMaxOffset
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
	return !r.ascii && width >= 72 && r.lastSafeMarqueeTitleTop(width, height) >= 2
}

type starKind int

const (
	noStar starKind = iota
	dimStar
	brightStar
)

func (ctx renderContext) star(m Model, p point) starKind {
	if p.row <= 0 || p.row >= ctx.height-1 || p.col <= 0 || p.col >= ctx.width-1 {
		return noStar
	}
	if ctx.inCruiseClearLane(m, p) {
		return noStar
	}
	if star, ok := ctx.stars[p]; ok {
		return star
	}
	return noStar
}

func (r renderer) spriteRows(spec spriteSpec) []string {
	if r.ascii && len(spec.ASCII) > 0 {
		return spec.ASCII
	}
	return spec.Rows
}

func renderedSpriteCells(spec spriteSpec, frameBucket int, ascii bool) ([]string, [][]spriteCellSpec) {
	if ascii && len(spec.ASCII) > 0 {
		return spec.ASCII, spriteCellsFromRows(spec.ASCII, spriteRoleShell)
	}
	if len(spec.AlternateRows) > 0 && (frameBucket/8)%2 == 1 {
		return spec.AlternateRows, spec.AlternateCells
	}
	return spec.Rows, spec.Cells
}

func combatActive(m Model) bool {
	return len(m.combatEnemies) > 0 || m.score > 0 || len(m.effects) > 0
}

func combatVisualActive(m Model) bool {
	return len(m.combatEnemies) > 0 || len(m.bullets) > 0 || len(m.effects) > 0
}

func playerTopRow(m Model, spec spriteSpec) int {
	return m.playerRow() - spec.Height + 1
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (ctx renderContext) inCruiseClearLane(m Model, p point) bool {
	if ctx.title.visible {
		if p.row >= ctx.title.top && p.row <= ctx.title.top+ctx.title.lastTitleRow && p.col >= ctx.title.clearStart && p.col <= ctx.title.clearEnd {
			return true
		}
		if p.row == ctx.title.top+ctx.title.lastTitleRow+1 {
			return true
		}
	}

	playerRow := m.playerRow()
	return p.row >= playerRow-2 && p.row <= playerRow && p.col >= m.playerCol-3 && p.col <= m.playerCol+3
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
