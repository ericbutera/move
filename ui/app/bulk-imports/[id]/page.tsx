import Layout from "@/components/Layout";
import RequireAuth from "@/components/RequireAuth";
import DetailScreen from "@/components/bulk/DetailScreen";

export default async function Page({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <Layout>
      <main className="mx-auto max-w-6xl space-y-6 px-4 py-8">
        <RequireAuth>
          <DetailScreen id={id} />
        </RequireAuth>
      </main>
    </Layout>
  );
}
