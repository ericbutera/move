"use client";

import { useState } from "react";
import UserReprocessForm from "./UserReprocessForm";
import UserReprocessRun from "./UserReprocessRun";

export default function UserReprocessPanel() {
  const [userID, setUserID] = useState("");
  return (
    <div className="flex flex-col gap-6">
      <UserReprocessForm onSelect={setUserID} />
      {userID && <UserReprocessRun key={userID} userID={userID} />}
    </div>
  );
}
