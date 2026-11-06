# Tenant isolation contract and regression coverage

A Move tenant is the enabled account resolved from the verified OIDC issuer and subject. Browser-supplied owner IDs, forwarded usernames and another account's resource UUID never authorize access. Internal workers carry the selected activity, recording, checksum and actual owner together. SQL scope belongs before pagination, not after loading a global page.

## Private and shared boundaries

| Surface | Allowed scope | Regression evidence |
| --- | --- | --- |
| Browser operations, including streaming transfers | All operations except liveness, readiness and version require a verified identity; disabled users are denied | internal/api/tenant_auth_test.go checks every registered OpenAPI operation and explicit-token precedence over forwarded credentials |
| Browser query cache | Application data and in-flight queries are cleared on identity transitions; a superseded transition cannot clear the next account's data | ui/lib/privateQueryCache.test.ts uses the real QueryClient |
| Activity detail, selection, original reference, route, map, analysis, segment groups and runs | Selected, non-deleted activity owned by the authenticated account | tests/integration/tenancy/activities_test.go exercises two populated accounts and forged recording selections |
| Activity edits, deletion, rebuild and reprocessing | Owner-authorized mutation or workflow reference | tenancy activity cases plus existing API, mutation workflow and workflow-client unit cases |
| Recordings and chart production | Owner and exact retained source/recording identity | tests/integration/tenancy/recordings_test.go checks source-hash collisions, full/sample/coordinate reads and chart writes |
| Originals and resumable archives | Owner-qualified object references and transfer IDs | internal/storage/bucket/tenancy_test.go; internal/uploads/resumable_test.go checks foreign HEAD/PATCH/DELETE/completion and subsequent owner completion; archive-status unit cases authorize retained originals before reading Temporal history |
| Manual upload receipts | Owner-qualified page, state update and activity link | tests/integration/tenancy/settings_uploads_test.go; existing upload-history cursor tests |
| External activity IDs | Provider identifier is qualified by Move owner | tests/integration/tenancy/provider_sources_test.go checks identical Strava activity IDs and owner-local deletion |
| Preferences and dated heart-rate settings | Authenticated owner, including identical effective dates | tenancy settings cases and existing profile tests |
| OIDC and Strava account bindings | Issuer plus subject; application plus Move account for provider connections | tests/integration/tenancy/strava_test.go; account callback unit cases separately cover browser proof |
| Fitness, map images and heatmaps | Saved outputs of the selected owner; deleting one account's contribution preserves the other | tests/integration/tenancy/projections_test.go checks populated accounts and forged worker references |
| Maintenance history and personal award repair | Owner-filtered pages of 25 | tenancy paging cases span two pages per account; ingestion pager unit cases distinguish owner and global repository methods |
| Segment catalog and Overall | Shared definitions/routes and saved global top ten; owner-private activity IDs and playback remain protected | tests/integration/tenancy/shared_segments_test.go checks both viewers, duplicate definition hashes, creator-only rename and comparison denial; Ent mutation tests separately reject destructive definition operations |
| Global matching and catalog finalization | Explicit global pagers preserve each source's actual owner | separate ListGlobalSegmentActivities and ListGlobalSegmentDefinitions activities; workflow tests carry references from multiple owners |
| Personal/global historical achievements | Immutable earned rows; summaries include all published awards for the selected source | tests/integration/segmentviews/tenant_publication_test.go exercises another tenant's finalizer running before personal publication, then all remaining publication stages and an unchanged retry |

Segment reads becoming shared must never broaden activity reads or mutation authorization. Current private matching/playback remains scoped to each uploader's own definitions. The global leaderboard is a distinct saved population, with one fastest valid effort per rider. Scheduled fitness owner discovery and the global segment catalog are intentionally cross-account internal operations.

## Publication ownership

Ordinary maintenance uses ActivityPage(owner, after) and DefinitionIDs(owner, after). Only the explicitly global segment activities use GlobalActivityPage(after) or GlobalDefinitionIDs(after). Map rebuilding, matching summaries, activity highlights and personal award repair retain their owner-specific pagers. Mixed-owner summary batches are rejected atomically; global publication groups affected references by actual owner.

For one selected recording, earned awards are immutable and append-only until scoped source invalidation. The saved result count identifies an incomplete activity summary when a personal or global award arrives later. Summary publication refreshes changed counts and retains completed unchanged outputs. The global publisher also resumes absent or incomplete summaries after releasing its definition lock. No extra ledger, generation counter or reconciliation workflow is introduced.

## Verification and rollout boundaries

Normal Go and TypeScript hooks cover mocked HTTP/Temporal boundaries and cache behavior. The committed test:integration task exercises real owner predicates, transactions and migrations against disposable RAM-backed PostgreSQL. Fixtures contain synthetic accounts and recordings, never private account data.

These tests establish application-level isolation for the named paths. Live OIDC/session switching, real gateway delivery, Temporal restart/replay acceptance, infrastructure RPC authorization, representative query plans and populated-data migration acceptance require their own runtime evidence. No production repair, reset or deployment is part of this change. Before rollout, settle active segment workflows that have the preceding activity schedule; do not silently replay them into a changed global pager schedule or add legacy DAG branches.

Segment immutability is an application contract enforced by repository entry points, immutable Ent fields and Ent mutation hooks. The tests exercise those supported paths, including repeated uploads with extra geometry and direct Ent mutation attempts. Direct administrative SQL is outside the application authorization boundary; production migrations define ordinary tables, keys, checks and indexes without custom trigger functions.
