import type { ActivityAnalysis } from "@/lib/activityAnalysis";
import type { useActivityAnalysis } from "@/lib/useActivityAnalysis";
import Pagination from "../ui/Pagination";
import ActivityRouteDetails from "./ActivityRouteDetails";

type Props = Pick<
  ReturnType<typeof useActivityAnalysis>,
  "pages" | "paginate"
> & { data: ActivityAnalysis };

export default function ActivityRouteSection({ data, pages, paginate }: Props) {
  return (
    <ActivityRouteDetails
      data={data}
      pagination={
        <Pagination
          page={pages.effort}
          perPage={25}
          total={data.segment_effort_count ?? 0}
          onPageChange={(page) => paginate(page, "effort")}
        />
      }
      climbPagination={
        <Pagination
          page={pages.climb}
          perPage={25}
          total={data.climb_count}
          onPageChange={(page) => paginate(page, "climb")}
        />
      }
    />
  );
}
