# Native FIT session model

The retained original and owner/hash parent identity remain unchanged. The common sample stage now saves explicit native session declarations with their sample/lap/event ownership. Typed rows and normalized checksums preserve native measurements, zero/missing values, source-order indexes and boundaries independently of parent summary enrichment. The existing recording stages, replacement ownership and enclosing finalizer remain in place.

The adapter currently creates one session row for one native FIT Session. Actual multisession input remains rejected until source partitioning, parent calculations and bounded session reads are implemented. This is the storage foundation for ING-23, not multisession or full-history acceptance.

## Native evidence

A read-only inspection of the owner-supplied Garmin Part3 original `250791451050.fit` found twelve Session messages, thirteen Lap messages, 5,890 Record messages and seventeen Event messages. The declared activity session count is twelve. The native decoder reported no CRC or field diagnostics.

Every session and lap carries the same summary Timestamp, and Session messages precede laps and records. This is summary-first ordering. The prior interpretation of those timestamps as contradictory ends was wrong: [Garmin specifies](https://forums.garmin.com/developer/fit-sdk/b/news-announcements/posts/important-fit-activity-file-message-change) StartTime plus TotalElapsedTime for the represented interval, independently of message-write Timestamp. Session first-lap indexes/counts explicitly cover the thirteen laps. Multiple-session observation ownership still requires validation against the declared intervals.

The original was not modified or committed. The shared FIT interval correction applies to both ordering schemes and retains native Timestamp as separate evidence. The next slice must finish multisession ownership and parent calculations; this file is not classified as malformed merely because its summary timestamps precede later session starts.

## Verification scope

Small unit fixtures cover native session declarations, zero versus missing indexes, untimed observations, retained native declarations beside parent timing, complete disjoint ownership and checksum sensitivity. Separate RAM-backed SQL fixtures cover typed session round trips, retries, replacement retention, deletion ownership and tamper rejection. The native Lumberjack fixture exercises all ordinary output stages and retains its 35,797 observations under one session. After draft publication, documentation and browser-contract hooks passed. The affected Go hook passed formatting, lint with zero issues and the full unit suite after correcting style and an empty synthetic FIT Record. The separate full integration suite passed against the committed PostgreSQL/PostGIS service on a 512 MiB RAM filesystem. This does not establish multisession import, private-history completion or new browser acceptance.
