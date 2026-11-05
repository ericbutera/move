# Fitness and freshness

Move turns saved cycling activities into an estimated training-load history, then saves three daily model values: **fitness**, **fatigue** and **form**. The daily Temporal schedule keeps those values moving forward even when no activity is uploaded.

This document describes the repository implementation. It does not establish that the migrations, workers, schedules or historical backfill have been deployed. Every worked example below is synthetic; none is a user's activity history. Tables round to two decimals and JSON examples to six decimals for readability. Calculations use the full stored floating-point values; the UI normally displays one decimal.

## What the values mean

| Value | Meaning in this model | Response to a day of training or rest |
| --- | --- | --- |
| Training load | Estimated amount of cycling work assigned to one UTC day | Sum of that day's eligible saved activity loads |
| Fitness | Slowly changing weighted history of daily load | Moves 1/42 of the distance toward today's load |
| Fatigue | More quickly changing weighted history of daily load | Moves 1/7 of the distance toward today's load |
| Form / freshness | Today's fitness minus today's fatigue | Positive when the fatigue value is below the fitness value; negative when it is above |

The values are dimensionless model points. They are not heart-rate readings, calories, measured physiological fitness or a validated race-readiness score. For example, form can become positive during a long rest while the fitness value is also falling.

The 42- and 7-day parameters describe smoothing. They are **not sliding windows** that discard a ride after exactly 42 or 7 days. Older loads lose weight gradually.

## From an activity to its load

[EstimateWithZones](../../internal/fitness/model.go) consumes the selected saved activity summary and completed zone durations. Source decoding and summary publication have already happened. This calculation does not reopen the original file or integrate its full sensor samples.

Only supported cycling sports contribute, including trainer and virtual rides. Unknown and non-cycling sports, a missing recorded start, or no positive finite moving/timer/elapsed duration produce no load fact. Prefer positive moving duration, then native timer duration, then elapsed duration. Assisted cycling currently follows the same cycling population.

```text
hours = selected_duration_seconds / 3600
activity_load = hours × 100 × intensity_ratio²
```

The intensity ratio and saved method are:

| Available saved heart-rate measurements | Intensity ratio | Saved method |
| --- | --- | --- |
| Completed configured zones with positive classified time | sum(zone_seconds × zone_intensity) / sum(zone_seconds) | heart-rate-zones |
| Positive average and maximum | clamp(average / maximum, 0.35, 1.0) | heart-rate-ratio |
| Positive average, no positive maximum | clamp(average / 190, 0.35, 1.0) | heart-rate-default-maximum |
| No positive average | 0.6 | duration-assumption |

Here, **maximum is the recorded maximum for that activity**, not an athlete-configured maximum. The 190 BPM denominator is a fixed fallback. Configured zones take precedence using Bike's five intensity coefficients (0.55, 0.65, 0.75, 0.85 and 0.95). Their exact duration-weighted mean is squared in the load formula. The saved zone producer retains the dated applied ceilings; profile edits affect completed history only after explicit analysis rebuilding. Each native cycling session uses its own saved distribution and duration; other sports cannot contribute intensity or time. Missing or unusable distributions retain the summary-HR fallback. A pending configured-zone producer cannot silently become a fallback load. This implementation does not calculate FTP or power-based TSS.

Missing source heart rate remains null. A duration assumption creates a labeled load estimate, not a fabricated sensor reading. A one-hour activity with no usable average heart rate contributes 36 points under the current policy: 1 × 100 × 0.6².

### Example A: one recorded ride

Assume a synthetic eligible ride has these saved fields:

```json
{
  "sport": "ride",
  "started_at": "2026-11-01T14:00:00Z",
  "metrics": {
    "moving_seconds": 3600,
    "elapsed_seconds": 4000,
    "average_heart_rate_bpm": 150,
    "max_heart_rate_bpm": 200
  }
}
```

Moving time wins over elapsed time, so:

```text
hours = 3600 / 3600 = 1
intensity_ratio = 150 / 200 = 0.75
activity_load = 1 × 100 × 0.75² = 56.25
method = heart-rate-ratio
```

The activity belongs to 2026-11-01 because its start is on that UTC day. A ride crossing midnight is currently assigned wholly to its start day; this implementation does not divide its load between days.

Multiple rides on the same day add together. For example, this 56.25-point ride plus a separate half-hour duration-assumption ride worth 18 points would yield 74.25 daily points. That extra ride is not included in the three-day example below.

## From daily load to fitness, fatigue and form

