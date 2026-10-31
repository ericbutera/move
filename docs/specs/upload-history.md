# Uploads

- Signed-in users can view their single-activity uploads, newest first. Files, results and errors are private to their user.
- Show each attempt’s filename, submission time, processing status, outcome and error after the user leaves the screen. Each submission has one history entry and one outcome.
- After a successful transfer, open its detail screen to follow processing. History is paginated; a single activity needs no queue or batch counters.
- Import new activities; ignore duplicates with a notice and links to the saved activities.
- Allow explicit retries after processing failures. A retry creates a new attempt using the immutable original; it cannot create another copy of an existing activity.
- One import detail supplies progress and the final outcome. Viewing history or progress never starts processing; refreshing preserves saved results. Earlier in-flight imports still show workflow progress even before a saved outcome exists.
- Planned [activity erasure](activity-erasure.md) removes associated history and outcomes.
