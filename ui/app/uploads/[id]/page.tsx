import Layout from "@/components/Layout";
import RequireAuth from "@/components/RequireAuth";
import UploadHistoryScreen from "@/components/uploads/Screen";

export default async function UploadDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <Layout>
      <div className="mx-auto max-w-6xl px-4 py-8">
        <RequireAuth>
          <UploadHistoryScreen id={id} />
        </RequireAuth>
      </div>
    </Layout>
  );
}
