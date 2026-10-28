import { redirect } from "next/navigation";
import { GATEWAY_LOGOUT_PATH } from "@/lib/authRoutes";
export default function LogoutPage() {
  redirect(GATEWAY_LOGOUT_PATH);
}
