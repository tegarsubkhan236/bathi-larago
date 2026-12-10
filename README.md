<div align="center">

# Bathi

**One application to run every shop you own.**<br>
Multi-division point of sale for food & beverage and retail, with per-outlet catalogs, a stock ledger, and cashier shifts.

![Go](https://img.shields.io/badge/Go-Laravel_for_Go-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-TypeScript-61DAFB?logo=react&logoColor=black)
![Inertia](https://img.shields.io/badge/Inertia-v3-9553E9)
![Tailwind](https://img.shields.io/badge/Tailwind-v4-06B6D4?logo=tailwindcss&logoColor=white)
![MariaDB](https://img.shields.io/badge/MariaDB-11.8+-003545?logo=mariadb&logoColor=white)

</div>

---

## Highlights

| | |
|---|---|
| **Divisions and outlets** | A business owns divisions (F&B, retail); a division owns outlets. Every record is scoped to its division and outlet. |
| **Outlet-owned catalog** | Each outlet creates and edits its own suppliers, categories, products, variants, stock items, and prices. Outlets are fully separate, so the same code can exist in two outlets. |
| **Stock ledger** | Balances are the sum of immutable movements, never a mutable counter. Sales, receipts, transfers, returns, and counts all post to the ledger atomically. |
| **Tiered pricing** | Prices vary by purchase method and by minimum quantity (for example, buy 3 or more for a lower unit price). |
| **F&B recipes** | A menu item consumes ingredients per portion; the kitchen stock drops when it sells. |
| **Retail variants** | SKU, barcode, and one linked stock item per variant. |
| **Transfers between outlets** | Allowed only when the destination outlet has a stock item with the same code and base unit. |
| **Cashier shifts** | Open and close shifts, record cash in and out, and reconcile expected cash. |
| **Refunds and supplier returns** | Approval flows, restocking rules, and expiry handling. |
| **Roles and permissions** | Email OTP login, per-role permissions, and business and outlet assignments. |

## Roles at a glance

| Role | Can do |
|---|---|
| Super admin | Everything, across all divisions |
| Division admin | View and edit master data and operations for outlets in assigned divisions |
| Outlet admin, supervisor | Manage the master data of their own outlet |
| Cashier, stock, sales, kitchen, service | Work in their assigned outlet according to their permissions |

## Architecture

```mermaid
flowchart LR
    UI["React + Inertia pages"] --> H["handlers/"]
    H --> S["services/<br/>rules and permissions"]
    S --> R["repositories/<br/>SQL and transactions"]
    R --> DB[("MariaDB")]
```

The layering is enforced by `tests/architecture`: handlers do not touch repositories or SQL, services do not touch HTTP or SQL, and repositories do not import either.

```
bootstrap/app.go      application options, middleware, drivers, migrations, commands
routes/               web and API routes
handlers/             request handlers, one package per resource
services/             business rules and workflows behind interfaces
repositories/         data access and transactions
models/               models and the current-user helper
database/             migrations, factories, and demo seeders
resources/js/         Inertia pages, components, layouts, hooks, and helpers
tests/                feature tests and architecture checks
docs/                 schema guide and how-to guides
```

## Quick start

**Requirements:** Go, Node.js, and MariaDB 11.8 or newer.

```sh
cp .env.example .env        # set the database credentials
npm install
go run . key:generate
go run . migrate            # or: go run . migrate:fresh
go run . db:seed            # demo accounts and demo POS data (local only)
npm run dev                 # Go server with reload + Vite, at http://localhost:8000
```

See [HOW_TO_RUN.md](HOW_TO_RUN.md) for the full walkthrough and troubleshooting.

With the default `MAIL_MAILER=log`, the login OTP is printed in the application log on stderr. Sign in at `/login`.

For a real installation, skip the demo seeders and create the first super admin instead:

```sh
go run . migrate
go run . auth:bootstrap-super-admin
```

### Demo accounts

| Role | Email |
|---|---|
| Super admin | `superadmin@bathi.test` |
| Admin | `admin@bathi.test` |
| Stock | `stock@bathi.test` |
| Cashier, F&B | `cashier@bathi.test` |
| Cashier, minimarket | `sales@bathi.test` |
| Cashier, vape store | `vape-sales@bathi.test` |

The demo data covers three divisions (F&B, minimarket, vape store) with three outlets each, including products, prices, stock, shifts, sales, refunds, purchases, and transfers.

## Create a product

Catalog data lives under **Data master** for the selected outlet. Step-by-step guides with the exact fields:

- [Retail product guide (PDF)](docs/panduan-produk-retail.pdf): category, stock item, product, variant, stock link, price, opening stock.
- [F&B product guide (PDF)](docs/panduan-produk-fnb.pdf): ingredients, kitchen location, menu, recipe, price, modifiers, opening stock.

## Documentation

- [`docs/pos_fnb_retail_schema_guide.md`](docs/pos_fnb_retail_schema_guide.md): tables, flows, statuses, and permissions. It is the source of truth for the POS domain.
- `AGENTS.md` and `.agents/skills/`: conventions for working in this repository, including the `pos-domain` skill.

## Development

```sh
go test ./...            # backend and architecture tests
go vet ./...
gofmt -l .
npm run types:check
npm run check            # lint and format (npm run check:fix to apply)
npm run build
```

Table prefixes: `cr_` authentication and authorization, `ms_` master data, `tr_` transactions and the ledger, `v_tr_` views, `bs_` framework tables (sessions, cache, queue). The framework's `migrations` ledger keeps its own name.

Currency is shown in Indonesian Rupiah and dates in an Indonesian locale. Backend authorization is the source of truth; hiding a button is never authorization.

## Not built yet

Kitchen tickets, tables and split bills, promotions and taxes, a customer master, multiple barcodes per variant, versioned recipes, batch and expiry tracking, payables, and formal credit notes. Price rules other than quantity tiers are also not built.

---

<div align="center">

Built with [Laravel for Go](https://laravel.com/go/docs), Inertia, React, and Tailwind CSS.

</div>
