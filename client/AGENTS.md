# AGENTS.md (client)

Supplementary conventions for the React app under `client/`. Read the root [`AGENTS.md`](../AGENTS.md) first - it covers the monorepo layout, mise tasks, the PocketBase schema workflow, and the server. This file only describes how to write client code; it links to the root instead of restating shared rules. The feature-scoped / co-located model in root -> Core Philosophy applies to everything below.

## Directory Layout

### Top Level (`client/src/`)

- `api/` - **Global** API logic (React Query hooks), grouped by feature
- `assets/` - Static assets imported and processed by Vite
- `components/` - **Shared** React components (reusable across features)
- `hooks/` - **Shared** custom React hooks
- `navigations/` - Navigation logic, routes, and layout components
- `pages/` - Page-level components (each page is a feature root)
- `typings/` - Generated PocketBase types (gitignored, produced by `mise run dbgen`)
- `ui/` - Core UI primitives (Shadcn-UI components)
- `utils/` - **Shared** utility functions

The `@icons` and `@static` aliases are declared in `client/vite.config.ts` and `client/tsconfig.json`; those directories are created only when something actually needs them.

### Local Feature Structure

For features (e.g., inside `pages/home/`), use this co-located structure:

```text
feature/
|-- components/      # Local React components
|-- api/            # Feature-specific API hooks (query/ and mutation/)
|-- actions/        # Hooks for complex client-side logic and user-triggered workflows
|-- utils/          # Local utility functions
|-- store.ts        # Jotai atoms for this feature
`-- types.ts        # Local TypeScript types
```

## Naming Conventions

- **Directories:** `PascalCase` for component directories (`Auth`, `Layout`), `camelCase` for everything else (`pages/home`, `utils`, `hooks`)
- **Component Files:** `PascalCase.tsx` (e.g., `UserProfile.tsx`)
- **Hook Files:** `camelCase` with `use` prefix (e.g., `useAuth.ts`)
- **Type Files:** `types.ts` co-located with the feature or component
- **Utility Files:** `camelCase.ts` (e.g., `dateFormatter.ts`)
- **Asset Files:** `kebab-case` (e.g., `user-avatar.svg`)
- **Event Handlers:** Prefixed with `handle` (e.g., `handleClick`, `handleSubmit`)
- **Jotai Atoms:** Suffixed with `Atom` (e.g., `selectedUserAtom`)
- **Index Files:** `index.ts` (or `index.tsx`) is the public entry point of a directory, re-exporting only the modules intended for external use

Names must be clear and descriptive. Prefer early returns over nested conditionals.

## Components

### Barrel Files (`index.ts`)

A complex component is a directory containing its logic, types, and context. The barrel file is its public interface:

```text
src/components/Auth/
|-- index.ts          # Barrel file: re-exports public modules
|-- Auth.tsx          # Main component
|-- AuthProvider.tsx  # Context provider
|-- AuthContext.ts    # Context definition
|-- types.ts          # Local types
`-- actions/
    |-- index.ts      # Barrel file for the actions
    `-- useAuth.ts    # Logic hook
```

```typescript
// src/components/Auth/index.ts
export * from "./actions";
export * from "./AuthProvider";
```

This turns deep imports into a single clean one:

```typescript
// Bad: bypasses the barrel
import { AuthProvider } from "@components/Auth/AuthProvider";
// Good: imports through the barrel
import { AuthProvider } from "@components/Auth";
```

### Component Structure

Define components as `const` with arrow functions. Provide explicit types for props and return values where they cannot be reliably inferred:

```typescript
const ComponentName = (props: Props) => {
  // Component logic
  return <div>...</div>;
};
```

### Accessibility

- Use semantic HTML elements wherever possible
- For non-semantic interactive elements (e.g., `<div onClick>`), **must** add:
  - `role="button"`
  - `tabIndex={0}`
  - `onKeyDown` handler for keyboard support

## React Hook Usage

- **`useState`:** Co-locate state with the component that uses it. Group related state into objects to avoid primitive obsession (e.g., `useState({ isLoading: false, error: null })`)
- **`useEffect`:** One clear responsibility per effect, with a complete and accurate dependency array
- **`useCallback`:** Memoize functions passed as props to memoized children; do not wrap every function by default
- **Custom Hooks:** Encapsulate complex or reusable logic in custom hooks. Shared hooks go in `src/hooks/`, feature-local hooks in the feature's `actions/`

## State Management

- **Local State:** `useState` / `useReducer` for state confined to a single component
- **Global State:** Jotai for state shared across components, within a feature or globally. Atoms must be suffixed with `Atom` (e.g., `selectedUserAtom`)
- **Server State:** React Query (`@tanstack/react-query`) for all server state (fetching, caching, updating API data)

## API & Data Fetching

Organized by feature in `client/src/api/`, subdivided into `query/` and `mutation/`:

```text
api/
|-- index.ts
`-- user/
    |-- index.ts
    |-- query/
    |   |-- index.ts
    |   |-- types.ts
    |   `-- useUserDetail.ts
    `-- mutation/
        |-- index.ts
        |-- types.ts
        `-- useUpdateUser.ts
