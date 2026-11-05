import PageContent from "@/components/ui/PageContent";
import ActivityDetail from "@/components/activities/ActivityDetail";

export default async function ActivityPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <PageContent>
      <ActivityDetail id={id} />
    </PageContent>
  );
}
