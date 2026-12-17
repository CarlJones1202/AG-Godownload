# Favorites Consensus Ranking

**Status:** Completed (2026-12-17)

## Problem & Intended Outcome

Favorites recommendations can include images that resemble only one seed. Make
their visual and palette scores reflect common ground across the seed set.

## Scope

- Replace max-per-seed vector scoring with a consensus score combining the seed
  centroid and centrality-weighted mean similarity to all seeds.
- Score candidate palettes against each seed palette, weighted by seed
  centrality, rather than against a deduplicated union.
- Add synthetic regression tests and document the multi-seed scoring.

## Non-goals

- Do not change favorites mode into separate interest-cluster recommendations.
- Do not alter stored embeddings, call external services, or add model
  dependencies.

## Acceptance Criteria

1. A candidate matching only one seed ranks below one matching the consensus.
2. Single-seed recommendations retain their existing vector and palette
   similarity semantics.
3. Multiple-seed color scores reflect colors shared across seeds.

## Implementation Steps

1. Update vector consensus scoring and add focused tests.
2. Aggregate palette similarity per seed and test shared-color behavior.
3. Update documentation and validate targeted Go tests.

## Risks & Constraints

- Ranking is intentionally more conservative for diverse seed sets.
- There is no labeled relevance dataset; validate with synthetic cases and
  existing recommendation feedback.

## Validation

Completed 2026-12-17.

- `go test ./services` passed.
- `git diff --check` passed.
