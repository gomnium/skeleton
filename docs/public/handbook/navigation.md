# Publish pages and organize navigation

Use **Administration → Routes** to give a page a URL, **Roles** to control who can open it, and **Navigation** to put it in a drawer. These settings apply across the installation. Each signed-in user sees the entries their account can use.

| What you want to change | Where to go |
| --- | --- |
| The name or URL of a page | **Routes** |
| Which roles can open the page or use its backend operations | **Roles** |
| The name, icon or order of a drawer on the left rail | **Navigation → Drawer settings** |
| A link, group, heading or divider inside a drawer | **Navigation → Edit navigation points** |

If the page already exists and you want a second shortcut, add another link to it. You can use the same route in several drawers without creating another page or grant.

## Publish the About page

Skeleton includes an About component in the frontend build. To make it available to a team, register it, grant access and add a link.

1. Open **Routes**. Search the **URL** column for `/pages/about`. If the route already exists, use that row and skip to the role grant.
2. Choose **Add frontend route**. Enter `About` as the **Name** and choose **Component file** as the **Page type**.
3. Enter `pages/About.vue` as the **Component file** and `/pages/about` as the **URL**. Select **Save**.
4. Open **Roles**, edit the intended role and choose **Frontend routes**. Find `/pages/about` and enable **Grant**. Check **Inherited from** if the role already has access through a parent.
5. Open **Navigation**. On the drawer you want to use, choose **Edit navigation points**. Find `/pages/about`, click it to add a link and select **Save**.
6. Reload the workspace as a user of that role. Open the new link and check for **About Gomnium Skeleton**.

A new route starts without a role grant or drawer entry. You may need to grant your own role access to test it. A user with access can also open the URL directly.

## Choose a page type

| Page type | What to select |
| --- | --- |
| **Component file** | Enter a bundled file under `pages/`, relative to `frontend/`. Files can end in `.vue` or `.page.ts`. Match the spelling and case exactly. |
| **Grid** | Choose a **Grid data source** reported by the server. Leave **Custom grid view** empty to use the standard grid, or choose a bundled view written for that grid. |

The component file field refers to the frontend build. You cannot upload a file through this form. To use a new component, include it in the build and deploy that build first.

For a grid page, access to the URL and access to the records are separate. Check the role’s backend routes, grid permissions and permitted actions. A custom screen can provide forms or controls that the generic grid cannot reproduce. For user management or API keys, link to the built-in Administration page to retain its full workflow.

## Inspect or rename a route

Open **Routes** and use the quick filters to narrow the list by type, name, URL, method, access, origin, provider or description.

- **Frontend** rows describe pages. Use the pencil to change the name or URL. A built-in page keeps its original component. A custom page can use another available component.
- **Backend** rows describe registered HTTP operations. The list shows the method, path and whether the route is public or secure. These rows are read-only. Use **Roles → Backend routes** to change grants.

Keep a standalone page under `/pages/`. A built-in page must stay under its application prefix, such as `/directory/`. Use lowercase letters, digits, underscores and hyphens in path segments. Separate segments with a single slash. The URL must be unique and cannot end with a slash. A page name is required.

Editing a URL keeps the page’s existing grant and drawer links. Review the link labels separately, especially if you gave them custom names. Update shared bookmarks to the new URL. The original built-in path can still resolve, but custom URLs have no automatic history of previous names.

## Create a drawer

1. Open **Navigation** and choose **Add drawer**.
2. Enter a **Drawer name** and a nonnegative **Rail position**. Lower positions appear earlier. The default is 100.
3. Choose **Drawer icon**. Search by name, browse the results and select an icon. Use **Clear icon** to remove a custom choice.
4. Select **Save**, then choose **Edit navigation points** on the new row to add pages.

The drawer list shows each drawer’s origin, number of entries and rail position. Use the quick filters to find an application, plugin or custom drawer. An empty drawer stays in the editor but does not appear in a user’s rail.

