# Architecture

One Go server serves the bundled Vue interface and the PostgreSQL-backed API. The host owns sign-in, language selection and the navigation drawers. Directory, Projects and Settings each contribute an application to the left rail.

| Component | Where to make a change |
| --- | --- |
| Gomnium Go framework | Shared authentication, authorization, routing, grids and locale publication belong in the framework. |
| Gomnium Vue | Shared grid controls, form presentation and the application shell belong in the Vue library. |
| Skeleton | The host assembles the plugins, selects their order in `config.json`, and supplies sample domain models and their permissions. |
| Monitor | The Settings dashboard, scheduler views and health checks are released together in the [Monitor plugin](https://github.com/gomnium/plugin-monitor). |

## Enable an application

The order of the `plugins` array in `config.json` determines the order of installed applications. To run Settings alone, set the array to `["settings"]` and restart the host. The server mounts enabled routes, enforces their permissions and reports visible applications in the session. The Vue host matches each reported ID and API version to its installed frontend.

Adding a new plugin requires its Go factory, Vue adapter and RBAC grants. Enabling an already installed plugin only requires configuration and a restart. The [application plugins guide](https://github.com/gomnium/skeleton/blob/main/PLUGINS.md) covers registration, version compatibility and upgrading the pinned Monitor submodule.

## Follow a grid request

Open **Directory → Employees**. Its Vue grid sends the selected filters and sort order to the Go API. The server checks access to the resource, operation and fields before returning the result. For example, salary visibility and salary sorting have separate grants. The [application README](https://github.com/gomnium/skeleton/blob/main/README.md) documents those grants and how to build and verify changes.

For known framework limits, see the [framework issue register](https://github.com/gomnium/skeleton/blob/main/FRAMEWORK_ISSUES.md). The [verification record](https://github.com/gomnium/skeleton/blob/main/VERIFICATION.md) distinguishes tested behavior from outstanding checks.
