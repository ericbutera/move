# Activity list

- Status: metadata API implemented in the manual-import slice; UI remains planned.
- Producer: shared ingestion saves owner/identity, source association, title, start timestamp, text locality and canonical sport; metrics are deferred.
- API: read saved rows; use bounded keyset pagination and stable ordering.
- UI: filter by date/sport; show independent processing states.
- Edge cases: repeated imports, missing sensors, indoor activities and empty history.
- Proof: fixture -> saved rows -> API -> list; no duplicate activities or owner leaks.
