# Public gallery provider support

Status: Completed (2026-12-15)

## Problem and intended outcome

Expand provider aliases only when the application can search that site for
missing galleries and scrape gallery metadata from individual public pages.
Use public, bounded requests and do not bypass authentication, age gates, or
access controls.

## Scope and non-goals

- Implement Zishy and EuroNudes where public search/catalog and metadata pages
  support the existing gallery workflow.
- Evaluate Watch4Beauty using its public sitemap, model pages, and update
  metadata pages; do not request the media/API paths its robots file disallows.
- Assess newly supplied candidates (Erotichna, Heal-Fit, iStripper,
  Instagram, and EmilyMonr) against the same public-gallery requirements.
- Review promising candidates from the latest Indexxx provider list for public
  performer search and gallery metadata; leave unverified providers disabled.
- Add providers to Indexxx mapping only after both search and metadata paths
  are implemented.
- Keep FemJoy and Flash in Public unsupported: a complete publicly accessible
  search-and-gallery-metadata workflow was not verified for either site.
- Do not add video-only sites or scrape member-only media.

## Acceptance criteria

1. Each enabled provider can search a performer alias and return gallery URLs,
   titles, dates, thumbnails, and model names where publicly accessible and
   permitted by the site.
2. Confirmed gallery pages return the metadata supported by the current
   `GalleryMetadata` contract.
3. Unsupported/unverified providers remain unavailable as aliases.
4. Parser tests cover representative public-page HTML without external network
   dependencies.

## Implementation steps

1. Validate public search/catalog and detail-page structure for candidates.
2. Implement search and metadata parsers for viable gallery sites.
3. Gate aliases using the same provider capability list.
4. Add focused parser tests and validate Go/frontend changes.

## Risks and constraints

- Site markup and public catalog behavior may change; parsers should fail
  explicitly when expected results are absent.
- Respect each site's published crawl guidance and avoid restricted APIs,
  login-only pages, or anti-bot circumvention.
- The current gallery metadata schema has no image-count field; preserve its
  contract rather than inventing unrelated schema changes.

## Current progress

Zishy uses its public album search and album detail pages. EuroNudes searches
the public alphabetical model catalog and returns photo sets from public model
overview pages; available set metadata is limited and does not include a
confirmed release date. Both providers are available for Indexxx alias import
and missing-gallery scans. Public URLs, redirects, and response size are
constrained to the provider host.

Watch4Beauty's public model sitemap and profile pages expose model-to-gallery
links. Individual public update pages expose title, date, photo count, and
description, while their actual galleries are member-locked. Its robots file
disallows `/api/`; any implementation must not request those paths or scrape
member-only media. Its metadata-only integration is implemented using its
public sitemap, model pages, and update pages. Requests are spaced by at least
one second to respect its published crawl delay. Thumbnails are intentionally
not fetched because their URLs use the disallowed `/api/` path.

Alsscan exposes performer search and gallery detail metadata through public
JSON endpoints under `/api/`, which its robots file does not disallow. Its
separate `/search/` route is disallowed and must not be used. The current
Indexxx alias, `Liz Ocean`, has public gallery results on the API. Alsscan is
implemented for missing-gallery scans and metadata scraping; movie results are
excluded, requests are bounded and host-restricted, and the app does not fetch
gallery media.

FemJoy and Flash in Public remain unavailable as aliases because a complete
search-and-gallery-metadata workflow was not established. Erotichna is
video-oriented and presents an adult-entry gate; Heal-Fit has public album
sitemaps but also presents an adult-entry gate, so neither is accessed past
that gate. iStripper is an interactive striptease product rather than a
photo-gallery catalog. Instagram has no suitable public gallery metadata
workflow, and EmilyMonr is currently not resolving. None of these candidates
are enabled.

From the latest list, the existing MetArt, MetArtX, SexArt, and VivThomas
aliases remain supported, and Alsscan is the additional confirmed gallery
provider. Publicly inspected video catalogs are not enabled for photo-gallery
scans. AnalVids disallows its `/search/` and `/api/` paths; Karups presents an
adult-entry gate and disallows its API/content paths; Fitting Room and Fit18
also present age-confirmation screens. FemJoy's model route and common
`sitemap.xml` endpoint were unavailable, and its public search URL returned no
search results. Other unverified entries remain unsupported.

Follow-up checks for Mary Rock found that JoyMii's sitemap lists a performer
profile and photoset URLs, but both the exact profile and a photoset URL
redirect to `/en/join`; no public metadata workflow was confirmed. Braless
Forever presents an age-confirmation screen, so it was not accessed past that
gate. PixAndVideo could not be resolved, and Ferr-Art timed out; both remain
unverified and unsupported.

## Validation

- Passed `go test ./services ./handlers -count=1`.
- Passed `go vet ./services ./handlers`.
- Passed frontend TypeScript check (`tsc --noEmit`).
- Passed `git diff --check`.
