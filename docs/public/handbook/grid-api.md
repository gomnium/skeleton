# Grid HTTP API

Skeleton exposes Employees and Departments through the Directory module and Projects through the Projects module. All three support paginated reads. Employee records also support creation, partial updates, deletion and assignment lookups.

Start with `GET /api/employees/grid/schema` using the same identity that will query the grid. The schema tells you which fields, filters, sort directions and actions that identity can use.

## Authentication and permissions

Use one credential type per request.

- **Browser session.** Sign in using `POST /api/auth/login` with a JSON object containing `identifier` and `password`. Keep the session cookie. Send the exact configured `Origin` on POST, PATCH and DELETE, including read-only POST queries. Browser code can use the existing signed-in session.
- **Service account.** Send `Authorization: Bearer <key>` on the business Grid routes. Leave out the `Cookie` header. The API key’s role needs access to each endpoint, resource and field it uses. See [Service accounts](service-accounts.md) for limits and key management.

The server checks each operation even when the UI already displayed its action. Granting a frontend page alone does not grant its API endpoints. The endpoint catalog identifies the logical route and HTTP method. Use the callable Grid paths below for requests.

## Operations

Replace `{resource}` with `employees`, `departments` or `projects`. Use a positive integer for `{id}`.

| Method | Callable path | Successful result |
| --- | --- | --- |
| GET | `/api/{resource}/grid/schema` | 200, authorized table schema |
| GET | `/api/{resource}/grid/schema/view/{view}` | 200, fields for a particular view |
| GET | `/api/{resource}/grid/list` | 200, page using optional query parameters |
| POST | `/api/{resource}/grid/query` | 200, page using a JSON query |
| GET | `/api/{resource}/grid/record/id/{id}` | 200, record with permitted related data |
| POST | `/api/employees/grid/department_options` | 200, department IDs and labels |
| POST | `/api/employees/grid/project_options` | 200, project IDs and labels |
| POST | `/api/employees/grid/create` | 201, new employee ID |
| PATCH | `/api/employees/grid/record/id/{id}` | 200, updated employee ID |
| DELETE | `/api/employees/grid/record/id/{id}` | 204, empty body |

For example, `employees.edit` has the logical pattern `PATCH /api/employees/{id}`. Its callable path for employee 42 is `PATCH /api/employees/grid/record/id/42`. The `id` segment is literal. See the [HTTP route catalog](http-routes.md) for the complete mapping.

The schema accepts `table`, `detail`, `create`, `update` and `export` as view names. A view describes fields. It does not create an endpoint for that operation. Departments and Projects have no write routes, and none of these grids exposes a data export route.

## Read a page

In the console of a signed-in Skeleton browser tab, this read-only example retrieves the first page.

```js
const response = await fetch('/api/employees/grid/list?page=1&pageSize=10')
if (!response.ok) throw new Error(String(response.status))
const page = await response.json()
console.table(page.rows.map(row => row.values))
```

GET accepts `page`, `pageSize`, `q` and `sort` once each. For example, `?q=Bauer&sort=last_name,-first_name` searches the enabled name fields and sorts by last name ascending, then first name descending. Use POST for column filters.

### Query with filters

Send a single JSON object with `Content-Type: application/json` to `POST /api/employees/grid/query`. This query finds active employees with “Bau” in their last name.

```json
{
  "page": 1,
  "pageSize": 10,
  "filters": {
    "and": [
      {"field": "last_name", "operator": "containsFold", "value": "Bau"},
      {"field": "status", "operator": "eq", "value": "active"}
    ]
  },
  "sort": [
    {"field": "last_name", "direction": "asc"},
    {"field": "first_name", "direction": "asc"}
  ]
}
```

| Property | Rules |
| --- | --- |
| `page`, `pageSize` | Pages start at 1. Skeleton defaults to 10 rows. Read `grid.allowedPageSizes` in the schema for accepted sizes. |
| `q` | Searches fields marked `searchable`. The maximum is 512 bytes. |
| `sort` | Ordered list of up to 8 distinct sortable fields. Use `asc` or `desc`. Omit it for the grid default or send `[]` for no user sort. |
| `filters` | A field predicate or a group with `and` or `or`. Up to 64 nodes and 4 levels including the root. Check each field’s `filterOperators`. |

