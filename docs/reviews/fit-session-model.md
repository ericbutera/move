# Native FIT session model

The retained original and owner/hash parent identity remain unchanged. The common sample stage now saves explicit native session declarations with their sample/lap/event ownership. Typed rows and normalized checksums preserve native measurements, zero/missing values, source-order indexes and boundaries independently of parent summary enrichment. The existing recording stages, replacement ownership and enclosing finalizer remain in place.

The adapter currently creates one session row for one native FIT Session. Actual multisession input remains rejected until source partitioning, parent calculations and bounded session reads are implemented. This is the storage foundation for ING-23, not multisession or full-history acceptance.

## Native evidence

A read-only inspection of the owner-supplied Garmin Part3 original `250791451050.fit` found twelve Session messages, thirteen Lap messages, 5,890 Record messages and seventeen Event messages. The declared activity session count is twelve. The native decoder reported no CRC or field diagnostics.

Every session and lap carries the same end timestamp. Eleven session end times precede their starts; the first has equal start/end despite a positive fractional elapsed declaration. Session first-lap indexes/counts explicitly cover the thirteen laps, but those declarations do not establish ownership of every Record or Event when time bounds contradict each other. Session messages precede all lap and record messages, so emission-order chunking would also be wrong.

The original was not modified or committed. These findings do not authorize extending the existing equal-bound repair to reversed or overlapping bounds. The next slice must preserve this evidence and distinguish valid native multisession fixtures from this malformed-timing source.

## Verification scope

Small unit fixtures cover native session declarations, zero versus missing indexes, untimed observations, unchanged native bounds after parent repair, complete disjoint ownership and checksum sensitivity. Separate RAM-backed SQL fixtures cover typed session round trips, retries, replacement retention, deletion ownership and tamper rejection. The native Lumberjack fixture exercises all ordinary output stages and retains its 35,797 observations under one session. After draft publication, documentation and browser-contract hooks passed. The affected Go hook passed formatting, lint with zero issues and the full unit suite after correcting style and an empty synthetic FIT Record. The separate full integration suite passed against the committed PostgreSQL/PostGIS service on a 512 MiB RAM filesystem. This does not establish multisession import, private-history completion or new browser acceptance.
