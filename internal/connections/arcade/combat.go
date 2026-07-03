package arcade

import "time"

const (
	enemySuppressionDuration = 2 * time.Second
	effectDuration           = 300 * time.Millisecond
	hitScore                 = 100
)

type combatEnemy struct {
	ID       string
	Class    enemyClass
	ColorKey string
	Row      int
	Col      int
	Hitbox   rect
}

type scenarioEnemy struct {
	ID    string
	Class enemyClass
}

type combatEffect struct {
	Row       int
	Col       int
	Remaining time.Duration
	Age       time.Duration
}

type suppressedEnemy struct {
	Remaining time.Duration
}

type bulletMotion struct {
	start bullet
	end   bullet
}

func bulletHitsEnemy(b bullet, enemy combatEnemy) bool {
	row := int(b.row)
	col := b.col
	return row >= enemy.Row+enemy.Hitbox.Row &&
		row < enemy.Row+enemy.Hitbox.Row+enemy.Hitbox.Height &&
		col >= enemy.Col+enemy.Hitbox.Col &&
		col < enemy.Col+enemy.Hitbox.Col+enemy.Hitbox.Width
}

func bulletPathHitsEnemy(path bulletMotion, enemy combatEnemy) bool {
	left := enemy.Col + enemy.Hitbox.Col
	right := left + enemy.Hitbox.Width
	if path.end.col < left || path.end.col >= right {
		return false
	}

	startRow := int(path.start.row)
	endRow := int(path.end.row)
	minRow := minInt(startRow, endRow)
	maxRow := maxInt(startRow, endRow)
	top := enemy.Row + enemy.Hitbox.Row
	bottom := top + enemy.Hitbox.Height - 1

	return maxRow >= top && minRow <= bottom
}
