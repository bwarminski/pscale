# Journal

## 2026-06-29

- Started Tasks 1 and 2 of revised PewPew Phase 2 on `wip/pewpew-phase-2`.
- Scope is limited to the nested `pscale` repo. Do not touch coordination repo files or revert shared workspace changes.
- Preserve arcade production read-only boundary: no destructive action API calls and no `internal/connections/tui` import from production arcade code.
- RED command tests failed because PewPew made zero live source requests before implementation.
- RED arcade tests failed at compile because snapshot refresh messages and live snapshot state did not exist yet.
- Debugging note: do not assert nonexistent live connection sort query params in HTTP handlers; the client applies sort locally, and aborting a handler can make arcade refresh tests spin on degraded fetches.
- GREEN verification passed for focused PewPew command tests, focused arcade refresh tests, and both touched packages.
