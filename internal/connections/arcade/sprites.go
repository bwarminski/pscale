package arcade

import "github.com/charmbracelet/lipgloss"

const spriteTransparentCell = " "

type spriteTier string

const (
	spriteTierCompact spriteTier = "compact"
	spriteTierNormal  spriteTier = "normal"
)

type rect struct {
	Row    int
	Col    int
	Width  int
	Height int
}

type spritePoint struct {
	Row int
	Col int
}

type spriteRole string

const (
	spriteRoleShell      spriteRole = "shell"
	spriteRoleCore       spriteRole = "core"
	spriteRoleCoreHot    spriteRole = "core_hot"
	spriteRoleCoreCool   spriteRole = "core_cool"
	spriteRoleCoreSignal spriteRole = "core_signal"
	spriteRoleCoreMuted  spriteRole = "core_muted"
	spriteRoleAccent     spriteRole = "accent"
	spriteRoleDim        spriteRole = "dim"
	spriteRolePlayerNose spriteRole = "player_nose"
	spriteRolePlayerBody spriteRole = "player_body"
	spriteRolePlayerWing spriteRole = "player_wing"
)

type spriteCellSpec struct {
	Glyph string
	Role  spriteRole
}

type spriteSpec struct {
	ID             string
	Tier           spriteTier
	Rows           []string
	Cells          [][]spriteCellSpec
	AlternateRows  []string
	AlternateCells [][]spriteCellSpec
	Width          int
	Height         int
	Hitbox         rect
	Origin         spritePoint
	Muzzle         spritePoint
	ASCII          []string
}

func spriteTierForBoard(width int, height int) spriteTier {
	if width < 72 || height < 22 {
		return spriteTierCompact
	}
	return spriteTierNormal
}

func enemySpriteFor(class enemyClass, tier spriteTier) spriteSpec {
	switch tier {
	case spriteTierCompact:
		return spriteSpecForEnemyCompact(class)
	case spriteTierNormal:
		return spriteSpecForEnemyNormal(class)
	default:
		return spriteSpecForEnemyNormal(class)
	}
}

func playerSpriteFor(tier spriteTier) spriteSpec {
	switch tier {
	case spriteTierCompact:
		return playerSpriteCompact()
	case spriteTierNormal:
		return playerSpriteNormal()
	default:
		return playerSpriteNormal()
	}
}

func spriteSpecForEnemyCompact(class enemyClass) spriteSpec {
	switch class {
	case enemyClassActive:
		return compactSprite("enemy-active-compact", spriteTierCompact, []string{"▼"}, []string{"V"})
	case enemyClassBlocked:
		return compactSprite("enemy-blocked-compact", spriteTierCompact, []string{"◦"}, []string{"o"})
	case enemyClassBlocker:
		return compactSprite("enemy-blocker-compact", spriteTierCompact, []string{"▣"}, []string{"#"})
	case enemyClassIdleTransaction:
		return compactSprite("enemy-idle-compact", spriteTierCompact, []string{"~"}, []string{"~"})
	case enemyClassLockWait:
		return compactSprite("enemy-lock-compact", spriteTierCompact, []string{"◆"}, []string{"O"})
	case enemyClassClientWait:
		return compactSprite("enemy-client-compact", spriteTierCompact, []string{"≋"}, []string{"~"})
	case enemyClassIOWait:
		return compactSprite("enemy-io-compact", spriteTierCompact, []string{"◉"}, []string{"@"})
	case enemyClassInternalWait:
		return compactSprite("enemy-internal-compact", spriteTierCompact, []string{"╳"}, []string{"x"})
	case enemyClassUnknown:
		return compactSprite("enemy-unknown-compact", spriteTierCompact, []string{"?"}, []string{"?"})
	default:
		return compactSprite("enemy-unknown-compact", spriteTierCompact, []string{"?"}, []string{"?"})
	}
}

