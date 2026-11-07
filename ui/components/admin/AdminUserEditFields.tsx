import type { useAdminUserEditor } from "@/lib/useAdminUserEditor";
import ActivityTextField from "../activities/ActivityTextField";
import UserAccessFields from "./UserAccessFields";

type Props = {
  name: string;
  email: string;
  editor: ReturnType<typeof useAdminUserEditor>;
};

export default function AdminUserEditFields({ name, email, editor }: Props) {
  return (
    <>
      <ActivityTextField
        label="Name"
        value={name}
        disabled
        onChange={() => undefined}
      />
      <ActivityTextField
        label="Email"
        value={email}
        disabled
        onChange={() => undefined}
      />
      <p className="text-sm opacity-70">
        Name and email are managed by the sign-in provider.
      </p>
      <UserAccessFields editor={editor} />
    </>
  );
}
