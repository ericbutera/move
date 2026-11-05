# Native lap and FIT field acceptance

The existing sample stage now retains FIT lap distance, elapsed/timer/moving time, elevation, calories, speed, heart rate, cadence and power with native provenance. FIT session calories use the same SI conversion as TCX. Fractional cadence stays attached to a supplied whole value; zero and missing remain distinct. No schema change, extra workflow or request-time calculation is involved.

## Source accuracy

The FIT SDK's default component expansion overwrote explicit enhanced speed/altitude fields and could truncate legacy speed by 0.001 m/s while scaling to an enhanced field. Move disables only those expansions for which the adapter already supplies an explicit fallback. Other components, including compressed speed/distance, still expand. The shared factory definitions are copied before modification.

An independent SDK read with component expansion disabled identified 1,548 truncated speed values across eight committed FIT rides: Saplings 34, City Climbing 291, Full_stop 213, Lumberjack 368, Palmer 186, chickenleg 209, unmarked_01 131 and unmarked_02 116. Only the eight ordered-sample hashes in data/recordings.json changed. Original SHA-256 identities, first/last samples, geometry, source counts and native session totals remain unchanged. The native fixture inspection command now reads the unexpanded declarations too.

## Saved data and screens

The separate RAM-backed PostgreSQL suite verifies the Lumberjack lap through sample/detail/summary/route publication, checksum-preserving reads, repeated publication, selection and the saved analysis API. Its source declares one lap: 161,040.55 metres, 35,797.881 elapsed seconds, 35,794.062 timer seconds, 4,004 kcal, 1,236 metres ascent, 1,175 metres descent, 4.499 m/s average and 14.015 m/s maximum speed, and 151/179 bpm. Cadence, power and moving duration are absent and remain null. The existing TCX case shares the same concise stage/read assertion helper.

An isolated local Compose stack imported Lumberjack, City Climbing and the small committed laps.tcx through the authenticated manual-upload API and actual Temporal workers. All three completed. The TCX input is a synthetic native-format fixture; the two FIT inputs are owner-approved rides. The stack had no segment definitions, so its empty match results are expected. The normal Go hook still covers all approved ride/segment pairs and exact match windows; this slice does not replace the earlier live matching/race acceptance.

Docker Chromium checked the saved API and populated lap cards at 1,440 by 1,000, plus Lumberjack at 390 by 844 in the dark theme. All seven Bike table headings, expansion under the lap name, native calories/elevation, missing sensors and elapsed-versus-timer values were verified without mocked API responses. Mobile scrolling stays inside the table. The completed authenticated screen pass had no console warnings/errors or application alerts. The lap screenshots were visually inspected.

Full-page visual inspection also exposed closed main-navigation popovers painting faint menus over the activity header. The main-navigation parity checkpoint remains open for that separate correction. Visiting a protected route before sign-in also produced unauthorized-request console messages and a client-rendered script diagnostic; authenticated acceptance does not close that sign-in path.

The normal hooks pass Go formatting/lint/all unit tests, UI audit/peers/lint/types/formatting and unit tests, generated contracts and documentation formatting. The complete SQL suite passes independently against the committed 512 MiB RAM-backed test-postgres service. Previously decoded originals need explicit retained-source reprocessing to gain the corrected fields; GET does not repair them.
