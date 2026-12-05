# Employees, Departments and Projects

Use **Directory → Employees** to look up a person or change their assignments. **Directory → Departments** and **Projects → Projects** let you start from a team or project and see who belongs to it. These are the default menu names. Your workspace may use a different drawer layout.

An employee record and a sign-in account are separate. Creating an employee does not create a login. Changing an employee’s status to `inactive` or `archived` does not disable an account.

## What each demo role can do

These permissions describe a freshly seeded development database. Manager inherits Employee, and Administrator inherits Manager. A custom role, a revoked endpoint grant or a disabled module can change what you see.

| Action | Employee | Manager | Administrator |
| --- | --- | --- | --- |
| Browse and view employees, departments and projects | Yes | Yes | Yes |
| See employee salary | Hidden | Yes | Yes |
| Filter or sort by salary | No | No | Yes |
| Create, edit or delete employees | No | No | Yes |
| Change salary, department or project assignments | No | No | Yes |
| Create, edit or delete a department or project | Unavailable | Unavailable | Unavailable |

There is no export or bulk edit action on these three grids. See [Roles and permissions](roles.md) if an expected page, field or action is missing.

## Find a record

1. Open a grid and select **Quick filter** above the table. Filter controls appear under the supported column headings.
2. Enter part of a name, choose a status or set a date range. Multiple column filters narrow the same results. **Clear quick filters** removes them and closes the filter row.
3. Select a sortable heading to change the order. Select a second heading to break ties. Numbered badges show the sort priority. Select a heading again to cycle its order.
4. Use **Rows per page** and the page controls at the bottom. Skeleton starts at 10 rows and also offers 25, 50 and 100.
5. Select **View** on the matching row. The action column is on the right for Employees and Departments and on the left for Projects.

These pages use column filters and hide the separate search box. Projects starts in ascending name order. The Employees grid shows the department ID in the table. Open **View** to see the department name and project assignments when your role permits them.

## Try the sample records

A fresh development seed creates 100 employees, 8 departments and 20 projects. Employee email addresses run from `employee001@example.test` to `employee100@example.test`. The departments are Engineering, Design, Operations, Finance, People, Sales, Research and Support. Support starts inactive. Project names run from `Skeleton Project 01` to `Skeleton Project 20`.

Try following one assignment in both directions.

1. In **Employees**, filter **Last name** by `Bauer` and find Anna Bauer with email `employee001@example.test`.
2. Open **View**. Her birth date and department are empty. Her projects are **Skeleton Project 01** and **Skeleton Project 08**. A Manager can also see her salary.
3. In **Projects**, open **Skeleton Project 01** and look for Anna in its employee list.
4. In **Departments**, open **Engineering** to see its description, active flag and assigned employees.

On a fresh seed, each employee belongs to two projects. Some employees have no department or birth date, some have no skills, and some projects have no description. If you rerun the development seed, it retains existing scalar values on matching records and restores the seeded employees’ project assignments. Use a new employee with a unique email for editing practice.

## Create and edit an employee

1. Sign in as Administrator and open **Directory → Employees**.
2. Select **Create** above the table. Enter a first name, last name and unused email, such as `mira.west@example.test`. Complete any additional fields marked with an asterisk.
3. Search by name in **Department** and **Projects**. Select **More options** to load the next set of choices. Choose one department and as many projects as needed within the limit below.
4. Select **Save**. Find the new employee by name and select **View** to check the result.
5. Select **Edit** to make changes. Only changed values are submitted. **Cancel** returns to the table and prompts you before discarding unsaved changes.

The demo Administrator can edit employees in all three statuses. The shared editor builds each form from the fields and assignment permissions returned for your account. A field can be visible and still be read-only.

| Field | Accepted value |
| --- | --- |
| First name and last name | Both required on creation. Each must contain a non-space character and fit within 80 UTF-8 bytes. |
| Email | Required on creation. A unique address without a display name, up to 254 UTF-8 bytes. |
| Birth date | A valid calendar date. Can be cleared unless required by a role. |
| Status | `active`, `inactive` or `archived`. Defaults to `active`. |
| Skills | Any distinct combination of `go`, `sql`, `python`, `design` and `management`. Defaults to an empty set. |
| Salary | A nonnegative decimal with at most 10 digits before and 2 after the decimal point. Defaults to `0.00`. Separate grants control reading and writing it. |
| Department | One existing department or no assignment. |
| Projects | Up to 100 distinct existing projects. Changing the selection replaces the employee’s project list. |

The server assigns the employee ID and timestamps. Role-specific requirements can differ for Create and Edit. On edit, the server checks the final record, including values you left unchanged. If a newly required value is missing, fill it in before saving.

### Arrange the form

On the create or edit page, open **Layout options → Arrange fields**. Add or name groups, choose one to three columns and drag fields or groups into place. Select **Done** to keep the layout in this browser. Layouts are separate for each user, grid and operation. **Restore default layout** removes the custom arrangement and keeps your draft record. **Save** writes the employee changes.

### Remove an assignment or employee

To remove an assignment, open **Edit**, clear the department or deselect projects, then save. Removing an assignment leaves the department and project records intact.

To delete the employee, select **Delete** on the row. Check the name in the confirmation dialog. **Cancel** keeps the record. Confirming **Delete** removes it from the directory. Use the `archived` status if you want to retain the employee record.

## Read related records

| Open | What the detail view includes |
| --- | --- |
| Employee | Employee fields, department and project names, subject to grants |
| Department | Name, description, active flag and employee names |
| Project | Name, description, status, start date, budget, creation time and employee names |

The grid displays related records by name. The [HTTP detail response](grid-api.md) includes IDs and statuses in the employee and project summaries. Project statuses are `planned`, `active`, `completed` and `archived`.

The single `departments:read` grant covers ordinary department data. Projects uses `projects:read` and `projects.data:read`. Both detail pages also require permission to read employee data because they include employee summaries. The page and API endpoint grants apply separately.

Related lists contain at most 100 records. If the returned list of projects is incomplete, the employee editor withholds the replacement control to avoid removing unseen assignments. The project picker can work when the separate Projects page is disabled, provided the user has the necessary project data permissions.

## Related guides

- [Handbook](index.md)
- [Navigate the workspace](workspace.md)
- [Roles and permissions](roles.md)
- [Grid HTTP API](grid-api.md)
- [Service accounts](service-accounts.md)
