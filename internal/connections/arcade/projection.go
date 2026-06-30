package arcade

import (
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	live "github.com/planetscale/cli/internal/connections"
)

type enemyClass string

const (
	enemyClassActive          enemyClass = "active"
	enemyClassBlocked         enemyClass = "blocked"
	enemyClassBlocker         enemyClass = "blocker"
	enemyClassIdleTransaction enemyClass = "idle_transaction"
	enemyClassLockWait        enemyClass = "lock_wait"
	enemyClassClientWait      enemyClass = "client_wait"
	enemyClassIOWait          enemyClass = "io_wait"
	enemyClassInternalWait    enemyClass = "internal_wait"
	enemyClassUnknown         enemyClass = "unknown"
)

type projectedEnemy struct {
	ID       string
	Class    enemyClass
	ColorKey string
}

func projectCombatEntities(list live.ConnectionList) []projectedEnemy {
	blockingCounts := live.BlockingCounts(list.Connections)
	entities := make([]projectedEnemy, 0, len(list.Connections))
	for _, conn := range list.Connections {
		if connectionIsQuiet(conn) {
			continue
		}
		class := classifyConnection(conn, blockingCounts)
		entities = append(entities, projectedEnemy{
			ID:       connectionProjectedID(conn),
			Class:    class,
			ColorKey: connectionColorKey(conn),
		})
	}
	return entities
}

func classifyConnection(conn live.Connection, blockingCounts map[int]int) enemyClass {
	state := strings.ToLower(strings.TrimSpace(conn.State))
	if state == "idle in transaction" {
		return enemyClassIdleTransaction
	}

	if state == "active" {
		if len(conn.BlockedBy) > 0 {
			return enemyClassBlocked
		}
		if blockingCounts[conn.PID] > 0 {
			return enemyClassBlocker
		}
		if class := classifyWait(conn); class != enemyClassUnknown {
			return class
		}
		return enemyClassActive
	}

	if class := classifyWait(conn); class != enemyClassUnknown {
		return class
	}
	return enemyClassUnknown
}

func classifyWait(conn live.Connection) enemyClass {
	waitType := strings.ToLower(strings.TrimSpace(conn.WaitEventType))
	waitEvent := strings.ToLower(strings.TrimSpace(conn.WaitEvent))

	switch waitType {
	case "":
		return classifyWaitEvent(waitEvent)
	case "lock":
		return enemyClassLockWait
	case "client":
		return enemyClassClientWait
	case "io":
		return enemyClassIOWait
	case "lwlock", "ipc":
		return enemyClassInternalWait
	}
	return classifyWaitEvent(waitEvent)
}

func classifyWaitEvent(waitEvent string) enemyClass {
	if waitEvent == "" {
		return enemyClassUnknown
	}
	if strings.Contains(waitEvent, "client") {
		return enemyClassClientWait
	}
	if strings.Contains(waitEvent, "read") || strings.Contains(waitEvent, "write") || strings.Contains(waitEvent, "io") {
		return enemyClassIOWait
	}
	return enemyClassUnknown
}

func connectionProjectedID(conn live.Connection) string {
	if value := strings.TrimSpace(live.DerefString(conn.QueryID)); value != "" {
		return value
	}
	if value := strings.TrimSpace(live.DerefString(conn.TransactionID)); value != "" {
		return value
	}
	if value := strings.TrimSpace(live.DerefString(conn.ConnectionID)); value != "" {
		return value
	}
	return hashString(fmt.Sprintf("%s|%d|%s|%s|%s", conn.Instance, conn.PID, formatTime(conn.XactStart), formatTime(conn.QueryStart), normalizedQuery(conn.QueryText)))
}

func connectionColorKey(conn live.Connection) string {
	return hashString(strings.Join([]string{
		normalizedQuery(conn.QueryText),
		conn.ApplicationName,
		conn.Username,
	}, "|"))
}

func formatTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func normalizedQuery(query string) string {
	normalized := strings.Join(strings.Fields(strings.TrimSpace(query)), " ")
	return strings.TrimSuffix(strings.ToLower(normalized), ";")
}

func hashString(value string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(value))
	return fmt.Sprintf("%016x", h.Sum64())
}
