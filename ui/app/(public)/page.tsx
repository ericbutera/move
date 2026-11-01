import Link from "next/link";
import AppCard from "@/components/ui/AppCard";
import CardHeader from "@/components/ui/CardHeader";

export default function HomePage() {
  return (
    <div className="mx-auto flex w-full max-w-6xl flex-col gap-8 px-4 py-8 sm:px-6 lg:px-8">
      <AppCard>
        <CardHeader
          title="Welcome to Move"
          description="Your account and original activity files in one place."
        />
        <Link href="/account" className="btn btn-primary mt-4">
          Your account
        </Link>
      </AppCard>
    </div>
  );
}