## Build the menu inside a drawer

The editor has a list of frontend routes, a layout and settings for the selected entry. **Find a route** searches page names and URLs. **Used in** shows existing placements. **Unused only** hides routes already used in any drawer, including your current draft.

| Entry | Behavior |
| --- | --- |
| Link | Opens a required frontend route. You can give the link its own label and icon. |
| Group | Expands to show children. An optional route lets the group itself open a page. |
| Heading | Labels a section without opening a page. |
| Divider | Separates sections visually. |

To put Employees and Departments under a single group, follow these steps.

1. Add a **group** and enter `People` as its **Navigation label**.
2. Select the group and click **Employees** in the route list. Select the group again and add **Departments**. If they are already in this drawer, move the existing entries instead.
3. Drag an entry above or below another entry, into a group or to the end of the drawer. For precise placement, use **Parent group**, **Move up** and **Move down**. Choose **None** for the top level.
4. Select a link to change its **Frontend route**, **Entry icon** or label. Changing a built-in label replaces its translated text with the entered wording.
5. Select **Preview** and expand the group to check the order. Use **Edit layout** to return, then select **Save**.

**Preview shows the draft layout.** It does not simulate a particular role. In the live drawer, inaccessible links disappear. A group can stay visible if it has accessible children. Empty sections may disappear too.

To remove a group, move or remove its children first. **Remove entry** changes the draft. **Save** applies it. **Discard changes** reloads the saved layout. The editor’s **Back** button asks before discarding unsaved navigation points. When you switch pages or go back or forward within the workspace, choose **Keep editing** to stay with the draft or **Discard changes** to leave. Save before closing or reloading the browser.

## Restore or remove a drawer

| Origin | Available action |
| --- | --- |
| Application | Edit drawer settings or navigation points. The editor offers no delete or plugin reset action. |
| Plugin | **Restore plugin defaults** replaces the customized drawer name, icon, position and entries with the plugin’s defaults. |
| Custom | **Delete drawer** removes the drawer and all its navigation entries. |

Review the confirmation carefully. Restoring or deleting a drawer affects everyone who uses it. The underlying routes and role grants remain. To revoke page access, change the grant in [Roles](roles.md).

## Delegate access to the editor

An account can inspect navigation without permission to change it. In **Roles**, grant the **Navigation** frontend page and the relevant backend methods for `/api/administration/navigation`. Use the extra permissions below to choose which controls appear.

| Task | Backend method | Additional permission |
| --- | --- | --- |
| Inspect the drawer list | `GET` | None |
| Add, move, rename or remove links and other entries | `GET` and `POST` | `navigation:edit-points` |
| Create, configure, delete or restore drawers | `GET` and `POST` | `navigation:manage-drawers` |

The read-only menu is served by Skeleton at `GET /api/administration/menu` even with Administration disabled. It uses the same frontend page grants as `GET /api/auth/me`. Existing menu endpoint grants and revocations still apply. A browser user needs no editor permission to read their own menu.

Grant both editor permissions if someone needs to create a drawer and fill it. Editing **Routes** or **Roles** also requires the corresponding page and backend grants and `policy:manage`.

## Troubleshoot a missing link or failed save

- **A route is missing from the editor** — Turn off **Unused only**. Check that the route is saved and its application or plugin is installed.
- **A link appears in Preview but disappears after sign-in** — Check the role’s frontend grant and any required permission on the page. Reload the affected user’s workspace after changing grants.
- **A page opens but its actions fail** — Check the underlying backend methods and resource permissions. Adding a link leaves these unchanged.
- **Another editor changed the drawer** — Note your intended changes, reload the current layout and reapply them. A conflicting save cannot overwrite the newer layout.
- **A large layout fails to save** — The navigation request includes both the previous and proposed layout and has a 1 MiB size limit. Split a larger menu across drawers.

[Handbook](index.md) · [Workspace](workspace.md) · [Roles](roles.md)
