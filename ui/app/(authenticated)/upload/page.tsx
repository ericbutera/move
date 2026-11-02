import AddArchive from "@/components/imports/AddArchive";
import AddActivity from "@/components/AddActivity";

export default function UploadPage() {
  return (
    <div className="mx-auto w-full max-w-3xl flex flex-col gap-8 px-4 py-8 sm:px-6">
      <AddActivity />
      <AddArchive />
    </div>
  );
}
