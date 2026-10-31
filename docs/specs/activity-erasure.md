# Activity erasure (planned)

- An owner can permanently delete a specific activity and all data retained about it. Another owner's activity or original must never be affected.
- Erase the original uploaded files, saved activity data, derived data, linked import outcomes and processing history. Removing a visible activity row alone is not deletion.
- Include ignored uploads associated with that activity and copies of its metadata in other processing outcomes.
- Stop related processing and prevent in-flight work from recreating the data. Report success only after erasure completes; failures remain visible and retryable.
- Do not keep originals, prior outcomes or a hidden activity as a means of reprocessing. A new import requires the owner to upload a fresh copy after deletion.
- Deletion must remain effective after restoring backups; erased activity data must not become available again.
- Erasure does not delete the owner's account or authorize unrelated provider/account changes.
