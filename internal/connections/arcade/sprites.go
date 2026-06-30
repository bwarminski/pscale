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

type spriteSpec struct {
	ID     string
	Tier   spriteTier
	Rows   []string
	Width  int
	Height int
	Hitbox rect
	Origin spritePoint
	Muzzle spritePoint
	ASCII  []string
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
		return spriteWithASCII("enemy-active-normal", spriteTierNormal, []string{"\\█/", " ▼ "}, []string{"/#/", " V "})
	case enemyClassBlocked:
		return spriteWithASCII("enemy-blocked-normal", spriteTierNormal, []string{" ◦ ", "/█\\"}, []string{" o ", "/#\\"})
	case enemyClassBlocker:
		return spriteWithASCII("enemy-blocker-normal", spriteTierNormal, []string{"╔█╗", "╚╩╝"}, []string{"/#\\", "\\#/"})
	case enemyClassIdleTransaction:
		return spriteWithASCII("enemy-idle-normal", spriteTierNormal, []string{"~█~", " ╨ "}, []string{"~#~", " U "})
	case enemyClassLockWait:
		return spriteWithASCII("enemy-lock-normal", spriteTierNormal, []string{"◆█◆", "╱█╲"}, []string{"*#*", "/#\\"})
	case enemyClassClientWait:
		return spriteWithASCII("enemy-client-normal", spriteTierNormal, []string{"≋█≋", " ╨ "}, []string{"-#-", " U "})
	case enemyClassIOWait:
		return spriteWithASCII("enemy-io-normal", spriteTierNormal, []string{"◜█◝", "◟═◞"}, []string{"@#@", "/=#"})
	case enemyClassInternalWait:
		return spriteWithASCII("enemy-internal-normal", spriteTierNormal, []string{"╳█╳", "╱╲ "}, []string{"x#x", "/\\ "})
	case enemyClassUnknown:
		return spriteWithASCII("enemy-unknown-normal", spriteTierNormal, []string{"░█░", " ╨ "}, []string{"=#=", " U "})
	default:
		return spriteWithASCII("enemy-unknown-normal", spriteTierNormal, []string{"░█░", " ╨ "}, []string{"=#=", " U "})
	}
}

func playerSpriteCompact() spriteSpec {
	return spriteWithASCII("player-compact", spriteTierCompact, []string{"▲"}, []string{"A"})
}

func playerSpriteNormal() spriteSpec {
	return spriteWithASCII(
		"player-normal",
		spriteTierNormal,
		[]string{"╭▲╮", "╰█╯", "╨╨ "},
		[]string{"/A\\", "<#>", "|| "},
	)
}

func compactSprite(id string, tier spriteTier, rows []string, ascii []string) spriteSpec {
	return spriteWithASCII(id, tier, rows, ascii)
}

func spriteWithASCII(id string, tier spriteTier, rows []string, ascii []string) spriteSpec {
	return spriteSpec{
		ID:     id,
		Tier:   tier,
		Rows:   rows,
		Width:  maxRuneLen(rows...),
		Height: len(rows),
		Hitbox: rect{
			Row:    0,
			Col:    0,
			Width:  maxRuneLen(rows...),
			Height: len(rows),
		},
		Origin: spritePoint{},
		Muzzle: spritePoint{
			Row: 0,
			Col: maxRuneLen(rows...) / 2,
		},
		ASCII: ascii,
	}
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
