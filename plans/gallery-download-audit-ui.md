# Gallery download audit in UI

Status: Completed (2026-12-17)

## Problem and outcome

The `recover-source -all` command checks saved gallery photo counts against
their source posts and requeues mismatches. Make that operation available from
the dashboard.

## Scope and acceptance criteria

- Start an all-gallery audit from the Admin tab and show live progress.
- Report checked, requeued, skipped, and failed gallery counts with useful
  per-gallery errors.
- Requeue mismatches through the existing crawler queues; do not requeue
  sources already queued or crawling.
- Prevent overlapping audits and surface operation errors.

## Implementation and constraints

Reuse `AuditAllGallerySources` and its source-post matching logic. Run long
audits asynchronously in the server and expose in-memory status for polling.
The audit makes bounded, sequential source requests as the existing command
does.

## Validation

`go test . ./services ./handlers ./cmd/recover-source` passed. The frontend
TypeScript/Vite build and targeted ESLint checks passed. Full `npm run lint`
still reports existing violations in unrelated/pre-existing code.
