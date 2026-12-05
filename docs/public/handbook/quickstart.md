# Run Skeleton locally

Sign in as an employee, open the employee grid, then switch to an administrator. You’ll see how the same application changes its columns, actions and navigation according to the signed-in user’s grants.

Choose one setup. Each uses its own database unless you point it at an existing one.

| Setup | Best for | Browser address |
| --- | --- | --- |
| macOS launcher | A private PostgreSQL instance and generated demo passwords | `http://127.0.0.1:5173` with live reload or `http://127.0.0.1:8080` with built assets |
| Existing PostgreSQL database | Running the Go and Vue projects from source | `http://127.0.0.1:8080` or `http://127.0.0.1:5173` with Vite |
| Docker Compose | Running the packaged Linux application and PostgreSQL | `http://127.0.0.1:8080` |

Use an isolated development database. The demo seed creates users with known roles, including an administrator. For an empty application with one operator, follow [the first-operator procedure](operations.md#provision-the-first-operator).

## Get the application

For a fresh checkout, open a terminal in the directory where you want to keep the repositories and run

```sh
git clone https://github.com/gomnium/skeleton.git
cd skeleton
```

If you already have a workspace, open the existing `skeleton/` directory. Run the commands below from there. Source builds use `../gomnium/`, `../vue/` and the nested `plugins/administration/` checkout. A separate sibling `plugin-administration/` is outside the build.

## Start on macOS

Install Homebrew and make sure Git and Make are available. For a fresh checkout, run

```sh
./Start-Gomnium.command --dev
```

The launcher sets up missing sources, installs missing Go, Node 22 and PostgreSQL 18 tools through Homebrew, and builds both sides of the application. It starts PostgreSQL on a private socket, runs migrations, seeds the demo on first use and opens the browser when the app is ready.

If you are editing the repos, use the workspace mode. It keeps the current dependency checkouts, including the Administration submodule.

```sh
./Start-Gomnium.command --dev --workspace
```

With `--dev`, Vite serves the browser at `http://127.0.0.1:5173` and Air rebuilds the Go server. To use the built frontend, omit `--dev`. Double-clicking `Start-Gomnium.command` in Finder also runs the built frontend.

**Sign in.** The launcher shows the generated `employee` and `administrator` logins on the local sign-in page. For `manager`, open the private `manager.password` file in `~/Library/Application Support/Gomnium Skeleton/local-dev/`. Keep the sign-in screen and password files private.

**Stop.** Press **Ctrl+C** in the launcher terminal. It shuts down the app and its private PostgreSQL instance. The data and password files survive restarts.

If port 8080 is occupied, use `GOMNIUM_MAC_PORT=8081 ./Start-Gomnium.command --dev --workspace` in an existing workspace. The browser stays on 5173 in development mode.

## Use your own PostgreSQL database

Use Go 1.27, Node 22.12 or later, npm, Git, Make and an empty PostgreSQL 18 database. The application creates its tables in the database you supply.

On a fresh checkout, run `make deps`. It initializes the pinned Administration submodule and fetches missing sibling repositories. Skip this step when working with an already prepared set of local revisions.

Create a private environment file if you don’t already have one.

```sh
umask 077
cp -n .env.example .env
```

Edit `.env` locally. Set `DATABASE_URL` and choose three different passphrases, each 15–1,024 bytes long. Set `GOMNIUM_DEMO_EMPLOYEE_PASSWORD`, `GOMNIUM_DEMO_MANAGER_PASSWORD` and `GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD`. The example contains no working application passwords. Keep the file out of version control.

Build the frontend, then load your own trusted `.env` file in a Bash or Zsh shell. Run each command only after the previous one succeeds.

```sh
make frontend
set -a
. ./.env
set +a
go run . migrate
go run . seed
unset GOMNIUM_DEMO_EMPLOYEE_PASSWORD GOMNIUM_DEMO_MANAGER_PASSWORD GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD
go run . serve
```

Open `http://127.0.0.1:8080`. Press **Ctrl+C** to stop Go. Your independently managed PostgreSQL server keeps running. On subsequent starts, export the database and origin settings and run `go run . serve`. Apply pending migrations before serving an updated checkout.

For live reload, stop the standalone server, set `GOMNIUM_ORIGIN=http://127.0.0.1:5173` in `.env`, then run `make dev-api` and `make dev-ui` in separate terminals. Open `http://127.0.0.1:5173`. Stop both terminals with **Ctrl+C**. Restore the original origin when you return to the built frontend.

## Use Docker Compose

Follow [the Compose setup](operations.md#start-a-fresh-compose-demo) to build an image, migrate PostgreSQL and seed the database before the first start. Compose doesn’t generate demo passwords. Source and image builds can use different dependency revisions, so check the image pins if a source build works and a container build fails.

## Compare the demo roles

On a fresh seed, the directory has 100 employees, 8 departments and 20 projects. The demo usernames match the role names unless you changed the login variables.

| Login | What to try |
| --- | --- |
| `employee` | Browse Employees, Departments and Projects. Open an employee’s details and check that Salary and the write actions are absent. |
| `manager` | Open the same employee. Salary is visible. Salary filtering, sorting and employee writes remain unavailable. |
| `administrator` | Create or edit an employee, change project assignments, filter by salary and open Administration. |

Use the account menu to sign out before switching users. For a longer walkthrough, see [the workspace](workspace.md), [Directory and Projects](directory.md) or [monitoring](monitoring.md).
