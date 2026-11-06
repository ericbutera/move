# Archive status progress

Refresh status previously re-read only the enclosing workflow's running/completed state. It returned no intermediate counts, so successful refreshes looked inert during long imports.

While importing, status now queries the active provider workflow's existing counters. Completed continuation counts and current-batch successes/failures are read together; no database progress rows, polling timers or extra workflow commands are added. The root's native pending work identifies preparation, aggregate publication and cleanup. Ownership is checked against the retained ZIP before reading any workflow. Private source/report references remain outside the response.

Discovered activity totals are labelled as files found so far, never a final denominator or percentage. Before discovery and during finishing stages, no counts are invented. Manual refresh uses the existing hot-toast success flash and shared error handler, shows Refreshing while reading, and keeps saved results visible after a transient read failure.
