# Strava integration consumer

- Canonical gateway ownership, registration and delivery design lives in the standalone [strava-integration repository](https://github.com/ericbutera/strava-integration).
- Move is a configured gRPC consumer; it owns no public Strava subscription, provider OAuth, token refresh or independent quota budget.
- External deployment configuration registers Move's app ID, gRPC endpoint and service identity; athlete-to-Move-owner links remain explicit.
- Add an authenticated receiver that durably accepts delivery, then starts the existing Strava webhook workflow with compact routing metadata.
- Gateway-delivery acceptance and Move processing/publication are different states; current workflows still return deferred.
- Gateway source references must become Move-owned retained source/revision identities through its API before invoking the separate shared importer.
- Keep all Garmin/Strava/raw-upload identity and source-selection decisions in the [shared intake design](source-intake.md).
- Existing generated Strava SDK and GetCredentials/direct-provider capture contracts remain inactive; extract provider ownership and revise those contracts before activation.
- Implementation, app registration and production cutover remain separate work; no provider fetching or activity writes are enabled here.
