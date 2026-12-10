# How to Run Bathi

Step-by-step guide to run Bathi on your own machine.

## 1. Requirements

| Tool | Notes |
|---|---|
| Go | Version required by `go.mod` |
| Node.js and npm | For the Vite frontend |
| MariaDB 11.8 or newer | Running locally, for example on `127.0.0.1:3306` |

## 2. Get the code and install dependencies

```sh
npm install
go mod download
```

## 3. Configure the environment

```sh
cp .env.example .env
```

Open `.env` and set at least:

```ini
APP_URL=http://localhost:8000
DATABASE_URL=mariadb://USER:PASSWORD@127.0.0.1:3306/DATABASE_NAME
MAIL_MAILER=log
```

- Create the database first (an empty one is fine), for example `CREATE DATABASE bathi;`.
- Leave `MAIL_MAILER=log` for local work. Login codes (OTP) are then written to the application log instead of being emailed.
- `.env` holds secrets. Never commit it.

Generate the application key:

```sh
go run . key:generate
```

## 4. Create the tables

```sh
go run . migrate
```

Useful variants:

| Command | What it does |
|---|---|
| `go run . migrate:status` | Shows which migrations have run |
| `go run . migrate:fresh` | **Drops every table** and migrates again. Local development only. |

## 5. Add starting data

Choose one.

**Demo data (recommended for trying the app)**

```sh
go run . db:seed
```

This creates demo accounts plus three divisions (F&B, minimarket, vape store) with outlets, products, prices, stock, and sample transactions. It only runs in local and testing environments. To seed one part: `go run . db:seed demo-accounts` or `go run . db:seed demo-pos`.

**Clean installation (no demo data)**

```sh
go run . auth:bootstrap-super-admin
```

It asks for the details of the first super admin.

## 6. Start the application

### Development (recommended)

```sh
npm run dev
```

This starts two processes together:

- the Go server with automatic reload on code changes (Air), and
- the Vite dev server for the frontend.

Open <http://localhost:8000>.

Run them separately if you prefer:

```sh
npm run dev:server    # Go server with reload
npm run dev:vite      # frontend
```

### Without the dev server

```sh
npm run build
go run . serve                    # default address
go run . serve --port 8080        # custom port (also: --host)
```

`npm run build` writes the compiled frontend to `public/build/`. Rebuild after changing anything under `resources/js`.

## 7. Sign in

Open `/login` and enter an email address. The app sends a one-time code (OTP) by email.

With `MAIL_MAILER=log`, **read the code from the terminal where the server is running** (the application log on stderr).

Demo accounts (after `db:seed`):

| Role | Email |
|---|---|
| Super admin | `superadmin@bathi.test` |
| Admin | `admin@bathi.test` |
| Stock | `stock@bathi.test` |
| Cashier, F&B | `cashier@bathi.test` |
| Cashier, minimarket | `sales@bathi.test` |
| Cashier, vape store | `vape-sales@bathi.test` |

Start with the super admin to see every division. Sign in as a cashier to see what an outlet sees.

## 8. Try the main flow

1. Sign in as `superadmin@bathi.test`.
2. Open **Data master** and pick a division and outlet.
3. Add a category, a stock item, a product, a variant, a price, and (for retail) link the stock item. The guides in `docs/` list every field:
   - `docs/panduan-produk-retail.pdf`
   - `docs/panduan-produk-fnb.pdf`
4. Add opening stock through a purchase receipt or a stock count (**Transaksi**).
5. Sign in as that outlet's cashier, open a shift, and make a sale.

## 9. Checks and tests

```sh
go test ./...          # backend, feature, and architecture tests
go vet ./...
gofmt -l .             # lists files that need formatting
npm run types:check    # TypeScript
npm run check          # lint and format (npm run check:fix to apply fixes)
```

## Troubleshooting

| Problem | What to check |
|---|---|
| `Access denied` or cannot connect to the database | `DATABASE_URL` user, password, host, port, and that the database exists |
| Unknown tables or columns | Run `go run . migrate`, or `go run . migrate:fresh` on a disposable local database |
| No OTP email arrives | With `MAIL_MAILER=log`, read the code in the server terminal |
| Page looks unstyled or blank | Make sure `npm run dev:vite` is running, or run `npm run build` and use `go run . serve` |
| Port 8000 already in use | Stop the other process, or use `go run . serve --port 8080` and update `APP_URL` |
| `db:seed` refuses to run | Demo seeders only run when `APP_ENV` is `local` or `testing` |
| Stale build in `public/build` | Delete `public/build` and run `npm run build` again |
| Blank page after stopping the Vite dev server | Delete the leftover `public/hot` file |

List all available commands with `go run . list`, and routes with `go run . route:list`.
