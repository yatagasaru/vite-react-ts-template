# Vite React TypeScript Template

A modern, scalable template for building robust React applications with Vite, TypeScript, Shadcn-UI, TailwindCSS, Jotai, and React Query. Designed for rapid development, best practices, and maintainability.

---

## ✨ Features

- **Vite** for lightning-fast development and builds
- **React 18** with Hooks and TypeScript
- **Feature-scoped, co-located architecture** for scalable codebases
- **Shadcn-UI** and **Radix UI** for accessible, customizable UI primitives
- **TailwindCSS** for utility-first styling
- **Jotai** for simple, flexible state management
- **React Query** for server state and API data fetching
- **Pocketbase** integration (pre-configured SDK)
- **Vitest** and **React Testing Library** for unit and integration testing
- **Strict conventions** for naming, structure, and code quality

---

## 📁 Project Structure

```
src/
  api/         # Global API logic (React Query hooks), grouped by feature
  assets/      # Static assets (images, fonts)
  components/  # Shared React components (reusable across features)
  hooks/       # Shared custom React hooks
  navigations/ # Navigation logic, routes, and layout
  pages/       # Page-level components (feature roots)
  typings/     # Global TypeScript type definitions
  ui/          # Core UI primitives (Shadcn-UI components)
  utils/       # Shared utility functions
```

Each feature (e.g., a page) is self-contained with its own `components/`, `api/`, `actions/`, `utils/`, `store.ts`, and `types.ts` as needed.

---

## 🚀 Getting Started

### Prerequisites

- Node.js (v18+ recommended)
- bun

### Installation

```sh
git clone https://github.com/your-username/vite-react-ts-template.git
cd vite-react-ts-template
bun install
```

### Pocketbase
1. [Download the Pocketbase binary](https://pocketbase.io/docs/) for your OS.
2. Place the downloaded binary inside the `pb/` directory at the project root.
3. Create a `.env.local` file (if it doesn’t exist) and add your Pocketbase credentials.
4. Start the Pocketbase server:
   ```sh
   bun run db
   ```
5. (After updating your Pocketbase schema) Regenerate Pocketbase TypeScript types:
   ```sh
   bun run dbgen
   ```

### Development

```sh
bun start
```

---

## 🛠️ Development Guidelines

- **Feature-Scoped & Co-Located:** Group all files for a feature together (components, hooks, types, tests, etc.).
- **Naming Conventions:** Use PascalCase for components, camelCase for hooks/utilities, and kebab-case for assets.
- **State Management:** Use Jotai for shared state, React Query for server state, and local state/hooks for component state.
- **API/Data Fetching:** All data fetching is done via React Query hooks, using the pre-configured Pocketbase SDK (`@utils/pb`).
- **TypeScript:** Use `import type` for types. Global types in `src/typings/`, local types co-located as `types.ts`.
- **Testing:** Co-locate test files with source files using `.test.tsx` suffix.

For full conventions, see [`CONVENTIONS.md`](CONVENTIONS.md).

---

## 🧩 UI Components

- `bun add-component <shadcn-component-name>` to install Shadcn-UI component
- All base UI primitives are in `src/ui/` (Shadcn-UI).
- Import using the alias:  
  ```ts
  import { Button } from '@ui/button';
  ```
- Use TailwindCSS for layout and styling.

---