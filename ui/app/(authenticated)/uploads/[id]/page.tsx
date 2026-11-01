import UploadDetail from "@/components/uploads/Detail";

export default async function UploadDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <div className="mx-auto max-w-6xl px-4 py-8">
      <UploadDetail id={id} />
    </div>
  );
}