Use the JSON type of the field. Dates and decimals are strings. List operators accept up to 100 values. `between` takes two bounds. Omit `value` for an operator such as `isNull`. These are three independent examples of a `filters` value.

```json
{"field":"birth_date","operator":"between","value":["1980-01-01","1989-12-31"]}
```

```json
{"field":"skills","operator":"containsAll","value":["go","sql"]}
```

```json
{"field":"department_id","operator":"isNull"}
```

### Read the response

The example below is an excerpt from Skeleton’s **unfiltered** page fixture, shortened to one row. The fixture has different sample values from the development seed.

```json
{
  "version": "1",
  "gridId": "employees",
  "schemaVersion": "10e1b339937865e5e8943a432962d9de5c3290a82326a3c6ef0ac2dbd9d10963",
  "columns": ["first_name", "last_name", "email", "birth_date", "status", "skills", "department_id"],
  "rows": [{
    "key": "g1:[[\"integer\",\"1\"]]",
    "values": {
      "first_name": "Anna",
      "last_name": "Bauer",
      "email": "e1@example.test",
      "birth_date": "1990-01-02",
      "status": "active",
      "skills": ["go", "sql"],
      "department_id": 1
    },
    "actions": {"details": {"enabled": true}}
  }],
  "pagination": {
    "page": 1, "pageSize": 10, "totalRows": 100, "totalPages": 10,
    "hasNext": true, "hasPrevious": false
  },
  "applied": {"page": 1, "pageSize": 10, "sort": []},
  "actions": [{
    "id": "details", "labelKey": "actions.details",
    "placement": "row", "route": "employees.details", "enabled": true
  }]
}
```

Compare `schemaVersion` with the schema you used to build the table. Reload the schema if the versions differ. `applied` contains the normalized query. Each row has its own action availability. A hidden salary is absent from `values`.

In these three grids, the row key contains one integer encoded as a string. The example key identifies employee `1`. Preserve the string when building the path to avoid loss of precision. Keep the full key for row identity.

## Details and relation lookups

Employee details include the ID, readable scalar fields and timestamps. Salary requires `employees.salary:read`. The following read grants govern data in the three grids, including embedded relations. A permitted department can be `null` when unassigned. A relation may be absent when access is denied.

| Data | Read grants |
| --- | --- |
| Ordinary employee fields | `employees:read` and `employees.data:read` |
| Department fields | `departments:read` |
| Project fields | `projects:read` and `projects.data:read` |

This illustrative excerpt shows the shape of the returned relations.

```json
{
  "version": "1",
  "id": 42,
  "department_id": 1,
  "department": {"id": 1, "name": "Engineering"},
  "projects": {
    "items": [{"id": 2, "name": "Skeleton Project 02", "status": "active"}],
    "total": 1,
    "hasMore": false
  }
}
```

Department and project details include `employees` with the same `items`, `total` and `hasMore` structure. Each employee summary has `id`, `first_name`, `last_name` and `status`. The detail endpoint requires both its own read grants and employee read grants. Related lists are ordered by ID and capped at 100 entries.

Use the employee options endpoints to resolve assignment IDs by name. Both accept `page`, `pageSize`, `q` and `filters`. For example, send this body to `POST /api/employees/grid/department_options`.

```json
{"page":1,"q":"Engineering"}
```

An illustrative response follows. Use the returned `value` as the ID.

```json
{
  "version": "1",
  "options": [{"value": 1, "label": "Engineering"}],
  "pagination": {
    "page": 1, "pageSize": 10, "totalRows": 1, "totalPages": 1,
    "hasNext": false, "hasPrevious": false
  }
}
```

## Write employee data

