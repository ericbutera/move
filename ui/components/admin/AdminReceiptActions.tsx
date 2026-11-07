"use client";

import { useState } from "react";
import type { AdminReceipt } from "@/lib/adminTypes";
import AdminReceiptDetails from "./AdminReceiptDetails";

export default function AdminReceiptActions({
  receipt,
}: {
  receipt: AdminReceipt;
}) {
  const [details, setDetails] = useState(false);
  return (
    <>
      <button
        type="button"
        className="btn btn-ghost btn-xs"
        onClick={() => setDetails(true)}
      >
        Inspect
      </button>
      {details && (
        <AdminReceiptDetails
          receipt={receipt}
          onClose={() => setDetails(false)}
        />
      )}
    </>
  );
}
