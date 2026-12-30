import { t } from "@/i18n";

import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "HAMTEX",
  version: packageJson.version,
  copyright: `© ${currentYear}, HAMTEX.`,
  meta: {
    title: t("HAMTEX — Autonomous Penetration Testing Console"),
    description: t("Console for the LLM-driven autonomous penetration testing system"),
  },
};
