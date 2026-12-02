# Getting started

## Run with Docker

Clone the repository and run `docker compose up --build -d --wait app` from its root. Open http://127.0.0.1:8080. The [Compose guide](https://github.com/gomnium/skeleton/blob/main/CI_CD.md) explains how to seed development accounts and rebuild a selected revision on a private host.

## Run the application on macOS

From a terminal, clone Skeleton and start its development launcher.

```sh
git clone https://github.com/gomnium/skeleton.git
cd skeleton
./Start-Gomnium.command --dev
```

The launcher fetches missing sibling checkouts, uses Homebrew to install build prerequisites, and prepares a local PostgreSQL database with sample records. It starts the Go API and Vue development server, then opens `http://127.0.0.1:5173`. Sign in as `administrator` using the password-copy command printed in the terminal. The launcher preserves demo data and passwords between runs. Press Ctrl+C in its terminal to stop.

To try the bundled interface, run `./Start-Gomnium.command` without arguments. Its default address is `http://127.0.0.1:8080/`. For manual setup, sibling checkout layout, database initialization and the browser test commands, follow the [application README](https://github.com/gomnium/skeleton/blob/main/README.md).

## Try the starter

1. Open **Directory → Employees**. Enable **Quick filter** and enter a last name or a birth date range. Open a record to see its details.
2. Sign in as `employee` or `manager` to compare field visibility and available actions. The [permissions matrix](https://github.com/gomnium/skeleton/blob/main/README.md#authentication-and-permissions) explains the differences.
3. With access to **Settings**, open **Dashboard** to inspect database connections, cache metrics and scheduled jobs. Open **Scheduler** to inspect individual jobs.
4. Use the globe in the application bar to switch language. Public message catalogs come from the backend locale publication.

Read the [architecture guide](architecture.md) to trace how the host loads these applications.
