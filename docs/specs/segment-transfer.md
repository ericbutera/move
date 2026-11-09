# Segment transfer

Administrators can export selected segments or all segments created by a chosen source user, and import selected or all entries with a chosen destination user recorded as their creator. The same `segment-collection` JSON file is accepted by Bike and Move.

Each entry contains `title`, `mode` (`xc` or `dh`), and ordered `points` with `latitude`, `longitude`, and nullable `elevation` in meters. An optional `key` identifies the source entry for selection; it never chooses a destination ID or owner. Files contain definitions only. Stars, activity links, efforts, achievements, provider credentials and user identity are not transferred.

Exports page through saved definitions, without a cap on the number of pages. The UI retains selection across numbered pages. Imports submit one selected entry at a time and display imported, skipped and failed totals. A failed entry does not stop later entries. Completed entries remain saved if the browser closes; importing the file again safely resumes by skipping duplicates.

The server validates the destination user and every route before saving. Routes require two distinct valid coordinates, finite optional elevations, a nonempty title of at most 255 characters and at most 100,000 points. Exact duplicates mean identical ordered latitude/longitude coordinates and mode among definitions created by the destination user, regardless of title or elevation. Reverse routes and different modes remain distinct. Duplicate imports preserve existing metadata. Owner serialization makes concurrent imports safe.

Imported definitions are globally available to every authenticated rider, just like uploaded or activity-created segments. The destination user is their creator, not a visibility boundary. Imported definitions use normal segment persistence and matching jobs. Repeating an import also retries scheduling for saved definitions when needed. No activity data or achievements are copied from another app. Administration endpoints require administrator authentication, including export and import.
