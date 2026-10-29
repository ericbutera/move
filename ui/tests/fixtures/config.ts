import { Factory } from "fishery";
import type { AppConfig } from "@/lib/config";

export const appConfigFactory = Factory.define<AppConfig>(() => ({
  API_URL: "https://move.example.test/api",
  OIDC_PROVIDER_NAME: "",
}));