[Advance](../../internal/fitness/model.go) processes calendar days in order. Let L be today's summed load, F yesterday's fitness and A yesterday's fatigue:

```text
fitness_today = F + (L − F) / 42
              = (41/42) × F + (1/42) × L

fatigue_today = A + (L − A) / 7
              = (6/7) × A + (1/7) × L

form_today = fitness_today − fatigue_today
```

Form uses the resulting values for the same day. It does not use yesterday's form or a separate smoothing calculation.

Use the latest saved daily row before the range being rebuilt as its starting state. Normal publication produces consecutive daily rows. With no preceding saved row, start both values at zero. Loading a shorter UI date range does not reset that state. A new account with only a few imported rides starts with little history; the model does not infer fitness accumulated before those imports.

Applying Example A from a zero starting state, followed by two zero-load days:

| UTC day    |  Load | Activity count | Fitness | Fatigue |  Form |
| ---------- | ----: | -------------: | ------: | ------: | ----: |
| 2026-11-01 | 56.25 |              1 |    1.34 |    8.04 | -6.70 |
| 2026-11-02 |  0.00 |              0 |    1.31 |    6.89 | -5.58 |
| 2026-11-03 |  0.00 |              0 |    1.28 |    5.90 | -4.63 |

For the first day, fitness is 56.25/42 and fatigue is 56.25/7. The faster fatigue response explains why the first ride makes form negative.

## What decay looks like

On a day with no eligible saved load, L = 0:

```text
fitness_today = fitness_yesterday × 41/42
fatigue_today = fatigue_yesterday × 6/7
```

Fitness therefore falls by about **2.38% of its remaining value per rest day**. Fatigue falls by about **14.29% of its remaining value per rest day**. The absolute reduction gets smaller as the values fall; it is not a fixed number of points subtracted each day.

After n consecutive zero-load days:

```text
fitness_after_n_days = starting_fitness × (41/42)^n
fatigue_after_n_days = starting_fatigue × (6/7)^n
```

The mathematical half-life is about 28.8 zero-load days for fitness and 4.5 for fatigue. These describe this recurrence, not a claim about a particular rider's biology.

### Example B: an existing history followed by rest

This is a separate synthetic example. Start from an already saved fitness value of 20 and fatigue of 30, giving form -10. Assume no additional loads:

| Consecutive zero-load days | Fitness | Fatigue |   Form |
| -------------------------- | ------: | ------: | -----: |
| 0: starting row            |   20.00 |   30.00 | -10.00 |
| 1                          |   19.52 |   25.71 |  -6.19 |
| 3                          |   18.61 |   18.89 |  -0.29 |
| 4                          |   18.16 |   16.19 |   1.97 |
| 7                          |   16.90 |   10.20 |   6.70 |
| 14                         |   14.27 |    3.47 |  10.81 |
| 28                         |   10.19 |    0.40 |   9.79 |
| 42                         |    7.27 |    0.05 |   7.22 |

Fatigue falls faster, so form becomes positive after four days in this example. Continued rest also lowers fitness; increasing freshness does not mean fitness is increasing. Eventually both values and their difference approach zero.

A zero-load day means the model currently has no eligible load fact for that day. It does not prove the rider did no exercise. Unimported, unsupported, failed or unprocessed activities can leave history incomplete.

## What the schedule actually runs

The independent scheduler package creates or reuses one native Temporal schedule at ingestion-worker startup. It is not passed into activity services and no import or rebuild creates schedules. The schedule starts one daily parent for every tracked fitness history.

| Setting | Current implementation |
| --- | --- |
| Schedule identity | fitness-daily |
| Cron expression | 5 0 * * * |
| Timezone | UTC |
| Workflow started | fitness.daily |
| Workflow input | Initial owner cursor and failed-owner count; no per-user schedule |
| Worker task queue | activity-ingestion |
| Scheduled overlap | Skip a scheduled run if its previous scheduled run is still active |

00:05 UTC is not Detroit midnight. For example, 00:05 UTC on November 4, 2026 is 7:05 p.m. in Detroit on November 3. The model's day boundaries remain UTC regardless of the viewer's timezone.

The [scheduler](../../internal/scheduler/fitness.go) starts [DailyFitness](../../workers/fitness/workflows/daily.go). Its separate ListFitnessOwners Activity reads pages of 25 tracked owners, ordered by UUID. The parent awaits one fitness.update child per owner, then uses Continue-As-New at page boundaries. A failed owner is counted while remaining owners still run; the parent ultimately reports a failure if any owner failed. Scheduled overlap is skipped. This is a bounded sequential fan-out, without per-owner schedules or a debouncer.

