# Single-Image Visual Similarity

**Status:** Completed (2026-12-17)

## Problem & Intended Outcome

Single-image recommendations can match a subject or tags without looking
visually similar to the seed. Strengthen appearance matching while preserving
same-gallery exclusion.

## Scope

- Blend SigLIP similarity with the existing stored low-level visual descriptors
  for single-seed recommendations.
- Preserve semantic similarity as the larger share of the embedding component
  and fall back cleanly when descriptors are unavailable.
- Add focused score tests and document the behavior.

## Non-goals

- Do not change multi-seed/favorites behavior, gallery exclusion, or stored
  embeddings.
- Do not add a new model or external inference service.

## Acceptance Criteria

1. Single-image ranking rewards candidates with matching visual descriptors.
2. The single-image path uses existing data and requires no re-embedding.
3. Missing visual descriptors fall back to semantic similarity.

## Implementation Steps

1. Load and normalize stored low-level descriptors for the seed and candidates.
2. Blend visual and semantic similarity for single-image queries only.
3. Add focused tests, update documentation, and run targeted Go tests.

## Risks & Constraints

- Low-level descriptors capture color, layout, aspect, and edge statistics, not
  object identity; semantic similarity remains the majority signal.
- No labeled visual-relevance dataset is available.

## Validation

Completed 2026-12-17.

- `go test ./services` passed.
- `git diff --check` passed.
