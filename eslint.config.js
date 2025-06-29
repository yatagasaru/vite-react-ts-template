import js from '@eslint/js'
import globals from 'globals'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import tseslint from 'typescript-eslint'
import prettier from "eslint-plugin-prettier";
import eslintPluginPrettierRecommended from "eslint-plugin-prettier/recommended";
import react from "eslint-plugin-react";
import erasableSyntaxOnly from "eslint-plugin-erasable-syntax-only";

export default tseslint.config(
  {
    ignores: ["src/typings/pocketbase.ts", "build", "pb"],
  },
  {
    settings: { react: { version: "detect" } },
    extends: [
      js.configs.recommended,
      ...tseslint.configs.recommended,
      eslintPluginPrettierRecommended,
      erasableSyntaxOnly.configs.recommended
    ],
    files: ['**/*.{ts,tsx}'],
    languageOptions: {
      ecmaVersion: 2020,
      globals: globals.browser,
    },
    plugins: {
      'react-hooks': reactHooks,
      'react-refresh': reactRefresh,
      react,
      prettier
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
      "react-refresh/only-export-components": [
        "warn",
        { allowConstantExport: true }
      ],
      "prettier/prettier": "error",
      "arrow-body-style": "off",
      "prefer-arrow-callback": "off",
      "react-hooks/rules-of-hooks": "warn",
      "max-len": [
        "error",
        {
          code: 210,
          tabWidth: 2,
          comments: 80,
          ignoreComments: true,
          ignoreTrailingComments: true,
          ignoreUrls: true,
          ignoreStrings: true,
          ignoreTemplateLiterals: true,
          ignoreRegExpLiterals: true
        }
      ],
      "array-bracket-spacing": ["error", "never"],
      "object-curly-spacing": ["warn", "always"],
      "space-before-function-paren": [
        "error",
        {
          anonymous: "always",
          named: "never",
          asyncArrow: "always"
        }
      ],
      "semi-spacing": ["error"],
      "space-unary-ops": [
        "error",
        {
          words: true,
          nonwords: false
        }
      ],
      "computed-property-spacing": ["error", "never"],
      "keyword-spacing": ["error"],
      semi: ["warn", "always"],
      "no-mixed-spaces-and-tabs": ["error", "smart-tabs"],
      "no-use-before-define": [0],
      "react/no-deprecated": [1],
      "react/no-typos": [1],
      "react/self-closing-comp": [
        "error",
        {
          component: true,
          html: true
        }
      ],
      "react/no-string-refs": [
        1,
        {
          noTemplateLiterals: true
        }
      ],
      "react/jsx-no-useless-fragment": [1],
      "react/jsx-pascal-case": [1],
      "react/prop-types": "off",
      "no-unused-vars": "off",
      "@typescript-eslint/no-unused-vars": ["warn"]
    }
  },
)
