# Image Similarity Quality

**Status:** Completed (2026-12-17)

## Problem & Intended Outcome

Similarity results are useful but often rank weak matches too highly. Improve
top-result relevance while retaining useful visual and tag-based signals and
some result diversity.

## Scope

- Normalize tag overlap to a bounded, comparable score.
- Make palette similarity account for both missing and extra colors.
- Tune the default relevance/diversity balance without removing its override.
- Add focused ranking tests and update similarity documentation.

## Non-goals

- Do not add hosted inference, a new model, data migrations, or destructive
  embedding changes.
- Do not change recommendation endpoints or UI behavior.

## Acceptance Criteria

1. Tag, palette, and embedding component scores are bounded to `[0,1]`.
2. A strong match is not displaced by an unrelated result solely due to the
   default diversity penalty.
3. Palette scoring rewards matching palettes and penalizes asymmetric mismatch.
4. Existing configuration overrides continue to work.

## Implementation Steps

1. Correct and test tag and palette score normalization.
2. Adjust and test default MMR relevance/diversity balance.
3. Update `docs/CONTENT_SIMILARITY.md` and validate targeted Go tests.

## Risks & Constraints

- Ranking changes affect all recommendation modes; tests use synthetic inputs
  because no labeled relevance dataset is available.
- Existing persisted embeddings and metadata must remain untouched.

## Validation

Completed 2026-12-17.

- `go test ./services ./config` passed.
- `git diff --check` passed.