Each [FitnessUpdate](../../workers/fitness/workflows/update.go) child pages eligible missing or stale load facts through ListPendingActivityLoads, then calls CreateActivityLoad for each reference. It reads selected saved summaries, never source files. This repairs a load step that failed earlier or has not yet run. Unchanged facts are not recalculated. It then calls the separately registered [PublishFitnessDays](../../workers/fitness/activities.go) Activity **once for the owner**, which runs [Publish](../../internal/storage/fitness/repository.go):

1. Capture the execution's current UTC day as the end day.
2. Lock that owner's fitness-state row for the publication transaction.
3. Choose the start day: dirty_from if historical input changed; otherwise the day after through_day; otherwise today for an owner with no state.
4. Read the preceding saved daily row as the seed, or use zero if there is none.
5. Sum saved, current-selection activity-load facts by day across the affected range.
6. Run the recurrence once for every calendar day in that range, using zero load when no facts are present.
7. Atomically replace the affected daily rows, set through_day to the end day, and clear dirty_from and the previous error.

The workflow then calls the separate RecordFitnessRebuildFailure Activity to retain or clear the bounded failure message. A failed publication transaction leaves its previously committed rows intact. Activity retries are limited to three attempts with a five-minute start-to-close limit per attempt; Temporal retains workflow failure for inspection. The error-recording Activity can itself fail, so Temporal status remains the authoritative execution outcome.

```mermaid
flowchart TD
    SUMMARY["Selected saved activity summary"] --> LOAD["CreateActivityLoad"]
    LOAD --> FACTS[("activity_loads")]
    SCHEDULE["One Temporal schedule: 00:05 UTC daily"] --> PARENT["fitness.daily: page tracked owners"]
    PARENT --> WORKFLOW["One fitness.update child per owner"]
    WORKFLOW --> REPAIR["ListPendingActivityLoads then CreateActivityLoad"]
    REPAIR --> FACTS
    WORKFLOW --> PUBLISH["PublishFitnessDays once per owner"]
    FACTS --> PUBLISH
    SEED[("Previous saved daily row")] --> PUBLISH
    PUBLISH --> DAILY[("fitness_daily and fitness_state")]
    DAILY --> READ["GET /fitness: saved rows only"]
    READ --> PAGE["Fitness & Freshness screen"]
```

The scheduled path does not reread activity files or run a full historical import. It repairs eligible missing facts from saved summaries and rolls forward the saved daily history. If several days were missed, the next successful publication walks every missing day in one execution; the formula depends on calendar days, not how many times the job ran.

### Current-day values and repeated runs

At 00:05 UTC, the job includes the UTC day that has just begun. That day's row will usually have zero load until an activity fact arrives. It is a **provisional current-day value**, not a promise that the rider will rest all day. through_day means a row has been materialized through that date; it does not mean every possible activity has arrived.

A subsequent individual import saves its load fact, marks the affected date dirty and requests one fitness.update after its load and matching outcomes settle. The calculation is rebuilt from the preceding saved day. It does not apply another day's decay to the already calculated current-day value.

For example, if the saved November 2 state is fitness 20/fatigue 30:

- The first November 3 publication with zero load writes fitness 19.52/fatigue 25.71.
- Repeating that publication without changed input leaves those values unchanged.
- If a 56.25-point ride arrives for November 3, rebuilding from the November 2 seed writes fitness 20.86/fatigue 33.75/form -12.89.

The ordinary update repairs eligible missing facts. Use an explicit fitness rebuild when every saved load needs recalculation, for example after a load-model change. Neither path reparses native files.

## Triggers and separate responsibilities

| Trigger | Work performed |
| --- | --- |
| One new individual activity | The shared activity.import saves source outputs and awaits load/matching facts. The enclosing manual/live operation durably starts import.finalize; fitness.update and segment publication run independently. Optional presentation work does not delay them |
| One bulk/archive import | Each entry uses the same activity.import, saving facts without publishing history. The outer upload.bulk or strava.backfill parent requests one import.finalize after all continued pages, including partial failure. Cancellation and archive preparation failure skip it |
| Analysis rebuild or native reprocessing | Refresh that activity's facts, then finalize owner history once for the explicit operation |
| Sport edit or deletion | Transactionally remove the old load and mark history dirty. Sport edits also request analysis rebuilding and finalization; provider deletion finalizes, while the API deletion path still depends on the daily parent or explicit fitness rebuild. Durable API mutation handoff remains an open repair item |
| Daily schedule | One fitness.daily parent visits tracked owners, each with one fitness.update child |
| POST /fitness/rebuild | fitness.rebuild pages all selected references, recalculates facts and publishes history once at the end |

