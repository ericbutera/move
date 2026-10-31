"use client";
import Form from "./Form";
import History from "./History";

export default function Panel({ owner }: { owner: string }) {
  return (
    <div className="space-y-8">
      <h1 className="text-3xl font-semibold">Bulk activity imports</h1>
      <p>
        Import a Garmin or Strava account export. Transfer resumes when you
        select the same archive and provider. Each activity uses the normal
        duplicate rules.
      </p>
      <Form owner={owner} />
      <History owner={owner} />
    </div>
  );
}
