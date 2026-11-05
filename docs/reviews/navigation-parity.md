# Navigation and session boundary parity

Bike remains the reference for the DaisyUI navbar, Training and Account popovers, the compact mobile Menu, light/dark controls and page shells. Move keeps native popover dismissal and its existing generated API queries.

The desktop CSS hides only closed nested navigation panels, including their visibility and closing transition so they cannot paint over the page header. Mobile continues to display the grouped links within its open menu. Returning to desktop dismisses the mobile top-layer popover. Navigation links and theme selection use the same shared dismissal helper.

The Next.js request router redirects a protected page request without a forwarded access token before rendering starts. This avoids streaming a protected document and remounting its theme script during the redirect. Public pages, assets, API requests and service probes keep their existing routes. The root layout passes only session presence to the client; no token enters serialized UI props. Public pages skip the identity query without this hint, and a stale cached profile cannot make that state appear signed in. A forwarded token is not proof of authentication: Go continues verifying it, and the existing client boundary requires the resulting profile. Sign-out returns to Move's login page.

## Destination audit

| Bike destination | Move destination | Status |
| --- | --- | --- |
| Activities / | /activities | Existing list and activity detail; native detail acceptance remains part of ING-25. |
| Maps /maps | /heatmap | Existing heatmap; renderer/filter/replacement acceptance remains ING-20. |
| Training /segments | /segments | Existing grid, detail, comparison and race; builder and derived analytics remain ING-17. |
| Training /fitness | /fitness | Existing fitness view; full rendered page comparison remains open. |
| Account | /account | Existing settings and integration view; Move-owned capabilities remain authoritative. |
| /xc and /dh | Missing | Bike ride-focus pages still need their producer/read/UI scope compared. |
| /segments/progress and /segments/analysis | Missing | Bike progress and analysis pages remain part of the outstanding segment analytics audit. |
| /training/reports | Missing | Reports remain an outstanding Bike destination; no placeholder link is added. |

Leaderboards and awards remain embedded in activity/segment screens. The navigation audit does not claim the missing Bike destinations are complete or add dead links to them.

## Verification

Small unit cases cover the request-router redirect and exclusions, disabled identity lookup without a session, stale-profile suppression, API verification failure, popover dismissal and viewport listener cleanup. Identity queries and browser globals are mocked; no unit test connects to a database. The normal TypeScript and documentation prek hooks own static and unit verification.

Native Docker browser acceptance on 2026-11-05 used the committed pinned Playwright image, local OIDC sign-in and the existing Compose API/database. No API, tile or image response was mocked. The browser used the auth-proxy origin on port 3001.

- Initial activity, segment and race URLs without a session redirect to Move's login page without an identity request or React script warning.
- At 1440 by 1000, closed desktop panels stay hidden after page navigation; Training/Account switching, Escape, outside clicks and link dismissal work.
- Activities, Maps, Segments, Fitness and Account remain reachable. The native Lumberjack detail displays its map, saved signals and lap; the native FMR comparison displays three saved City Climbing efforts and opens the fullscreen race without the main navbar.
- At 390 by 844, the grouped Menu remains usable in dark mode. Theme changes and links dismiss it, and returning to desktop closes its top-layer overlay. Both viewports have no page overflow. The mobile screenshot waits for the native opening transition to settle.
- Sign-out returns to Move's login page; reopening a protected page redirects safely. The final browser run reported zero console warnings, console errors or page errors.

This closes navigation interaction acceptance for the existing destinations. It does not close the five missing Bike destinations above, the complete activity-detail parity review, full private-history acceptance, or the separate map/heatmap failure and replacement cases. Existing saved data was read; this slice did not rerun ingestion or claim new DAG coverage.

## Fitness page composition

Fitness uses the same bounded page content and responsive gutters as Bike. Its heading, joined date controls, saved summary, and two bordered plots share one card. Activities, activity detail and the segment list reuse the same page-content component. Existing saved fitness reads, rebuild behavior and range semantics remain authoritative. The training-profile classifications and five missing destinations above remain separate gaps.

Native Docker browser acceptance against the full Strava history verified the revised Fitness card at 1440 by 1000 and 390 by 844 in both themes. Desktop content measured 1088 pixels with a 176-pixel left gutter; mobile content measured 358 pixels with 16-pixel gutters. Both plots fit their parents, date selection and series toggles worked, and the run produced no browser diagnostics or horizontal overflow. This establishes layout and saved-read behavior, not the remaining Bike training classifications.
