import type { ActivityAnalysis } from "@/lib/activityAnalysis";
import type { useActivityAnalysis } from "@/lib/useActivityAnalysis";
import Pagination from "../ui/Pagination";
import ActivityRouteDetails from "./ActivityRouteDetails";

type Props = Pick<
  ReturnType<typeof useActivityAnalysis>,
  "pages" | "paginate"
> & { id: string; data: ActivityAnalysis };

export default function ActivityRouteSection({
  id,
  data,
  pages,
  paginate,
}: Props) {
  return (
    <ActivityRouteDetails
      data={data}
      id={id}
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
