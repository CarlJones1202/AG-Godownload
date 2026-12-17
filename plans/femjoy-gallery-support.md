# FemJoy gallery support

Status: Completed — photoset search, metadata, and preview thumbnails (2026-12-17)

## Problem and intended outcome

FemJoy uses public model-page photoset links and gallery-detail metadata with
the existing person-provider alias, missing-gallery, and metadata contracts.
Current model pages expose photosets as `/post/<id>` cards under the
`#photosets` section; video cards use the same route shape in a separate
section and must not be included. Gated pages and off-host redirects are
rejected explicitly.

## Scope and non-goals

- Integrate public model-page gallery links and gallery-detail metadata.
- Restrict requests to HTTPS FemJoy hosts and limit response sizes.
- Preserve existing provider contracts and synthetic parser tests.
- Use only public pages or documented public endpoints; do not bypass login,
  age gates, anti-bot controls, or restrictions. Use listed preview thumbnails
  for result cards, but do not fetch full-size gallery media.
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

1. Ported FemJoy gallery/model HTML parsing concepts into the existing provider
   metadata service.
2. Added strict HTTPS host, redirect, response-size, and age-gate guards.
3. Added FemJoy missing-gallery search, gallery metadata dispatch, and Indexxx
   alias import support.
4. Added synthetic parser and guard tests.
5. Documentation updated to keep gated workflows disabled.
6. Added FemJoy to the person alias and missing-gallery dropdown lists.
7. Routed FemJoy fetches through the existing `GetHTTPClient` WireGuard policy.
8. Updated model-page parsing for `/post/<id>` photoset cards, excluding video
   cards and extracting the displayed title and release date.
9. Extracted public card previews from the FemJoy CDN and supplied them in both
   thumbnail fields for immediate display and existing scan-thumbnail caching.

## Risks and constraints

- Site routes and page markup may change; fail explicitly if required metadata
  or results are absent.
- FemJoy CDN preview URLs may be temporary; rely on the existing local scan
  thumbnail cache for persisted scan results.
- Do not infer access permission from a URL being technically reachable.
- The homepage currently presents an explicit adult-entry confirmation. Its
  robots file permits crawling, but that does not remove the entry restriction.
- Preserve existing gallery metadata and person-scan contracts.

## Evaluation and validation

On 2026-12-17, FemJoy public-page parsing was integrated behind strict host
and age-gate checks. Gated pages and off-host redirects fail explicitly.
Synthetic parser tests cover metadata, current photoset markup, and video
exclusion, thumbnail extraction, and CDN host restrictions.

Validation:
- `C:\Program Files\Go\bin\go.exe test ./services` passed.
- A live `mila k` search through the configured WireGuard client returned 10
  public photosets with titles, dates, and `/post/<id>` URLs; video results
  were excluded. No full-size gallery media was fetched.