```

All data fetching goes through React Query hooks - either global (`src/api/<feature>/`) or feature-local (`<feature>/api/`).

**PocketBase SDK Instance:** Import as named exports from `@utils/pb`:

```typescript
import { pb, getURL } from "@utils/pb";
```

`pb` is the typed SDK instance. It defaults to same-origin (`"/"`); in dev the Vite server proxies `/api` to `127.0.0.1:8090`, so `VITE_PB_URL` is only needed to target a remote server. `getURL(record, filename)` builds a file asset URL for a record.

**Schema and types:** the schema source of truth and its promotion workflow are in root -> Database Schema. Always derive record shapes from `@typings/pocketbase` (regenerated with `mise run dbgen`); never infer or redefine data structures.

### Global vs Local API Architecture

**Global API Layer (in `src/api/`):**

- Focus solely on core API interaction and data fetching
- Handle cache invalidation and query management
- **DO NOT** include success/error callbacks for local use cases
- **DO** include global concerns like logging and cache invalidation

**Local Action Layer (in `src/pages/{feature}/actions/`):**

- Encapsulate business logic, form handling, and user workflows
- Include navigation, success/error handling, and side effects
- Create self-contained hooks for specific page use cases
- **DO** handle local concerns like navigation and user feedback

### Action Hooks Pattern

**Purpose:** Action hooks encapsulate complex user workflows and form logic in a self-contained manner.

**Structure:**

```text
src/pages/{feature}/actions/
|-- index.ts                 # Barrel export
`-- useCreateItemForm.ts     # Self-contained action hook
```

**Key Principles:**

- **Self-Contained:** Include navigation, error handling, and success logic
- **No External Props:** For page-specific hooks, handle all concerns internally
- **Clean Interface:** Return only what the UI needs (data, handlers, loading states)
- **Consistent Pattern:** Follow the established form handling pattern

**Example Structure:**

```typescript
export const useCreateItemForm = () => {
  // Internal state and hooks
  const navigate = useNavigate();
  const [formData, setFormData] = useState({ ... });
  const mutation = useCreateItem();

  // Business logic
  const handleSubmit = (e) => {
    mutation.mutate(data, {
      onSuccess: () => navigate(".."), // Self-contained navigation
      onError: (error) => console.error(error) // Self-contained error handling
    });
  };

  // Clean interface for UI
  return {
    formData,
    isLoading: mutation.isPending,
    handleInputChange,
    handleSubmit
  };
};
```

**Page Component Usage:**

```typescript
const NewItemPage = () => {
  // Clean, prop-free usage
  const { formData, isLoading, handleInputChange, handleSubmit } =
    useCreateItemForm();

  return (
    // Pure UI JSX
  );
};
```

**Benefits:**

- **Separation of Concerns:** Global API = data fetching, Local Action = business logic
- **Reusability:** Clean separation allows reuse of global API in different contexts
- **Maintainability:** Each layer has a single, clear responsibility
- **Testability:** Easy to test global API and local actions independently

## TypeScript

- **Always** use `import type` when importing types:
  ```typescript
  import type { UsersResponse } from "@typings/pocketbase";
  import type { HomeFilter } from "./types";
  ```
- **Type Scoping:** Types used by a single feature or component are co-located in its `types.ts`. `@typings/pocketbase` holds ONLY the generated record types (gitignored, overwritten by every `mise run dbgen`) - hand-written shared types live in the feature that owns them, or in a shared module under `client/src/` when truly cross-feature.
- **PocketBase Types:** Auto-generated record and response types are imported from `@typings/pocketbase`. If they are missing or stale, run `mise run dbgen`.

## Styling & UI Components

### UI Primitives vs Components

- Use Shadcn-UI components (`src/ui/`) for interactive or complex elements (buttons, inputs, cards)
- Use standard HTML tags styled with TailwindCSS for simple layout and structure

Import pattern:

```typescript
import { Button } from "@ui/button";
```

### Shadcn-UI Rules

- All base components live in `src/ui/` and are imported with the `@ui/` alias
- Add new components with the helper script from `client/`:
  ```bash
  cd client && bun run add-component <name>
  ```
  It runs `shadcn add`, then rewrites the generated `cn` import to the `@utils/cn` alias (`client/scripts/add-shadcn-component.sh`)
- Never introduce breaking changes to existing UI components. Modifications must be additive

### Formatting

Prettier runs standalone (not through ESLint): `prettier --check .` is part of `lint:client` and `format:check:client`, and `prettier --write .` is part of `format:client` (`mise run format`) and the lefthook pre-commit jobs. ESLint only disables conflicting rules via `eslint-config-prettier`; the repo does not use `eslint-plugin-prettier`.

Config in `client/.prettierrc.js`: double quotes (the Prettier default - no `singleQuote` override), semicolons, no trailing commas (`trailingComma: "none"`), 2-space indent (`tabWidth: 2`), `bracketSpacing: true`, and `arrowParens: "avoid"` (no parens around a single arrow-function parameter). Match the config rather than formatting by hand.

## Path Aliases (from `client/vite.config.ts`)

```text
@assets     -> src/assets
@ui         -> src/ui
@components -> src/components
@icons      -> src/icons
@utils      -> src/utils
@static     -> src/static
@pages      -> src/pages
@hooks      -> src/hooks
@typings    -> src/typings
@api        -> src/api
```

The generated PocketBase types resolve via `@typings/pocketbase`. The file is gitignored and produced by `mise run dbgen`.

## Testing

Client tests use bun's builtin test runner (`bun test --pass-with-no-tests`, run from `client/` via `mise run test:client` or `mise run test`):

- Co-locate with source files using the `.test.ts` / `.test.tsx` suffix (e.g., `Button.test.tsx`)
- Focus on user behavior, not implementation details
