import ActivityList from "@/components/activities/ActivityList";

export default function ActivitiesPage() {
  return (
    <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 px-4 py-8 sm:px-6 lg:px-8">
      <ActivityList />
    </div>
  );
}
