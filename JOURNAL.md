# Journal

## 2026-06-30

- Phase 3 final-review correction work is isolated to nested repo branch `wip/query-blast-phase-3`; do not edit the coordination repo and do not revert other authors' work.
- Query Blast safety invariant remains unchanged for production arcade code: no `internal/connections/tui` imports and no cancel/terminate action paths.
- Review fix A root cause: combat resolved bullet collisions only at pre-move and post-move endpoints, so a 250ms frame could move a bullet 4.5 rows and tunnel through a one-row hitbox. The fix keeps the pre-hit pass and makes the post-move pass check the traversed row range at the bullet column.
- Review fix B root cause: `FrameMsg` respected pause, but `handleKey` still accepted gameplay and debug mutation keys after the title was dismissed. The fix narrows paused input handling to quit and pause-toggle only.
- Review fix C root cause: projection preserved `ColorKey`, but the renderer collapsed combat sprites to a single shared enemy style. The fix carries a per-cell color key through render context and hashes it into a deterministic enemy palette so fingerprint identity survives in ANSI output without changing stripped shapes.
