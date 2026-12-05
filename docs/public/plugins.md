# Application plugins

One host owns authentication, locale selection, the application bar, and the two
drawers. A plugin supplies one left-rail application and owns its pages and
server routes. The rail and backend use the order of the `plugins` array in
`config/config.json`. For an Administration-only deployment, use `"plugins": ["administration"]`. Existing hosts may also use the former `settings` configuration entry.
Rebuild after installing new code and restart after changing configuration.

```mermaid
flowchart TD
  Install["Compile installed Go plugins"] --> Registry["Resolve configured IDs"]
  Config["plugins in config/config.json"] --> Registry
  Registry --> Routes["Mount enabled routes and run their authorization"]
  Registry --> Session["Project visible IDs and API versions into the session"]
  Views["Bundle installed Vue plugins"] --> Host["Vue application host"]
  Session --> Host
  Host --> Rail["Build the left rail and each plugin menu"]
  Rail --> Page["Load the selected plugin view"]
```

## Adding an application

1. Give the plugin a stable lowercase ID such as `mail`. Its Go factory returns
   an `application.Plugin` with that ID, a positive API contract version, the
   permissions that make it visible, and a mount function. Mount secure endpoints
   with their own authorization. Use the optional finish callback for operations
   that need all routes registered. Return startup errors to the host.
2. Export a Vue `ApplicationPlugin` with the same ID and contract version. Its
   navigation function supplies localized items, headers and dividers. Its view
   receives `page`, `client`, and `session`, and can emit `select` with a local page
   ID. Two plugins can both call a page `home`. The shell scopes page selection
   by plugin. A missing or incompatible frontend shows a compatibility warning.
3. Install both packages. Register the Go factory in the application composition
   root and the Vue export in `frontend/modules.ts`. Add the ID to the
   config array, define RBAC grants, and publish its messages. Existing installed
   plugins can subsequently be enabled, reordered, or disabled through config.
4. Verify the single-plugin configuration, the combined deployment, and direct
   HTTP access as authorized and unauthorized users.

## Package ownership and updates

The [Administration plugin](https://github.com/gomnium/plugin-administration) ships the Administration application. Its Go backend, catalogs, Vue views and tests share one revision pinned by the `plugins/administration` submodule. Run `make deps` after checkout. To upgrade, check out the desired plugin release in the submodule, update `ADMINISTRATION_REVISION` in `internal/tooling/framework-revision.env` to the same SHA, commit the new submodule pointer, and run the skeleton pipeline. Hosts import its `backend` Go package and `@gomnium/plugin-administration-vue` adapter. Directory and Projects are
examples owned by the skeleton. Their Go adapters live in
`modules/<id>/`. Register them in `modules.go` and `frontend/modules.ts`.
The employee form owns its authorized project lookup even when the separate
Projects application is disabled.

Applications can contribute live health checks to **Administration → Dashboard → Attention needed**. Register a `administration.AttentionCheck` with the Go plugin and publish its message key. See [Contribute to Attention needed](https://github.com/gomnium/plugin-administration/blob/ce6d55be7157a5b4af03ab43d385e4a3ca6ae442639c03c0aa2b94d17c474fea/README.md#contribute-to-attention-needed) for a personal library sync example.

A separately released plugin can put `backend/` and `frontend/vue/` under one
repository and publish both under the same release tag. Pin the Go module and npm
package in the consuming build. The integer `api` represents compatibility
between the two halves and changes for a breaking contract change. Compatible
patch releases keep the same integer. Review upgrades together in a merge request.
An additional frontend such as React can implement the same backend contract.

An ordinary Gomnium app can still mount routes and render a grid or layout
directly. A host using the plugin registry can enable one plugin, several, or
none. Disabling a plugin removes its routes and navigation on restart and keeps
its stored data. Schema migrations, retention and role grants remain explicit
deployment operations. The skeleton uses a shared Directory database schema.
