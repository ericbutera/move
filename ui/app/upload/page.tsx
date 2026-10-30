import Layout from "@/components/Layout";
import RequireAuth from "@/components/RequireAuth";
import UploadScreen from "@/components/uploads/UploadScreen";

export default function UploadPage() {
  return (
    <Layout>
      <div className="mx-auto flex w-full max-w-6xl flex-col gap-8 px-4 py-8 sm:px-6 lg:px-8">
        <RequireAuth>
          <UploadScreen />
        </RequireAuth>
      </div>
    </Layout>
  );
}
