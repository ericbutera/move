"use client";

import { useState } from "react";
import type { AdminReceipt } from "@/lib/adminTypes";
import ActionMenu from "../ui/ActionMenu";
import AdminReceiptDetails from "./AdminReceiptDetails";

export default function AdminReceiptActions({
  receipt,
}: {
  receipt: AdminReceipt;
}) {
  const [details, setDetails] = useState(false);
  return (
    <>
      <ActionMenu label={`Open actions for delivery ${receipt.delivery_id}`}>
        <li>
          <button type="button" onClick={() => setDetails(true)}>
            Inspect
          </button>
        </li>
      </ActionMenu>
      {details && (
        <AdminReceiptDetails
          receipt={receipt}
          onClose={() => setDetails(false)}
        />
      )}
    </>
  );
}
