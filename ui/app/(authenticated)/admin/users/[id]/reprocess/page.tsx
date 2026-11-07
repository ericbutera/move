import UserReprocessRun from "@/components/admin/UserReprocessRun";

export default async function Page({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <UserReprocessRun userID={id} />;
}
