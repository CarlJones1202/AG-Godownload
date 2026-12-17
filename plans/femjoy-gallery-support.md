# FemJoy gallery support

Status: Blocked — no non-gated public workflow verified (2026-12-17)

## Problem and intended outcome

FemJoy is not currently enabled for person-provider aliases because the
publicly accessible paths for finding a model's galleries and reading gallery
metadata have not been verified. Establish a supported, bounded workflow so a
person's FemJoy alias can be searched and public gallery metadata can be saved.

## Scope and non-goals

- Verify public, permitted model-search and gallery-detail metadata paths.
- If both paths are available, integrate FemJoy with existing missing-gallery
  scans, metadata scraping, and provider-alias workflows.
- Use only public pages or documented public endpoints; do not bypass login,
  age gates, anti-bot controls, or restrictions, and do not fetch gallery media.
- If a compliant workflow cannot be established, leave FemJoy disabled and
  record what blocked support.

## Acceptance criteria

1. A FemJoy person alias can search public model galleries and return valid
   gallery URLs and available title, thumbnail, release date, and model name.
2. A returned public gallery URL can supply supported `GalleryMetadata` fields.
3. Requests are HTTPS, host-restricted, size-limited, and bounded; parser tests
   use synthetic fixtures and require no network.
4. FemJoy is offered for aliases only if both search and metadata support pass.

## Implementation steps

1. Inspected existing provider contracts and FemJoy's unauthenticated homepage,
   robots file, sitemap paths, and search route without confirming the adult
   entry prompt or requesting gated endpoints.
2. Left provider search, metadata scraping, and alias import disabled because
   no non-gated search-and-metadata workflow could be verified.
3. Documented the access limitation in the README.

## Risks and constraints

- Site routes and page markup may change; fail explicitly if required metadata
  or results are absent.
- Do not infer access permission from a URL being technically reachable.
- The homepage currently presents an explicit adult-entry confirmation. Its
  robots file permits crawling, but that does not remove the entry restriction.
- Preserve existing gallery metadata and person-scan contracts.

## Evaluation and validation

On 2026-12-17, the homepage displayed an adult-entry confirmation; the direct
search route returned the same entry screen, while `/sitemap.xml` and
`/sitemap_index.xml` returned 404. No requests were made beyond that gate.
The existing provider capability check and UI already leave FemJoy unavailable,
so no implementation or runtime tests were appropriate. README and this plan
were reviewed; code validation was not run.
