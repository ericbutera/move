import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import Pagination from "../ui/Pagination";
import ActivitySessionsTable from "./ActivitySessionsTable";
import type { ActivityAnalysis } from "@/lib/activityAnalysis";

type Props = {
  data: ActivityAnalysis;
  page: number;
  onPageChange: (page: number) => void;
};

export default function ActivitySessionSection({
  data,
  page,
  onPageChange,
}: Props) {
  const total = data.session_count ?? 0;
  if (total < 2) return null;
  return (
    <AppCard as="section" aria-label="Activity sessions">
      <CardHeader
        title="Sessions"
        actions={
          <span className="text-sm text-base-content/60">{total} sessions</span>
        }
      />
      <ActivitySessionsTable sessions={data.sessions} />
      <Pagination
        page={page}
        perPage={25}
        total={total}
        onPageChange={onPageChange}
      />
    </AppCard>
  );
}
