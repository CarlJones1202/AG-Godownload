# Bounded server shutdown

**Status:** Completed (2026-12-15)

## Problem and outcome

Active crawls and worker tasks can keep the API process alive for many minutes
after Ctrl+C. Bound the graceful drain and provide an immediate force-stop path.

## Scope and non-goals

- Keep the first Ctrl+C graceful, but limit HTTP shutdown and worker draining.
- A second Ctrl+C immediately terminates the process.
- Leave interrupted crawl records recoverable by the existing startup requeue.
- Do not add end-to-end cancellation to individual downloader/ripper operations.

## Acceptance criteria

- Shutdown does not wait indefinitely for HTTP handlers or worker tasks.
- Second interrupt bypasses remaining shutdown work.
- Incomplete crawls remain recoverable after restart.
- Document behavior and test shutdown wait outcomes.

## Implementation and risks

Use a 5-second HTTP drain and a 30-second background-worker drain. A forced
process exit may interrupt file or database work in progress; existing startup
recovery requeues sources left in `crawling` or `queued` state.

## Validation

`C:\Program Files\Go\bin\go.exe test .` passed, including tests for completed,
timed-out, and second-interrupt shutdown waits.