func spriteSpecForEnemyNormal(class enemyClass) spriteSpec {
	switch class {
	case enemyClassActive:
		spec := spriteWithRoles("enemy-active-normal", spriteTierNormal,
			[]string{"\\█/", " ▼ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreCool, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			},
			[]string{"/#/", " V "})
		return spriteWithAlternate(spec,
			[]string{"<█>", " ▼ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreCool, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			})
	case enemyClassBlocked:
		spec := spriteWithRoles("enemy-blocked-normal", spriteTierNormal,
			[]string{" ◦ ", "/█\\"},
			[][]spriteRole{
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
				{spriteRoleShell, spriteRoleCoreMuted, spriteRoleShell},
			},
			[]string{" o ", "/#\\"})
		return spriteWithAlternate(spec,
			[]string{" ○ ", "/█\\"},
			[][]spriteRole{
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
				{spriteRoleShell, spriteRoleCoreMuted, spriteRoleShell},
			})
	case enemyClassBlocker:
		spec := spriteWithRoles("enemy-blocker-normal", spriteTierNormal,
			[]string{"╔█╗", "╚╩╝"},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreHot, spriteRoleShell},
				{spriteRoleShell, spriteRoleAccent, spriteRoleShell},
			},
			[]string{"/#\\", "\\#/"})
		return spriteWithAlternate(spec,
			[]string{"╔╬╗", "╚╩╝"},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreHot, spriteRoleShell},
				{spriteRoleShell, spriteRoleAccent, spriteRoleShell},
			})
	case enemyClassIdleTransaction:
		spec := spriteWithRoles("enemy-idle-normal", spriteTierNormal,
			[]string{"~█~", " ╨ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreMuted, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			},
			[]string{"~#~", " U "})
		return spriteWithAlternate(spec,
			[]string{"≈█≈", " ╨ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreMuted, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			})
	case enemyClassLockWait:
		spec := spriteWithRoles("enemy-lock-normal", spriteTierNormal,
			[]string{"◆█◆", "╱█╲"},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreHot, spriteRoleShell},
				{spriteRoleAccent, spriteRoleCoreHot, spriteRoleAccent},
			},
			[]string{"*#*", "/#\\"})
		return spriteWithAlternate(spec,
			[]string{"◇▓◇", "╲▓╱"},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreHot, spriteRoleShell},
				{spriteRoleAccent, spriteRoleCoreHot, spriteRoleAccent},
			})
	case enemyClassClientWait:
		spec := spriteWithRoles("enemy-client-normal", spriteTierNormal,
			[]string{"≋█≋", " ╨ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreSignal, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			},
			[]string{"-#-", " U "})
		return spriteWithAlternate(spec,
			[]string{"≈▒≈", " ╨ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreSignal, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			})
	case enemyClassIOWait:
		spec := spriteWithRoles("enemy-io-normal", spriteTierNormal,
			[]string{"◜█◝", "◟═◞"},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreCool, spriteRoleShell},
				{spriteRoleShell, spriteRoleAccent, spriteRoleShell},
			},
			[]string{"@#@", "/=#"})
		return spriteWithAlternate(spec,
			[]string{"◝◉◜", "◞═◟"},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreCool, spriteRoleShell},
				{spriteRoleShell, spriteRoleAccent, spriteRoleShell},
			})
	case enemyClassInternalWait:
		spec := spriteWithRoles("enemy-internal-normal", spriteTierNormal,
			[]string{"╳█╳", "╱╲ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreHot, spriteRoleShell},
				{spriteRoleAccent, spriteRoleShell, spriteRoleDim},
			},
			[]string{"x#x", "/\\ "})
		return spriteWithAlternate(spec,
			[]string{"╋▓╋", "╲╱ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreHot, spriteRoleShell},
				{spriteRoleAccent, spriteRoleShell, spriteRoleDim},
			})
	case enemyClassUnknown:
		spec := spriteWithRoles("enemy-unknown-normal", spriteTierNormal,
			[]string{"░█░", " ╨ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreMuted, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			},
			[]string{"=#=", " U "})
		return spriteWithAlternate(spec,
			[]string{"▒░▒", " ╨ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreMuted, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			})
	default:
		spec := spriteWithRoles("enemy-unknown-normal", spriteTierNormal,
			[]string{"░█░", " ╨ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreMuted, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			},
			[]string{"=#=", " U "})
		return spriteWithAlternate(spec,
			[]string{"▒░▒", " ╨ "},
			[][]spriteRole{
				{spriteRoleShell, spriteRoleCoreMuted, spriteRoleShell},
				{spriteRoleDim, spriteRoleAccent, spriteRoleDim},
			})
	}
}

func playerSpriteCompact() spriteSpec {
	return spriteWithASCII("player-compact", spriteTierCompact, []string{"▲"}, []string{"A"})
}

func playerSpriteNormal() spriteSpec {
	return spriteWithRoles(
		"player-normal",
		spriteTierNormal,
		[]string{" ▲ ", "/█\\"},
		[][]spriteRole{
			{spriteRoleDim, spriteRolePlayerNose, spriteRoleDim},
			{spriteRolePlayerWing, spriteRolePlayerBody, spriteRolePlayerWing},
		},
		[]string{" A ", "/|\\"},
	)
}

func compactSprite(id string, tier spriteTier, rows []string, ascii []string) spriteSpec {
	return spriteWithASCII(id, tier, rows, ascii)
}

func spriteWithASCII(id string, tier spriteTier, rows []string, ascii []string) spriteSpec {
	width := maxRuneLen(rows...)
	return spriteSpec{
		ID:     id,
		Tier:   tier,
		Rows:   rows,
		Cells:  spriteCellsFromRows(rows, spriteRoleShell),
		Width:  width,
		Height: len(rows),
		Hitbox: rect{
			Row:    0,
			Col:    0,
			Width:  width,
			Height: len(rows),
		},
		Origin: spritePoint{},
		Muzzle: spritePoint{
			Row: 0,
			Col: width / 2,
		},
		ASCII: ascii,
	}
}

func spriteCellsFromRows(rows []string, fallback spriteRole) [][]spriteCellSpec {
	cells := make([][]spriteCellSpec, 0, len(rows))
	for _, row := range rows {
		runes := []rune(row)
		cellRow := make([]spriteCellSpec, 0, len(runes))
		for _, cell := range runes {
			role := fallback
			if string(cell) == spriteTransparentCell {
				role = spriteRoleDim
			}
			cellRow = append(cellRow, spriteCellSpec{Glyph: string(cell), Role: role})
		}
		cells = append(cells, cellRow)
	}
	return cells
}

func spriteWithRoles(id string, tier spriteTier, rows []string, roles [][]spriteRole, ascii []string) spriteSpec {
	spec := spriteWithASCII(id, tier, rows, ascii)
	for rowIndex := range spec.Cells {
		for colIndex := range spec.Cells[rowIndex] {
			if rowIndex < len(roles) && colIndex < len(roles[rowIndex]) {
				spec.Cells[rowIndex][colIndex].Role = roles[rowIndex][colIndex]
			}
		}
	}
	return spec
}

func spriteWithAlternate(spec spriteSpec, rows []string, roles [][]spriteRole) spriteSpec {
	spec.AlternateRows = rows
	spec.AlternateCells = spriteCellsFromRows(rows, spriteRoleShell)
	for rowIndex := range spec.AlternateCells {
		for colIndex := range spec.AlternateCells[rowIndex] {
			if rowIndex < len(roles) && colIndex < len(roles[rowIndex]) {
				spec.AlternateCells[rowIndex][colIndex].Role = roles[rowIndex][colIndex]
			}
		}
	}
	return spec
}

func maxRuneLen(rows ...string) int {
	maxLen := 0
	for _, row := range rows {
		if width := lipgloss.Width(row); width > maxLen {
			maxLen = width
		}
	}
	return maxLen
}
