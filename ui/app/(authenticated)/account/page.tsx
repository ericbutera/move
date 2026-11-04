import StravaConnectionCard from "@/components/account/StravaConnectionCard";
import UnitPreferencesCard from "@/components/account/UnitPreferencesCard";
import HeartRateProfilesCard from "@/components/account/HeartRateProfilesCard";
import AccountIdentity from "@/components/auth/AccountIdentity";

export default function AccountPage() {
  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 px-4 py-8 sm:px-6">
      <h1 className="text-3xl font-semibold">Your account</h1>
      <AccountIdentity />
      <UnitPreferencesCard />
      <HeartRateProfilesCard />
      <StravaConnectionCard />
    </div>
  );
}
