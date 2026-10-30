# Manual activity uploads

- Move accepts end-user uploads of individual activities as FIT, TCX or GPX files up to 128 MiB.
- Users must sign in; uploads, processing results and imported activities are private to their owner.
- Users can resume interrupted uploads by selecting the same file. Incomplete files cannot create activities; processing waits up to 24 hours for the upload to finish before failing.
- Move starts processing automatically after upload. Processing continues when the user leaves the upload screen; reject upload creation if processing cannot be accepted.
- Show upload progress, processing status and the final result. Finishing the upload does not mean the activity has been imported.
- Successful imports appear in the activity list with their title, start time, activity type and available location.
- Reject invalid or ambiguous recordings without creating an activity. Retain the original upload so users can explicitly retry failed processing without uploading it again.
- A suspected duplicate shows matching activities and the reason. Users may explicitly import it as a separate activity; Move never replaces the original activity or selects a recording by quality.
- Retrying the same import or duplicate permission must not create additional activities.
- Viewing progress does not start or retry an import. Refresh the activity list only after the activity is saved.
- Bulk archive uploads are a separate feature.
