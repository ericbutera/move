"use client";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import { useSegmentUpload } from "@/lib/useSegmentUpload";
import SegmentUploadForm from "./SegmentUploadForm";

export default function SegmentUpload({
  onUploaded,
}: {
  onUploaded: () => void;
}) {
  const upload = useSegmentUpload(onUploaded);
  return (
    <AppCard as="section" aria-label="Import segment">
      <CardHeader className="mb-3" title="Import Segment" />
      <p className="mt-2 max-w-2xl text-sm text-base-content/70">
        You can download Strava segment GPX files from{" "}
        <a
          href="https://www.doogal.co.uk/SegmentExplorer"
          target="_blank"
          rel="noreferrer"
          className="link"
        >
          Doogal Segment explorer
        </a>
        .
      </p>
      <SegmentUploadForm upload={upload} />
    </AppCard>
  );
}
