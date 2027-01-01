import js from "@eslint/js"
import ts from "typescript-eslint"
import { defineConfig } from "eslint/config"

export default defineConfig(
  { ignores: ["dist/**", "coverage/**"] },
  js.configs.recommended,
  ts.configs.recommended,
  {
    files: ["**/*.ts"],
    rules: { "@typescript-eslint/consistent-type-imports": "error" },
  },
)
