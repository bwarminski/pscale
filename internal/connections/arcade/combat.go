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
}

type suppressedEnemy struct {
	Remaining time.Duration
}

func bulletHitsEnemy(b bullet, enemy combatEnemy) bool {
	row := int(b.row)
	col := b.col
	return row >= enemy.Row+enemy.Hitbox.Row &&
		row < enemy.Row+enemy.Hitbox.Row+enemy.Hitbox.Height &&
		col >= enemy.Col+enemy.Hitbox.Col &&
		col < enemy.Col+enemy.Hitbox.Col+enemy.Hitbox.Width
}
