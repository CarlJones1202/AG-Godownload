# Indexxx Live Discovery

Status: Completed
Completion date: 2026-12-17

## Problem
The provider-alias import currently requires users to copy website/model rows from
Indexxx manually. The app cannot discover aliases directly from an Indexxx model
profile.

## Intended outcome
Allow a person page to preview provider aliases by entering an Indexxx model name
or HTTPS profile URL, while retaining pasted-row import as a fallback.

## Scope
- Add bounded, host-validated fetching of Indexxx model pages.
- Parse model names, supported external links, and per-site set references.
- Convert parsed supported domains into existing provider-alias candidates.
- Add a preview API path that first accepts live model name/URL input and falls
  back to pasted rows.
- Update the Person page UI and README guidance.

## Non-goals
- Downloading media or gallery content from Indexxx.
- Scraping unsupported studio providers.
- Automatically saving aliases without user confirmation.
- Bypassing site access controls or authentication.

## Acceptance criteria
- Live HTTPS Indexxx URLs are the only allowed network targets.
- HTTP errors, redirects outside Indexxx, oversized responses, and invalid model
  pages return explicit API errors.
- Supported aliases parsed from live pages pass through the existing preview,
  selection, and save flow.
- Pasted-row import remains deterministic and usable.
- Focused service and handler tests cover live parsing and URL guardrails.

## Implementation steps
1. Add Indexxx discovery types and parser in the services package.
2. Use the existing configured HTTP client with a page-size and timeout limit.
3. Extend the preview endpoint to distinguish live input from copied rows.
4. Add live name/URL controls to the existing provider-alias panel.
5. Add focused tests and update documentation.

## Risks or constraints
- Indexxx HTML markup can vary, so parsing must remain defensive and fixture
  tested.
- External provider metadata is discovery only; existing provider support rules
  remain authoritative.
- Live requests increase server-side network activity and should be one bounded
  request per preview.

## Validation
- Go service tests for parsing and HTTP guardrails.
- Frontend typecheck/build.
- Validation performed: `go test ./services ./handlers` passed.
- Validation performed: `npm run build` passed with one existing-style bundle-size warning.
