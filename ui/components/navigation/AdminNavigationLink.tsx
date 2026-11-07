import Link from "next/link";
import { useAuth } from "@/lib/auth";
import { closeNavPopovers } from "@/lib/navigation";

export default function AdminNavigationLink() {
  const { user } = useAuth();
  if (!user?.is_admin) return null;
  return (
    <li>
      <Link href="/admin" onClick={closeNavPopovers}>
        Admin
      </Link>
    </li>
  );
}
