import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import sonarjs from "eslint-plugin-sonarjs";

export default defineConfig([
  ...nextVitals,
  sonarjs.configs.recommended,
  {
    files: ["**/*.{ts,tsx}"],
    rules: {
      complexity: ["error", { max: 10 }],
      "max-lines-per-function": [
        "error",
        { max: 40, skipBlankLines: true, skipComments: true, IIFEs: true },
      ],
      "max-lines": [
        "error",
        { max: 150, skipBlankLines: true, skipComments: true },
      ],
      "max-depth": ["error", 3],
      "max-params": ["error", 3],
      "no-nested-ternary": "error",
    },
  },
  {
    files: ["app/**/*.tsx", "components/**/*.tsx", "lib/**/*.tsx"],
    ignores: ["**/*.test.*", "**/__tests__/**"],
    rules: { "react/no-multi-comp": ["error", { ignoreStateless: false }] },
  },
  globalIgnores([
    ".next/**",
    ".artifacts/**",
    "next-env.d.ts",
    "lib/openapi.ts",
  ]),
]);
