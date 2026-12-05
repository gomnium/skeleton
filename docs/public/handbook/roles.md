# Roles and permissions

Use **Administration → Roles** to decide which pages an account can open, which requests it can make and which fields it can read or change. In Skeleton, managing roles requires `policy:manage`, access to the Roles page and the relevant backend routes.

**To restrict access, change the actual grants.** The separate field review table records **Allow** and **Deny** decisions for review and preview. Those decisions do not change API access. Its **Required** checkboxes do affect supported writes.

## Understand direct and inherited grants

An account receives permissions from each role assigned to it and from those roles’ parents. An unchecked direct grant can still be effective through a parent or a second assigned role. Check **Inherited from** before changing a grant.

In the seeded Skeleton demo, **Manager** inherits **Employee** and **Administrator** inherits **Manager**. Employee can read ordinary employee fields. Manager adds salary visibility. Administrator also gets salary filtering and sorting, employee writes and administration rights.

Changing a parent affects every role that inherits from it. Before removing your own administrative access, check that another authorized administrator can still reach Roles and save changes.

## Create, edit or delete a role

1. Select **Add role**. Enter a **Name** and optionally choose **Inherits from**. Select **Save**. The server generates a stable role key.
2. Use the pencil on the new row to open the permission editor. To change or remove its parent, select or clear **Inherits from**, then select **Save parent**. A role cannot inherit from itself or a descendant.
3. Configure grants using the four tabs below. Return to the role list to check **Assigned accounts** and **Field review**.

**Assigned accounts** counts direct assignments, including service accounts. It excludes accounts that inherit the role through a child. Creating a role assigns it to nobody. [Service accounts](service-accounts.md) can select a role at creation. [Human account assignments](accounts.md) currently require the host application.

To delete a role, first remove its direct account assignments and change the parent of any child roles. Then use the trash icon and confirm. The server refuses deletion while the role is in use. The role editor has no rename control.

## Configure access

| Tab | What to change | When it takes effect |
|---|---|---|
| Backend routes | Filter by endpoint, description, allowed methods or inherited grants. Select methods for a path. Grid routes also identify an operation, such as **POST query**. | Closing a changed selector saves the direct methods for that path. **Allow all** and **Allow none** save immediately. |
| Frontend routes | Find a page by application, title or URL. Check **Grant** and review **Required permission** and **Inherited from**. | Each checkbox saves immediately. A page grant does not authorize the page’s API requests. |
| Grids | Choose a Grid. Grant access and actions, inspect registered exports, then expand **Field permissions enforced by the API**. | Grant checkboxes save immediately. Actions and fields grouped under one permission change together. |
| Other permissions | Grant named capabilities that are outside the route and Grid lists. Check the description and inherited sources. | Each grant saves immediately. |

**Allow none** removes direct methods on the selected path. Inherited grants remain effective. The **Grids** selector lists Grids for which the role or a parent grants a backend route or resource read access. If the selector is empty, start in **Backend routes**.

## Give a role read-only employee access

Use the seeded **Employee** role as a working example. To configure another browser role, check each layer in order.

1. In **Backend routes**, find `/api/employees/grid/{grid...}`. Select **GET schema** and **POST query** to load the table. Add **GET record** for details. Close the selector to save.
2. In **Frontend routes**, grant **Directory → Employees**.
3. In **Grids → employees**, grant `employees:read` for access and details. Expand **Field permissions enforced by the API** and grant `employees.data:read` for ordinary fields.
4. If the role also needs department or project data, check the related Grids. `departments:read` covers department access and ordinary department fields. Projects use both `projects:read` and `projects.data:read`. Inaccessible selectors are omitted from the employee schema. The employee table still loads.
5. Leave salary and write grants off. Check parent roles and the account’s other assignments for these grants.
6. Sign in as the affected user. Verify that the table and details open, salary is absent and write actions are unavailable.

For a new browser role, also check the shared endpoints, including `GET /api/auth/me` for the session and `GET /api/administration/menu` for configured drawers. Changing the drawer layout or hiding a link leaves API grants unchanged. See [HTTP routes](http-routes.md) for callable paths.

## Upgrade existing department grants

Skeleton migration `migrations/00004_department_read.sql` makes `departments:read` cover ordinary department fields. It checks every role that grants `departments:read` directly. If that role has no direct or inherited `departments.data:read` grant, the migration stops and names the role. A grant from another role assigned to the same user does not satisfy this check.

1. In the previous version, inspect the named role and its children. If they should be able to read department fields, explicitly grant `departments.data:read` to that role. Otherwise remove its direct `departments:read` grant.
2. Run `go run . migrate` in the upgraded Skeleton checkout. If the migration names another role, review it the same way.
3. After the upgrade, check access with an affected account. Endpoint and page grants still apply.

The retired `departments.data:read` assignments are preserved for audit and rollback. They no longer grant access on their own. Fresh installations need no conversion.

## Review fields after a schema change

The **Field review** count and the dashboard’s **Attention needed** list flag fields with a missing or outdated review. Only roles with current resource read access contribute to pending counts. Removing that access keeps the saved rules for inheritance and later use. A pending review does not itself block a request.

1. Open the role, select **Grids** and choose the Grid. Check the enforced grants above the review table.
2. In **Reviewed**, select pending fields individually. **All** and **None** change the selection for fields without a saved review at the current revision.
3. Set the defaults for **View**, **Set on create** and **Change on edit**. A new review starts with **Deny** defaults. Choose how each supported field operation resolves.
4. Set any **Required** flags separately, then select **Save**. Save before switching Grids. **Discard changes** restores the saved review.

| Review choice | Preview behavior |
|---|---|
| Inherit | Use the parent’s reviewed decision where available. Otherwise use the applicable Grid default. |
| Use grid default | Use this role’s default for the operation. The button in a column heading applies this choice across supported fields, including previously reviewed ones. |
| Allow or Deny | Use the explicit decision for this role and operation. The row shows the source and any overridden parent decision. |
| Pending or a dash | Pending needs review. A dash means the Grid does not expose that operation for the field. |

The labels beneath each choice preview the draft for that role. The backend also offers `POST /api/administration/roles/field-preview` for saved decisions across multiple role IDs. It resolves each role’s ancestry, then combines allowed operations across roles. **This preview cannot verify a user’s actual API permissions.**

### Make a field required

On a reviewed, configurable field, select **Required** for create, edit or both. A model requirement or one inherited from a parent is locked. Requirements accumulate across assigned roles and their parents. An outdated field revision must be reviewed again for its additional requirement to apply. Skeleton loads these rules even when the Administration plugin is disabled.

For example, requiring **Projects** on employee edit means the resulting employee record must have at least one project. An existing assignment can satisfy the rule. Clearing the last assignment fails validation. Check that the affected users can set the field and load its choices before making it mandatory. Relation controls govern assignments on the current record.

### Copy new decisions or resolve a conflict

**Apply to other pending roles** appears when newly reviewed fields can fill gaps for other roles on the same Grid. Use it before saving those new decisions separately. Check the target count and confirm. The operation saves this role, then copies resolved choices and the selected required flags into pending fields. Other roles keep their defaults and current reviews.

Each role is saved separately. If the operation stops partway, check the reported count and review the remaining roles. If another administrator saved the same review first, record your intended changes, select **Discard edits and load latest review**, then reapply them.

[Handbook](index.md) · [Users & sessions](accounts.md) · [Service accounts](service-accounts.md) · [HTTP routes](http-routes.md)
