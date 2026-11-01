# Manual activity uploads

- Move accepts individual FIT, TCX or GPX activities smaller than 50 MB (50,000,000 bytes).
- Users must sign in. Activity files are the immutable original input; activities are Move’s saved representation for list/detail. Files, processing results and saved activities are private to their user.
- Single uploads use one request without transfer resume. Interrupted transfers start again; incomplete files cannot create activities.
- Processing starts automatically and continues after the upload screen closes. Show upload progress, processing status and the activity import result.
- Import new activities into the activity list. Ignore duplicates and show the matching saved activities and a clear notice; there is no permission to import another copy.
- Keep the original for successful activities. Planned [activity erasure](activity-erasure.md) deletes that activity and its retained data; reprocessing afterwards requires a fresh upload.
- Each submission is a new attempt. Retrying a processing step within an attempt must not create another activity.
- Retain a complete supported upload before parsing it. Reject invalid or ambiguous contents during processing without saving an activity; save the failed activity import result and error, then delete the failed file bytes. Trying again requires a fresh upload.
- Viewing progress only reads status. Refresh the activity list after an activity is saved or deleted.
- Archives and provider imports are separate changes. Reject archives as individual uploads.
