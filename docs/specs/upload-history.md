# Uploads

- Signed-in users can view their single-activity uploads, newest first. Files, results and errors are private to their user.
- Show each attempt’s filename, submission time, processing status, activity import result and error after the user leaves the screen. Each submission has one history entry and one activity import result.
- After a successful transfer, open its detail screen to follow processing. History is paginated; a single activity needs no queue or batch counters.
- Import new activities; ignore duplicates with a notice and links to the saved activities.
- Keep failed activity import results and errors in history after deleting their file bytes. Trying again requires a fresh upload; a new attempt cannot create another copy of an existing activity.
- One import detail supplies progress and the activity import result. Viewing history or progress never starts processing; refreshing preserves saved results. Pending imports show workflow progress until their saved activity import result exists.
- Planned [activity erasure](activity-erasure.md) removes associated history and activity import results.
