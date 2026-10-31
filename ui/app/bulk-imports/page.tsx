import Layout from "@/components/Layout";
import RequireAuth from "@/components/RequireAuth";
import Screen from "@/components/bulk/Screen";

export default function Page() {
  return (
    <Layout>
      <main className="mx-auto max-w-6xl space-y-6 px-4 py-8">
        <RequireAuth>
          <Screen />
        </RequireAuth>
      </main>
    </Layout>
  );
}
