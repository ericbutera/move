import Layout from "@/components/Layout";
import RequireAuth from "@/components/RequireAuth";
import UploadHistoryScreen from "@/components/uploads/Screen";

export default function UploadsPage() {
  return (
    <Layout>
      <div className="mx-auto max-w-6xl px-4 py-8">
        <RequireAuth>
          <UploadHistoryScreen />
        </RequireAuth>
      </div>
    </Layout>
  );
}
