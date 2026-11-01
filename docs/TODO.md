# Move

- Implemented: site shell, OIDC account, single-upload UI/API, RawActivity storage and Temporal workflow wiring.
- Single uploads save RawActivity at `<user>/<sha[:2]>/<sha>.<supported extension>` and enqueue ManualUpload → ActivityImport. Original filenames are preserved in object metadata, workflow payloads and download metadata; storage keys use only the hash and supported extension.
- ActivityImport switches on the file extension, calls LoadFIT, LoadGPX, LoadTCX or the Strava JSON load step, then calls one SaveActivity step outside the switch. All load/save activity implementations remain TODOs.
- Unimplemented: parsing, the shared parser interface, Strava JSON ingestion, Activity persistence and the activity-list API/screen.
- Bulk and Strava workflow paths remain registered. Their upload entrypoints, ExtractActivities, strava-integration fetching and account operations are unimplemented.
- Bulk account-export ZIPs must stream to object storage; never buffer the entire archive into a byte slice for WriteAll because it risks OOM.
- [Activity ingestion](specs/activity-ingestion.md) defines the terms, DAGs and code links.