Aggregate publication belongs to the enclosing operation, as specified in the [ingestion contract](activity-ingestion.md). Per-file archive/backfill analysis, segment matching and chart generation do not fan out into history rebuilds. A retry may repeat a transactional Activity, but unchanged load writes are no-ops and publication is idempotent. A daily run racing a new ride may cause two intentional update executions; they serialize publication on the owner's saved state and cannot apply decay twice. There is no debounce timer or generic coordinator.

Each capability has its own registered Activity entry:

| Activity | Responsibility |
| --- | --- |
| CreateActivityLoad / activity.create-load | Read completed zone facts and calculate one exact selected summary's estimated load, skipping an unchanged fact |
| ListFitnessOwners / fitness.list-owners | Read one ordered page of tracked fitness owners |
| ListPendingActivityLoads / fitness.list-pending-loads | Read one page of eligible selections missing a current load fact |
| ListFitnessActivities / fitness.list-activities | Read one page of selected references for explicit full recalculation |
| PublishFitnessDays / fitness.publish-days | Calculate and save the affected daily history from saved facts and the preceding seed |
| RecordFitnessRebuildFailure / fitness.record-rebuild-failure | Save or clear a bounded history failure message |
| RecordFitnessFailure / activity.record-fitness-failure | Save or clear the selected activity's fitness-analysis failure message |

Fitness DAGs live under workers/fitness/workflows, their runtime Activities under workers/fitness, and native recurring schedule ownership under internal/scheduler. API workflow requests use internal/workflowclient, which creates no schedules. Activity read services have no workflow dependency. Source and segment DAGs remain in ingestion; neither absorbs daily owner scans or daily calculations.

The explicit rebuild and missing-fact update both use pages of 25 references with Continue-As-New. Publication occurs only after their final page. A saved activity remains available if optional fitness analysis fails, and segment analysis is still attempted after a failed fitness update. Archive cleanup and source outcomes remain independent of optional fitness failure. Existing accounts establish tracked state through source publication or explicit fitness rebuilding; opening GET /fitness does not create schedules or enqueue work.

## What the saved data looks like

The [fitness migration](../../internal/migration/migrations/202611030009_fitness.sql) defines three typed tables, mapped by Ent schemas. A [follow-up migration](../../internal/migration/migrations/202611030010_fitness_daily_identity.sql) gives daily rows an internal UUID for Ent while retaining the unique owner/day key and existing data. Ordinary reads, row locks, invalidation and writes use Ent. Go chooses date boundaries and aggregates loads. Daily rows are inserted in bounded batches of 500 inside the publication transaction. There is no saved whole-history JSON blob.

### One activity_loads row per activity

The fact for Example A could look like this. Identifiers and checksum are synthetic:

```json
{
  "activity_id": "00000000-0000-4000-8000-000000000101",
  "user_pid": "00000000-0000-4000-8000-000000000001",
  "recording_id": "00000000-0000-4000-8000-000000000201",
  "recording_sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "day": "2026-11-01",
  "training_load": 56.25,
  "method": "heart-rate-ratio"
}
```

The activity ID is the upsert key. The owner and recording/checksum identify the exact saved selection used. Updating a fact replaces that activity's contribution rather than adding another copy of it.

### One fitness_daily row per owner and day

The three-day table in Example A represents real rows, including both zero-load days. Each row stores:

| Field | Meaning |
| --- | --- |
| user_pid, day | Composite owner/day identity |
| training_load | Sum of the day's eligible activity-load values |
| activity_count | Number of contributing load facts |
| estimated_count | Number of those facts whose method is duration-assumption |
| fitness, fatigue, form | Full-precision outputs of the daily recurrence |

All activity loads are estimates. Despite its broad name, estimated_count currently counts only the missing-average-heart-rate fallback; it does not count every model estimate or the heart-rate-default-maximum method.

### One fitness_state row per owner

After Example A has been published through November 3:

```json
{
  "user_pid": "00000000-0000-4000-8000-000000000001",
  "dirty_from": null,
  "through_day": "2026-11-03",
  "last_error": null
}
```

If a late activity for November 1 arrives, dirty_from becomes 2026-11-01. The next publication recalculates November 1 through today, because changing a historical load changes every following day's weighted values. A later mutation cannot move the dirty boundary forward past an earlier outstanding change.

