# One-off upload screen

- User flow: choose recording -> upload -> server processing -> saved activity. The browser never submits the initial import.
- Reuse the [manual recording API](../imports.md) and [activity-list slice](activity-list.md); no new database tables or browser endpoints.
- Before accepting a tus upload, the authenticated API reserves its stable Temporal workflow. The worker waits for complete bytes, seals/retains the original and awaits the shared activity-import child. Browser departure or API restart cannot lose the handoff.
- Pending recordings use native Activity retries, capped at 30 seconds between attempts and 24 hours total. Abandoned uploads eventually fail; original cleanup/retention remains a separate operational policy. Temporal unavailability rejects creation before bytes are accepted.
- File readiness/retention is server-side I/O; workflow history carries owner/source references only. Incomplete bytes are never parsed or published. Every retry reuses the owner/source/duplicate decision identity.
- The UI only uploads and polls owner-scoped saved status. Duplicate permission and retries after failure are explicit POST actions; GET/HEAD never start or repair processing.
- Upload completion means the server owns processing, not that parsing/publication has finished. Only saved publication refreshes the activity list.
- Tests share typed fixtures and mechanical setup; verify server reservation, readiness retries, awaited publication, read-only pending status and a browser flow with no initial import POST.
- Archives and live integrations remain separate adapters into the shared importer.
