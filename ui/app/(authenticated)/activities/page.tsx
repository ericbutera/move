import ActivityList from "@/components/activities/ActivityList";

export default function ActivitiesPage() {
  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8">
      <h1 className="text-3xl font-semibold">Your activities</h1>
      <ActivityList />
    </div>
  );
}
