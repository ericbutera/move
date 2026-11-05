import type { BuilderSource } from "@/lib/segmentBuilder";
import AppCard from "../ui/AppCard";
import Pagination from "../ui/Pagination";
import SegmentBuilderWorkspace from "./SegmentBuilderWorkspace";
type Props = {
  source: BuilderSource;
  reload: () => void;
  changePage: (page: number) => void;
};
export default function SegmentBuilderSourceResult({
  source,
  reload,
  changePage,
}: Props) {
  const key = [
    source.recording_id,
    source.part_no,
    source.point_count,
    source.edit?.sha256,
    source.edit?.title,
  ].join(":");
  return (
    <>
      {source.status === "ready" ? (
        <SegmentBuilderWorkspace key={key} source={source} />
      ) : (
        <AppCard>
          <p role="status">{sourceMessage(source.status)}</p>
        </AppCard>
      )}
      <button type="button" className="btn btn-sm btn-ghost" onClick={reload}>
        Reload route
      </button>
      {!source.edit && (
        <Pagination
          page={source.page}
          perPage={1}
          total={source.total_parts}
          onPageChange={changePage}
        />
      )}
    </>
  );
}
function sourceMessage(status: string) {
  if (status === "pending") return "The activity route is still processing.";
  if (status === "unavailable")
    return "This continuous route part is too large to edit in the builder.";
  return "This activity has no continuous GPS route to use for a segment.";
}
