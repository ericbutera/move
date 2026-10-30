import Layout from "@/components/Layout";
import RequireAuth from "@/components/RequireAuth";
import StravaConnectionCard from "@/components/account/StravaConnectionCard";
import AccountIdentity from "@/components/auth/AccountIdentity";

export default async function AccountPage({
  searchParams,
}: {
  searchParams: Promise<{ strava?: string }>;
}) {
  const { strava } = await searchParams;
  return (
    <Layout>
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
        <RequireAuth>
          <h1 className="text-3xl font-semibold">Your account</h1>
          <AccountIdentity />
          {strava === "error" && (
            <p role="alert">Could not connect Strava. Please try again.</p>
          )}
          <StravaConnectionCard />
        </RequireAuth>
      </div>
    </Layout>
  );
}
