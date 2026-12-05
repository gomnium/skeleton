# Architecture

One Go server serves the bundled Vue interface and the PostgreSQL-backed API. The host owns sign-in, language selection and the navigation drawers. Directory, Projects and Administration each contribute an application to the left rail.

| Component | Where to make a change |
| --- | --- |
| Gomnium Go framework | Shared authentication, authorization, routing, grids and locale publication belong in the framework. |
| Gomnium Vue | Shared grid controls, form presentation and the application shell belong in the Vue library. |
| Skeleton | The host assembles the plugins, selects their order in `config/config.json`, and supplies sample domain models and their permissions. |
| Administration | User and session management, monitoring dashboards, scheduler views and health checks are released together in the [Administration plugin](https://github.com/gomnium/plugin-administration). |

## Enable an application

The order of the `plugins` array in `config/config.json` determines the order of installed applications. To run Administration alone, set the array to `["administration"]` and restart the host. The server mounts enabled routes, enforces their permissions and reports visible applications in the session. The Vue host matches each reported ID and API version to its installed frontend.

Adding a new plugin requires its Go factory, Vue adapter and RBAC grants. To enable installed code, update configuration and restart. Confirm that the intended roles have the required page and endpoint grants. The [application plugins guide](plugins.md) covers registration, version compatibility and upgrading the pinned Administration submodule.

## Follow a grid request

Open **Directory → Employees**. Its Vue grid sends the selected filters and sort order to the Go API. The server checks access to the resource, operation and fields before returning the result. For example, salary visibility and salary sorting have separate grants. See the [grid API](handbook/grid-api.md) for request examples, [roles](handbook/roles.md) for access checks and [adding a module](handbook/extending.md) for a Go and Vue walkthrough.
