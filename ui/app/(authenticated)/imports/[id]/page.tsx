import ArchiveStatus from "@/components/imports/ArchiveStatus";

export default async function ImportPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <div className="mx-auto w-full max-w-3xl px-4 py-8 sm:px-6">
      <ArchiveStatus id={id} />
    </div>
  );
}
