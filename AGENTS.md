# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, and commands.
- `routes/` — Route definitions (`web.go`, `api.go`).
- `handlers/` — Request handler packages organized by resource.
- `services/` — Business workflows and authorization behind interfaces; wire implementations in `services.New`.
- `repositories/` — Data access interfaces and database implementations used by services.
- `models/` — Database models (and `CurrentUser`).
- `commands/` — Console commands.
- `database/` — Migrations and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Prefix database tables by module: `cr_` for authentication and authorization, `ms_` for business and outlet management, and `bs_` for configurable Laravel for Go tables. The framework hardcodes the `migrations` ledger name. Define explicit model table names and foreign key targets when the prefix differs from Laravel's naming convention.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure. Keep HTTP concerns in handlers, business decisions in services, and database queries in repositories. Use interfaces at the service and repository boundaries. Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Mandatory backend boundaries

- Application requests follow **handler → service → repository**. Wire implementations and their dependencies in `services.New` and use interfaces at the boundaries. Keep this structure for every new or changed feature.
- Handlers bind inputs, validate request shape, dispatch service policies and use cases, and translate results into HTTP responses. They must not import repositories, the framework database or model query packages, SQL packages, or database drivers. A validator that needs persistent data must call a service.
- Services own business rules, permissions, workflow orchestration, and decisions about what data to read or write. They accept `context.Context` and domain inputs and return data or domain errors. They must not use HTTP, Inertia, SQL, ORM queries, or database drivers.
- Repositories execute data access and keep related writes atomic using database transactions. They must not import handlers or services. Migrations, seeders, and framework setup may use database APIs for their own infrastructure work.
- `go test ./...` checks the import boundaries. Keep the check enabled and fix violations in the layer that owns the responsibility.

## Mandatory frontend boundaries

- `resources/js/pages/` contains only Inertia route entry points. Keep each path aligned with its server-side render name. Pages type the incoming props, coordinate page-level state and navigation, and compose components.
- Place reusable UI and substantial feature sections in `resources/js/components/`. Group feature components by domain and keep shared UI available across domains. When views share the same UI and behavior, reuse a component with typed props.
- Place page shells in `resources/js/layouts/`, shared data contracts in `resources/js/types/`, and reusable non-React helpers in `resources/js/lib/`. Keep page-only types close to their page and extract reusable stateful React logic into `resources/js/hooks/` when needed.
- Display lists of records in tables (`<table>` with a header row, money and quantity columns right-aligned, statuses as badges), never as stacked cards. Wrap wide tables in `overflow-x-auto`. Reserve cards for forms, actions, and single-record summaries.
- Never show raw database ids in the UI: not in tables, details, forms, selects, toasts, errors, or empty states, and users never type ids. Show names or readable references (transaction number, product code, outlet name) and use selects/pickers for choices. Ids belong only in routes and request payloads. The server adds `<column>_label` names for foreign keys; `tests/architecture/frontend_test.go` checks for common leaks.
- Components, layouts, hooks, and helpers must never import from `pages/`. Keep `resources/js/app.tsx` focused on bootstrapping, `resources/css/` on global styles and tokens, and `resources/views/` on server-rendered templates.
- Follow these boundaries for every new or modified frontend feature. Run `npm run types:check`, `npm run check`, and `npm run build` after frontend changes.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `pos-domain` — POS rules for this app: division/outlet scoping, stock ledger, checkout, shifts, refunds, supplier returns, purchasing, transfers, internal sales, and POS permissions. Read `docs/pos_fnb_retail_schema_guide.md` with it.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
