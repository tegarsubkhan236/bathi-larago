---
name: pos-domain
description: Domain rules for this repo's multi-division POS (F&B and retail) — division/outlet scoping, stock ledger, checkout, cashier shifts, refunds, supplier returns, purchasing, transfers, stock counts, outlet-owned master data, and POS permissions. Use when adding or changing anything under services/transaction_*.go, repositories for sales/stock/purchases/returns/shifts, POS migrations (tr_/ms_ tables), POS permissions, or POS tests and fixtures.
---

# POS Domain (Bathi)

Read `docs/pos_fnb_retail_schema_guide.md` first. It is the source of truth for tables, flows, statuses, and permissions. This skill lists the rules that are easy to break. If code and the guide disagree, trust the code and fix the guide in the same change.

## Vocabulary traps

- Go `Business` = table `ms_divisions`. `businessID` in handlers and services is `division_id` in POS tables. `Outlet.BusinessID` is `ms_outlets.business_id`.
- Prefixes: `cr_` auth, `ms_` master, `tr_` transactions, `v_tr_` views, `bs_` framework. Set explicit table names and foreign key targets; never rely on Laravel-style pluralization.
- `docs/pos_fnb_retail_schema.sql` (47 tables) is archived. Do not copy table names from it. `docs/pos_otim_*` are the design sources the migrations were adapted from.

## Layering

Follow handler → service → repository from `AGENTS.md`. POS code lives in:

- `handlers/transactions/` (one file per resource), `handlers/master/`
- `services/transactions.go` (interface and `Index`) and `services/transaction_*.go` (one use case each)
- `repositories/*.go` on `TransactionsDB`; list views and their permissions in `repositories/operations.go`

Services authorize first (`workspace` → `can[...]`), then validate input shape, then call the repository. Repositories own SQL, locks, and transactions. Do not put SQL in services or handlers.

## Scope and authorization

- Every read and write is bound to one `division_id` and the user's allowed `outlet_id` list (`workspaceOutletIDs`). Re-check that the target register, location, shift, or document belongs to that division and outlet before posting; return `ErrNotFound` when it does not.
- Permissions come from `cr_permissions` via `Authorization.Permit(slug, businessID, outletID)`. New POS permissions are seeded in a migration (see `2026_12_09_pos_permissions.go`, `posGrants`) and mapped to a module in `OperationViews` or checked in the service. A new permission needs both.
- Master data is **outlet-owned**: `ms_suppliers`, `ms_categories` (flat, no parent), `ms_items`, `ms_item_variants`, `ms_stock_items`, `ms_variant_components` and prices all carry `outlet_id` and `division_id`. Codes, SKUs and barcodes are unique per outlet, and composite FKs `(x_id, outlet_id)` keep parent and child in the same outlet. Outlets never see each other's master rows; an out-of-scope outlet answers `ErrNotFound` (404), not 403.
- Master CRUD (`services/master.go`) is generic. `admin` outlet and `supervisor` manage their own outlet's master; division admin (admin with a division assignment) and `super_admin` can view and edit every outlet in the division. A master write needs both `business_id` and `outlet_id`.
- Unique-key violations on master saves map to `ErrInvalid` (422) through `repositories.IsDuplicate`.

## Stock ledger

- Balance = `SUM(quantity_delta)` in `tr_stock_movements` per `location_id` + `stock_item_id`. Never add a balance table and never update or delete ledger rows; post a compensating delta.
- A new `source_type` requires a migration that widens the table's `CHECK`. `UNIQUE(source_type, source_line_id, location_id, stock_item_id)` guards against double posting; retries must not insert twice.
- Every movement carries `outlet_id`; location and stock item must belong to that outlet (composite FKs). Set it on every new ledger insert.
- Write the source document and its ledger rows in one `db.Transaction`. Lock `ms_stock_locations` rows with `FOR UPDATE` (ascending id when more than one) before reading balances, then check stock is sufficient.
- Retail variants have one component with `qty_per_sale` 1; F&B menu items consume ingredients through `ms_variant_components`. A modifier option may consume one stock item (`ms_modifier_options.stock_item_id`, `qty_per_sale`); checkout sums recipe and modifier needs per stock item into one `SALE` row each (the ledger unique key forbids two). Modifier groups are managed only from the product page and the Tambah menu form (`PUT /master/ms_items/{id}/modifiers` syncs a variant's groups). Do not apply both direct and recipe consumption to the same sale.
- Checkout never takes a location from the client: it sells from the outlet's `is_sales_default` location (one per outlet; saving a new default in master clears the old one) and rejects the sale with a named item when that location is short. No fallback location.
- `QUARANTINE` locations never sell. Expired stock must leave through a supplier return, not a customer sale.

## Money and snapshots

- Prices are tiered by `ms_variant_prices.min_quantity` (base tier = 1). Checkout picks, per cart line, the highest reached tier, then the newest `valid_from`; `CheckoutProducts` returns the base price plus `tiers`, and the UI uses `lib/pricing.ts` (`unitPrice`) so it matches the server.
- Order lines store snapshots of name, variant, SKU, barcode, and unit price; do not recompute them from master data.
- Order totals come from the lines. `CASH` needs `tendered >= total`; `QRIS` needs an external reference. Payment `idempotency_key` is unique.
- Cumulative refunds per line must not exceed the sold quantity or the line value, and total refunds must not exceed payments. Allocate rounding cumulatively (see `TestPartialRefundsAllocateRoundingWithoutExceedingLineTotal`).
- Cash is taken only on an `OPEN` shift. Payments belong to the shift that received the money, refunds to the shift that paid out. One register has at most one open shift.

## Status flows

- Customer refund: `REQUESTED → APPROVED → COMPLETED`, or `REJECTED`/`VOID`. Restock is retail-only and returns to the original sale location.
- Supplier return: `REQUESTED → APPROVED → SHIPPED | DESTROYED → SETTLED`. `EXPIRED` needs a `QUARANTINE` source location; `DESTROYED` is only for `EXPIRED`.
- PO: `ORDERED → PARTIAL → RECEIVED`. Transfer: `SENT → PARTIAL → RECEIVED`. Adjustment: `POSTED`.
- Transfers between outlets of one division work only when the destination outlet has an active stock item with the same `code` and `base_unit_code`. `SendTransfer` resolves it, stores `to_stock_item_id`, and `TRANSFER_RECEIPT` posts against that item. There are no internal sales between divisions.

## Migrations

- Forward-only. POS schema migrations are listed in `database/migrations/pos_registry.go` with `NoTransaction: true` because they run DDL. Add new ones with a dated name and register them.
- Keep composite foreign keys that pair `division_id` with `outlet_id` or location. Add `CHECK` constraints for statuses and quantities, matching the existing style.
- Run `go run . migrate:status` after changing migrations; the dev database is `bakulkiye_db`.

## Tests

- Feature tests live in `tests/feature/` (`transactions_test.go`, `master_test.go`, `pos_schema_test.go`, `table_prefix_test.go`) and use `tests.New(t)`.
- Seed data through `tests/internal/posfixture` (demo accounts, demo POS data). Reuse it instead of inserting raw rows.
- Cover each new flow with: the happy path, scope denial (other division or outlet), insufficient stock or invalid status, and no double posting on retry.
- `tests/architecture/backend_test.go` enforces layer imports; fix violations in the owning layer.

## Not built yet

Kitchen tickets, tables and split bills, promotions and taxes, customer master, multiple barcodes per variant, versioned recipes, batch/expiry tracking, payables and formal credit notes. Do not assume they exist; check the guide before designing around them.
