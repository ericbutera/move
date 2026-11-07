"use client";

import { useState } from "react";
import type { AdminReceipt } from "@/lib/adminTypes";
import ActionMenu from "../ui/ActionMenu";
import AdminReceiptDetails from "./AdminReceiptDetails";
import AdminReceiptRerun from "./AdminReceiptRerun";

export default function AdminReceiptActions({
  receipt,
}: {
  receipt: AdminReceipt;
}) {
  const [details, setDetails] = useState(false);
  const [rerun, setRerun] = useState(false);
  return (
    <>
      <ActionMenu label={`Open actions for delivery ${receipt.delivery_id}`}>
        <li>
          <button type="button" onClick={() => setDetails(true)}>
            Inspect
          </button>
        </li>
        <li>
          <button type="button" onClick={() => setRerun(true)}>
            Rerun
          </button>
        </li>
      </ActionMenu>
      {rerun && (
        <AdminReceiptRerun id={receipt.id} onClose={() => setRerun(false)} />
      )}
      {details && (
        <AdminReceiptDetails
          receipt={receipt}
          onClose={() => setDetails(false)}
        />
      )}
    </>
  );
}
