# Service accounts and API keys

Open **Administration → Service accounts** to issue a key to an integration, limit its requests and check which endpoints it calls. Each account has one current key. Give separate integrations their own accounts so you can revoke one without interrupting the others.

## Prepare a role

Check the permissions of both the administrator and the integration.

| Who | Access needed in Skeleton |
|---|---|
| Person viewing usage | Service accounts page grant, relevant backend routes and `api-keys:read`. |
| Person creating, editing, rotating, revoking or deleting | The above, plus `api-keys:manage` and `policy:manage`. |
| Integration using the key | Its assigned role must grant the requested backend method and the relevant resource, action and field permissions. The host must explicitly allow API keys on that secure route. |

Use [Roles](roles.md) to prepare a role with only the operations the integration needs. A machine client does not need a frontend page grant. Administration’s own endpoints require a browser session in Skeleton. A key cannot manage other keys.

## Create and use a key

1. Select **Create service account**. Give it a recognizable name, such as `Directory sync`, and select an existing **Role**.
2. Set **Requests per minute**. The default is **60** and the allowed range is **1–10,000**.
3. Set **Key lifetime in days**. The default is **90** and the allowed range is **1–365**. **Never expires** removes the expiry date and leaves the request limit in place.
4. Select **Save**, then **Copy key**. If copying is unavailable, select the value and copy it manually. Store it in the integration’s secret manager before closing the dialog.

**The secret appears once.** Gomnium stores its digest. If you close the dialog without saving the key, issue a replacement with **Rotate key**.

### Read the employee Grid with curl

For a local walkthrough, use Skeleton’s seeded **Employee** role. It includes **GET schema** and **POST query** on `/api/employees/grid/{grid...}` and access to ordinary employee fields. Salary stays hidden. This demo role also has department and project access. For a dedicated integration role, check the [employee Grid’s permission layers](roles.md#give-a-role-read-only-employee-access).

In your shell, set `GOMNIUM_ORIGIN` to the application’s HTTPS origin without a trailing slash. For a disposable demo running on the same machine, the backend may be at `http://127.0.0.1:8080`. Supply `GOMNIUM_API_KEY` from the integration’s secret store. Send one Bearer header and omit browser cookies. These examples pass the header to curl through standard input.

First inspect the schema to see which fields the role can read.

```sh
printf 'Authorization: Bearer %s\n' "$GOMNIUM_API_KEY" |
  curl --fail-with-body --header @- \
    "$GOMNIUM_ORIGIN/api/employees/grid/schema"
```

Then request the first page.

```sh
printf 'Authorization: Bearer %s\n' "$GOMNIUM_API_KEY" |
  curl --fail-with-body --header @- \
    --header 'Content-Type: application/json' \
    --data '{"page":1,"pageSize":10}' \
    "$GOMNIUM_ORIGIN/api/employees/grid/query"
```

These URLs require Skeleton’s Directory module. For another application, use its registered endpoint and permissions.

## Read the usage report

The table shows the account name, role, status, limit, usage this minute, last call and expiry. Use the column filters to find a role, status or expiry range. Open **Details** to see **API usage**.

| Measure | How to read it |
|---|---|
| Used this minute | Requests admitted across all endpoints for this account in the current UTC calendar minute. The counter resets at the next minute boundary. |
| Endpoint | HTTP method and registered route pattern, with a route name when available. Individual record IDs and query strings are omitted. |
| Total calls | Recorded calls to that endpoint over today and the previous 29 UTC calendar days, including rate-limited calls. |
| Rate limited | Calls refused because the minute’s allowance was exhausted. |
| Last call | In the account table, the most recent admitted call. In the endpoint report, the most recent recorded attempt, including a rate-limited one. |

For example, with a limit of three and ten valid attempts on the same endpoint in one minute, the meter shows **3 of 3**. The report adds **10 total calls** and **7 rate limited**. A request admitted under the limit can still fail a later permission check, so totals are not a count of successful responses.

With the scheduler enabled, Skeleton runs **API usage retention** every 24 hours to remove old daily totals, including those for dormant accounts. This cleanup continues when Administration is disabled.

## Change or retire a key

| Action | Where | Result |
|---|---|---|
| Edit request limit | Pencil on the account row | Changes the per-minute allowance without resetting current usage. |
| Rotate key | Details → Rotate key | Choose a new lifetime or Never expires. The old key stops working immediately. Copy the new secret and update the integration. Usage history and the current minute’s counter remain. |
| Revoke key | Details → Revoke key → Confirm | Rejects future calls with that key and preserves the account and its usage. Rotate to issue a new key. |
| Delete | Trash icon on the row → Confirm | Permanently removes the account, key, role assignment and recorded usage. The role itself remains. |

The edit dialog changes only the request limit. The screen has no control for renaming an account or switching its role. Changing grants on the assigned role affects every account that uses it.

For a planned change without an immediate cutover, create a second service account, switch the client, verify its calls and then revoke the old key. If a key was exposed, revoke it immediately.

## Troubleshoot a failed request

| Result | What to check |
|---|---|
| `401 Unauthorized` | Check whether the account is **Disabled**, the key is **Expired** or **Revoked**, or the client still uses an old key. Verify the route accepts API keys and the request has one Bearer header and no cookie. |
| `403 Forbidden` | Check the exact method and operation under **Backend routes**, then the required Grid and resource permissions. |
| `429 Too Many Requests` | Wait the number of seconds in `Retry-After`. All workers using the same account share the allowance. |
| Expected field is absent | Check the API-enforced field grants in **Roles → Grids** and fetch the schema again. |

[Handbook](index.md) · [Roles and permissions](roles.md) · [Users & sessions](accounts.md) · [HTTP routes](http-routes.md)
