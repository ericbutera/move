"use client";

import Link from "next/link";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { useActivityUpload } from "@/lib/uploads/useActivityUpload";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import Controls from "./Controls";

export default function Form({ userID }: { userID: string }) {
  const [file, setFile] = useState<File | null>(null);
  const router = useRouter();
  const upload = useActivityUpload(userID, (command) =>
    router.push("/uploads/" + command.id),
  );
  return (
    <AppCard as="section" aria-label="Upload activity">
      <CardHeader
        title="Upload activity"
        description="One FIT, TCX or GPX file under 50 MB."
      />
      <Link href="/uploads" className="link">
        View upload history
      </Link>
      <Controls file={file} onFile={setFile} upload={upload} />
    </AppCard>
  );
}