The state row controls this concrete fitness publication. It is not a general-purpose workflow ledger.

### Saved browser API response

GET `/api/fitness?start_date=2026-11-01&end_date=2026-11-03` for the Example A owner returns this shape:

```json
{
  "points": [
    {
      "date": "2026-11-01",
      "training_load": 56.25,
      "activity_count": 1,
      "estimated_count": 0,
      "fitness": 1.339286,
      "fatigue": 8.035714,
      "form": -6.696429
    },
    {
      "date": "2026-11-02",
      "training_load": 0,
      "activity_count": 0,
      "estimated_count": 0,
      "fitness": 1.307398,
      "fatigue": 6.887755,
      "form": -5.580357
    },
    {
      "date": "2026-11-03",
      "training_load": 0,
      "activity_count": 0,
      "estimated_count": 0,
      "fitness": 1.276269,
      "fatigue": 5.90379,
      "form": -4.627521
    }
  ],
  "pending": false,
  "through_day": "2026-11-03",
  "fitness_window_days": 42,
  "fatigue_window_days": 7
}
```

last_error is omitted when there is no recorded failure. through_day can be null before the first publication. pending reports a dirty history, missing saved-through date on an existing state row, or history that has not reached the requested end day. A new account without history returns an empty points array; it does not fabricate earlier fitness.

[History](../../internal/storage/fitness/history.go) authorizes and reads the owner's saved state and daily rows. It does not derive rest days, parse files or enqueue repair. The default request range is six months and a request is bounded to at most ten calendar years. The UI date range affects returned rows, not how the underlying recurrence was seeded.

## Changes, deletion and recovery

New source publication, sport changes, recording replacement and deletion invalidate affected history. Old load removal and dirty marking commit with the source mutation. CreateActivityLoad verifies the current selected, undeleted activity and checksum before saving a replacement fact. Late work cannot restore a deleted or superseded contribution.

Daily publication locks only the owner's fitness-state row and writes its suffix transactionally. Concurrent publications serialize on that concrete aggregate; source parsing is not wrapped in a user-wide workflow lock. Readers take a shared lock on an existing saved state row before reading daily rows, coordinating with publishers that lock that same row.

Historical replay preserves user edits and explicitly rebuilds affected outputs. Reprocessing an original is separate from rebuilding load facts from an already saved summary. GET performs neither operation. The schedule is not a substitute for importing supported history or reprocessing changed native measurements. Missing eligible load creation is retried by the next ordinary update.

The UI exposes pending history and recorded failures and refreshes saved reads once a minute. Deferred edits may remain pending until the next daily update. Rebuild history requests the explicit backfill. A successful worker calculation, a deployed schedule and recovered production history are different claims and require their own evidence.

## Current limits and verification

Current model decisions are fixed 42/7 smoothing, UTC start-day attribution, saved configured-zone or summary-heart-rate intensity and labeled missing-heart-rate fallback. Power-based load, athlete-local day boundaries, splitting midnight-crossing activities and calibrated readiness interpretations remain separate capabilities. Complete imported history is needed for a meaningful long-term comparison; the model cannot reconstruct unsupported or absent activities.

Unit fixtures cover exact load estimates, missing inputs, cycling populations, date boundaries, rest-day decay, checkpoint continuation and workflow ordering. API fixtures cover authenticated owner propagation and saved response data. Optional RAM-backed repository cases cover actual selected-source writes, invalidation, deletion and owner isolation. Schedule tests use the Temporal client mock.

The worked examples in this specification explain the current formulas. They are not a production query, physiological validation, live schedule execution or historical acceptance report. Use the normal Docker prek entry point for changes; rollout and backfill still require their own authorization and runtime verification.

## Saved activity relative effort

Activity list/detail read the existing selected activity load as relative_effort and expose its saved method. The detail summary displays the points rounded to a whole number, following Bike, with the estimation method available beside the label. Missing publication stays absent rather than becoming zero or triggering a calculation. Reads batch only the requested activity IDs and require the same owner, recording ID and checksum as the displayed summary. Existing load invalidation owns replacement, sport edits and deletion; this read introduces no producer, history update or source repair.

Move now uses Bike's zone-weighted intensity with saved dated thresholds and separate native-session distributions. It additionally prefers native timer duration to elapsed duration when moving time is absent, avoiding pause inflation. Source and workflow fixtures for these changes are written but unexecuted at the user's request; native numerical acceptance remains outstanding.
