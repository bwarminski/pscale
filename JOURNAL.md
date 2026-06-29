# Journal

## 2026-06-29

- PewPew Phase 2 Task 3 adds cruise-state detection without projecting snapshots into enemies. Empty, idle, and sleep snapshots are quiet; any other connection state, including idle in transaction, is activity.
- The quiet title screen is separate from quiet cruise. The title remains visible after the initial quiet fetch until Enter dismisses it; quiet cruise status appears after dismissal.
- Narrow arcade headers need a dedicated status line because `ACTIVITY DETECTED` plus read-only and score text does not fit in 40 columns.