Use a development database for the following examples. Resolve the department and project IDs on your installation and use the actual employee ID returned by Create. See [Employee field rules](directory.md#create-and-edit-an-employee) for the allowed choices and limits.

The shared Vue editor reads the schema for the current operation. A relation can have an options route and remain read-only. This illustrative excerpt from the Projects field shows how the editor learns the input name and permitted operations.

```json
{
  "id": "projects",
  "relation": {
    "multiple": true,
    "optionsRoute": "employees.project_options",
    "assignment": {
      "input": "project_ids",
      "valueField": "id",
      "labelField": "name",
      "create": true,
      "update": true
    }
  }
}
```

The server rechecks the assignment and target read grants and verifies the submitted IDs inside the write transaction.

### Create

Send this example to `POST /api/employees/grid/create`. First name, last name and email are required. A role may require more fields.

```json
{
  "first_name": "Mira",
  "last_name": "West",
  "email": "mira.west@example.test",
  "birth_date": "1992-06-15",
  "status": "active",
  "skills": ["go", "sql"],
  "salary": "48000.00",
  "department_id": 1,
  "project_ids": [2, 8]
}
```

A successful create returns HTTP 201 with the assigned ID.

```json
{"version":"1","id":101}
```

### Patch or delete

To clear the birth date and remove all project assignments, send the following body to `PATCH /api/employees/grid/record/id/101`. A successful update returns HTTP 200 with the same ID and version.

```json
{"birth_date":null,"project_ids":[]}
```

- Omit a field to leave it unchanged. An empty PATCH is rejected.
- Send `null` to clear `birth_date` or `department_id`. Use `[]` to clear `skills` or `project_ids`. Role requirements apply to the resulting record.
- Send the complete desired list in `project_ids`. If the detail response has `hasMore: true`, omit `project_ids` to preserve unseen assignments.
- Use only the nine properties shown in Create. The server rejects an employee ID, timestamps, nested records or unknown fields in the body. Employee and assignment changes commit together.

Each write requires the endpoint grant. Grid field authorization also checks `employees:read`. Give a role only the additional grants it needs.

| Scope | Create | Patch |
| --- | --- | --- |
| Employee action | `employees:create` | `employees:update` |
| Ordinary fields, including department ID | `employees.data:create` | `employees.data:update` |
| Salary | `employees.salary:create` | `employees.salary:update` |
| Project assignments | `employees.projects:create` | `employees.projects:update` |

To remove the test employee, send `DELETE /api/employees/grid/record/id/101` with the actual ID. This requires `employees:delete` and the DELETE endpoint grant. The API deletes immediately and returns 204 without a response body.

## Errors

Check the HTTP status first. Controller errors contain a JSON problem. Router and authentication errors can have a plain-text body. A missing role-required department can produce this response.

```json
{"status":422,"code":"required_field","message":"required field: department"}
```

| Status | What to check |
| --- | --- |
| 400 | Malformed JSON, unknown property, invalid ID, unsupported query or page size |
| 401 | Missing, expired or invalid credentials, or a bearer key mixed with cookies |
| 403 | Endpoint, action or field grant denied, or invalid browser origin |
| 404 / 405 | Missing record, unavailable operation, disabled module or incorrect HTTP method |
| 409 | Duplicate email, constraint conflict, serialization conflict or deadlock. Review the current record before retrying. |
| 413 / 415 | Request body too large or unsupported content type or encoding |
| 422 | Invalid field value, missing required value or invalid relation |
| 429 | Service account limit reached. Observe the `Retry-After` header. |
| 500 / 503 | Server or dependency failure. Check server diagnostics without logging credentials or private record data. |

## Reference material

In the Skeleton repository, `tests/testdata/employees-schema.json` and `tests/testdata/employees-page.json` provide paired schema and page fixtures. `modules/directory/employees_grid.go` declares writable fields and assignment inputs. `modules/directory/employees_write.go` calls `PrepareWrite` and validates against the current record before saving. `frontend/modules/directory/employee.test.ts` checks that the read-only fixture cannot generate edits.

- [Handbook](index.md)
- [Navigate the workspace](workspace.md)
- [Employees, Departments and Projects](directory.md)
- [Roles and permissions](roles.md)
- [Service accounts](service-accounts.md)
