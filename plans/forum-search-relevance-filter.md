# Forum Search Relevance Filter

Status: Completed
Completed: 2026-12-17

## Problem and intended outcome

Forum search can return loosely matched threads unrelated to the missing gallery.
Filter those results by the requested name and gallery phrases while keeping
filtered results available on demand.

## Scope and non-goals

- Filter the combined forum result list in the search dialog.
- Provide a control to show and hide results that do not match every query phrase.
- Do not change upstream search behavior, result ranking, or scraping.

## Acceptance criteria

1. By default, only results whose title contains every quoted search phrase appear.
2. Users can opt to show all returned results, with counts for visible and filtered results.
3. Empty or unparseable queries do not hide results.

## Implementation steps

1. Add normalized phrase matching for forum result titles.
2. Add a visible, accessible show/hide control and relevant/total counts.
3. Validate with frontend type-check and lint.

## Risks and constraints

- Strict phrase matching may hide useful partial matches; the show-all control keeps
  those results accessible.
- Search results are filtered client-side; no additional network requests are needed.

## Validation

- `git diff --check` passed.
- Frontend type-check and ESLint were attempted but could not run because Node.js is
  unavailable in the environment.
