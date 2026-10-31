"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useActivityUpload } from "@/lib/uploads/useActivityUpload";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import Progress from "./Progress";

export default function Form() {
  const router = useRouter();
  const upload = useActivityUpload(({ id }) => router.push("/uploads/" + id));
  const locked = upload.isPending || upload.isSuccess;
  return (
    <AppCard as="section" aria-label="Upload activity">
      <CardHeader
        title="Upload activity"
        description="One FIT, TCX or GPX file under 50 MB."
      />
      <form
        onSubmit={(event) => {
          event.preventDefault();
          const file = new FormData(event.currentTarget).get("activity");
          if (file instanceof File) upload.mutate(file);
        }}
      >
        <input
          className="file-input file-input-bordered w-full"
          name="activity"
          aria-label="Activity file"
          type="file"
          accept=".fit,.tcx,.gpx"
          required
          disabled={locked}
        />
        <button className="btn btn-primary mt-4" disabled={locked}>
          Upload activity
        </button>
        <Progress upload={upload} />
      </form>
      <Link href="/uploads" className="link">
        View upload history
      </Link>
    </AppCard>
  );
}
