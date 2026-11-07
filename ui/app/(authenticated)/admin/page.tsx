import UserReprocessPanel from "@/components/admin/UserReprocessPanel";
import PageContent from "@/components/ui/PageContent";

export default function AdminPage() {
  return (
    <PageContent>
      <h1 className="text-3xl font-semibold">Activity administration</h1>
      <UserReprocessPanel />
    </PageContent>
  );
}
