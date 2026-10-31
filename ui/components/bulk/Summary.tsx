import Actions, { type Props } from "./Actions";

export default function Summary({ job, action, waiting }: Props) {
  return (
    <section className="space-y-3" aria-label="Archive progress">
      <h1 className="text-3xl font-semibold">{job.filename}</h1>
      <p>
        Provider: {job.provider} · {job.status}
      </p>
      <p>
        {job.inventoried
          ? `${job.processed}/${job.total} activities processed`
          : `${job.total} activities inventoried so far`}
      </p>
      <p>
        {job.imported} imported · {job.duplicates} duplicates · {job.failed}{" "}
        unprocessable
      </p>
      {job.error && <p role="alert">{job.error}</p>}
      <Actions job={job} action={action} waiting={waiting} />
    </section>
  );
}
