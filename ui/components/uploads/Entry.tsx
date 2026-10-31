import Link from "next/link";
import type { ActivityImport } from "@/lib/uploads/importApi";
import Status from "./Status";

export default function Entry({ upload }: { upload: ActivityImport }) {
  return (
    <li className="border-b border-base-300 py-4">
      <Link href={"/uploads/" + upload.id} className="link font-medium">
        {upload.filename}
      </Link>
      <Status status={upload.status} />
      <time className="block" dateTime={upload.created_at}>
        {new Date(upload.created_at).toLocaleString()}
      </time>
      {upload.error && <p className="text-error">{upload.error}</p>}
    </li>
  );
}
