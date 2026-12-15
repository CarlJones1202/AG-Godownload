# Indexxx-assisted provider alias import

Status: Completed
Completed: 2026-12-15

## Problem and intended outcome

People can use different names on different studios. Let users copy the
site-to-model-name rows from an Indexxx profile and import supported mappings
without requiring a TPDB key, a StashDB profile, or automated access to
Indexxx.

## Scope and non-goals

- Parse user-pasted Indexxx rows, map known studio domains to scanner providers,
  and show a reviewable preview before saving.
- Reuse provider-alias persistence and its existing scan-queue behavior.
- Do not fetch Indexxx pages, bypass access controls, or infer a provider from
  an unscoped alias.
- Do not silently map unknown domains.

## Acceptance criteria

1. A person page accepts copied tabular and `domain | alias` rows.
2. Supported site domains are mapped automatically to their provider names;
   duplicate and already-saved aliases are not saved again.
3. Users explicitly select mappings to save, and errors are visible.
4. Import works without StashDB or external API credentials.
5. Focused parser/backend tests and frontend type checks pass.

## Implementation steps

1. Added a deterministic parser for supported Indexxx site/model rows.
2. Added a bounded preview endpoint and review-and-save UI.
3. Reused existing alias creation and scan-queue behavior.
4. Validated parser/backend packages and frontend types.

## Risks and constraints

- Indexxx may change its page layout or copied text; unsupported formats must
  produce a clear preview error rather than incorrect mappings.
- Unsupported domains must never be assigned to a provider by guesswork.
- Automated requests to Indexxx are out of scope because its page fetch is
  access-controlled.

## Validation

Completed 2026-12-15:

- `go test ./services ./handlers -count=1` — passed.
- `go vet ./services ./handlers` — passed.
- Frontend `tsc --noEmit -p tsconfig.app.json` — passed.
- `git diff --check` — passed.
- ESLint could not run: installed ESLint 9 requires an `eslint.config.*` file,
  which is not present in the frontend project.
- Manual UI verification against a running server/database remains outstanding.
