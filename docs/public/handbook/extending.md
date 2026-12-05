# Add an application module

Use a standalone page when a view only needs a URL and a drawer link. Use an application module when the feature has its own backend endpoints, permissions and Vue views. Skeleton’s Directory and Projects modules illustrate the second approach. Administration uses the same contract from a separate repository.

This walkthrough adds a small **Bulletin** module with one protected page. It is an example you can build, outside the default set of installed features.

## How startup works

| Stage | What Skeleton does |
|---|---|
| Load | `main.go` reads configuration and initializes Gomnium’s server and infrastructure. |
| Prepare | The `migrate` command applies ordered histories. `seed` and `serve` check that required histories are ready. |
| Assemble | `internal/auth` prepares authentication and authorization. `modules.go` installs matched-route authentication, the endpoint guard and the selected applications. |
| Mount | Each enabled module registers routes. After all mounts, the optional finish callbacks finalize bindings and build grids. |
| Synchronize | Skeleton registers permission definitions and endpoints, synchronizes pages, initializes translations and starts serving. |
| Render | Vue restores the session, matches authorized applications to bundled modules, loads the saved menu and renders the selected view. |

An installed module must have a unique ID matching `^[a-z][a-z0-9-]*$` and a positive API version. The Go and Vue ID and version must agree. Adding a name to the configuration cannot download or install code.

## 1. Register a protected endpoint

Create `modules/bulletin/module.go` in Skeleton. Declare the permission and use it separately on the page and the endpoint. The host still applies its endpoint guard.

```go
package bulletin

import (
    "github.com/gomnium/gomnium/application"
    authorization "github.com/gomnium/gomnium/auth/middleware/rbac"
    "github.com/gomnium/gomnium/controller"
    "github.com/gomnium/gomnium/router"
    "github.com/gomnium/gomnium/server"
)

const Read = "bulletin:read"

func Module(s *server.Server, acl *authorization.Adapter) application.Plugin {
    return application.Plugin{
        ApplicationOwned: true,
        Entry:            application.Entry{ID: "bulletin", API: 1},
        Permissions:      map[string]string{Read: "Read the bulletin."},
        AnyPermission:    []string{Read},
        Pages: []application.Page{
            {ID: "home", Title: "Bulletin", Permission: Read, MenuIcon: "folder"},
        },
        Mount: func() (func() error, error) {
            group, err := s.Router().SecureGroup("/api/bulletin")
            if err != nil {
                return nil, err
            }
            handler := controller.Action(func(c *controller.Context) error {
                return c.JSON(200, map[string]string{"message": "Bulletin is ready."})
            })
            options := acl.Protect(router.RouteOptions{Name: "bulletin.summary"}, Read)
            return nil, group.GET("/summary", handler, options)
        },
    }
}
```

In the root `modules.go`, import `github.com/gomnium/skeleton/modules/bulletin` and add `bulletin.Module(app, securityRuntime.Authorization)` to the `installed` slice inside `register`. The route has no API-key access tag. It uses the browser authentication path.

## 2. Bundle the Vue view

Create `frontend/modules/bulletin/Bulletin.vue`. The host supplies a same-origin client and scopes the page selection to its owning module.

```vue
<script setup lang="ts">
import { onMounted, onScopeDispose, ref } from 'vue'
import { VAlert } from 'vuetify/components'
import { type ApplicationViewProps, messageOf } from '@gomnium/vue'

const props = defineProps<ApplicationViewProps>()
const message = ref('')
const error = ref('')
const request = new AbortController()
onScopeDispose(() => request.abort())

onMounted(async () => {
  try {
    const data = await props.client.request<{ message: string }>(
      '/api/bulletin/summary', { signal: request.signal }
    )
    if (!request.signal.aborted) message.value = data.message
  } catch (cause) {
    if (!request.signal.aborted) error.value = messageOf(cause)
  }
})
</script>

<template>
  <VAlert v-if="error" type="error">{{ error }}</VAlert>
  <p v-else aria-live="polite">{{ message || 'Loading…' }}</p>
</template>
```

In `frontend/modules.ts`, add this definition before `installed`. The file already imports the needed symbols. Append `bulletinPlugin` to the `installed` array.

```ts
const bulletinPlugin: ApplicationPlugin = {
  id: 'bulletin',
  api: 1,
  view: defineAsyncComponent(() => import('./modules/bulletin/Bulletin.vue')),
  navigation: () => ({
    title: 'Bulletin',
    icon: mdiFolderOutline,
    items: [{ id: 'home', title: 'Bulletin', icon: mdiFolderOutline }]
  })
}
```

## 3. Enable the module and grant access

1. Add `"bulletin"` to the existing `plugins` array in `config/config.json`. Keep Administration enabled to manage access.
2. Rebuild the frontend and restart the Go app. On an existing installation, registering a new permission or endpoint does not automatically grant it to existing roles.
3. In **Administration → Roles**, grant the intended role the Bulletin page and the `GET /api/bulletin/summary` endpoint. In **Other permissions**, enable `bulletin:read` if the role does not inherit it. See [Roles and permissions](roles.md) for direct and inherited access.
4. Reload the workspace. The default page path is `/bulletin/home`. Check that it displays **Bulletin is ready.**
5. Repeat with a role without the endpoint grant. A direct signed-in request must be denied. Remove the page grant and reload to check that the page disappears as well.

If you add a second language, move the displayed labels into [translation keys](translations.md). If you only need a page, follow the [About page example](navigation.md) instead.

## Add a grid, a write action or a dashboard check

| Task | Starting point in Skeleton | What to supply |
|---|---|---|
| Read-only grid | `modules/projects/module.go` and `routes.go` | Controller descriptors, schema and query routes, an authorized data source and a details binding. |
| Editable grid | `modules/directory/employees_grid.go` and `employees_write.go` | Explicit allowed inputs, field checks, relation assignments, validation and transaction logic. |
| Custom grid presentation | `frontend/modules/directory/EmployeeGrid.vue` | A status cell and a delete confirmation message. The standard grid page reads the resource and edit controls from the server. |
| Dashboard finding | `modules.go` and `plugins/administration/backend/attention.go` | An `AttentionCheck` with a unique ID and an evaluator. Return no finding while healthy. Use a public title key, safe details and an optional site-relative path. |

For an email input on a string field, add `grid.FieldOptions{ID: "email", Component: "email"}` to the grid configuration. The editor uses the hint for create and update. The write handler still validates the address.

The `internal/gridkit` helper uses Skeleton’s model descriptors, `/api` prefix and API-key access tag. Review those choices before reusing it for another module. Declare sensitive fields and business policy explicitly. See the [grid API](grid-api.md) for concrete transport examples.

## Verify a change

Test the module enabled, disabled and alongside other modules. Confirm that Go and Vue agree on the API version, that an unauthorized user cannot call the handler directly and that changing a URL preserves the intended grants. Run the checks in [Build, test and deploy](operations.md).
