import ActivityDetail from "@/components/activities/ActivityDetail";

export default async function ActivityPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8">
      <ActivityDetail id={id} />
    </div>
  );
}
