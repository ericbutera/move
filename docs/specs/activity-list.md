# Activity list

- Status: planned; copied UI is unverified.
- Producer: shared ingestion saves owner, identity, source, sport, timestamps and summary metrics.
- API: read saved rows; use bounded keyset pagination and stable ordering.
- UI: filter by date/sport; show independent processing states.
- Edge cases: repeated imports, missing sensors, indoor activities and empty history.
- Proof: fixture -> saved rows -> API -> list; no duplicate activities or owner leaks.
