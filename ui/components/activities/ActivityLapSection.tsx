import ActivityLapsCard from "./ActivityLapsCard";
import Pagination from "../ui/Pagination";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";

type Props = {
  data: ActivityAnalysis;
  page: number;
  onPageChange: (page: number) => void;
};

export default function ActivityLapSection({
  data,
  page,
  onPageChange,
}: Props) {
  return (
    <>
      <ActivityLapsCard
        laps={data.laps}
        total={data.lap_count ?? 0}
        status={data.status.laps}
      />
      <Pagination
        page={page}
        perPage={25}
        total={data.lap_count ?? 0}
        onPageChange={onPageChange}
      />
    </>
  );
}
