# Monitor Skeleton

Open **Administration → Monitoring → Dashboard** to check the application. Start with **Attention needed** for current problems. To investigate something that happened overnight, open **Scheduler** for the latest failure of each job or [Uptime](uptime.md) for outages that have already ended.

## Access and refresh

The demo Administrator has monitoring access. For a custom role, grant access to the relevant frontend pages and backend endpoints as well as the permissions below.

| Task | Permissions in Skeleton |
| --- | --- |
| Read the dashboard, job list, uptime results and slow-query counts | `settings:read` |
| Acknowledge an outage for your own account | `settings:read` |
| Inspect slow SQL or manage uptime checks | `settings:read` and `policy:manage` |
| See the inactivity policy on the dashboard | `settings:read`, `accounts:read` and `accounts:inactivity` |

On Dashboard or Scheduler, select **Refresh** to fetch new data immediately and repeat every five seconds. Select it again to stop. Automatic refresh skips hidden tabs and busy requests. The uptime widget polls independently.

To customize the dashboard, open **Page settings → Widgets**. Drag a visible card or focus its handle and use the arrow keys. Use the eye button to hide or restore a card, then select **Done**. The browser remembers these choices for your account on this device.

## Investigate an alert

The dashboard lists current findings in order of severity. The Dashboard badge counts all findings. The Scheduler badge counts critical scheduler findings. The list disappears when there are no findings.

| Finding | What to check |
| --- | --- |
| Scheduled job failed | Select **Open scheduler**. Compare the last failure with the latest completion. A successful run clears the active failure notice. |
| Scheduled job is overdue | For an interval job, two intervals have elapsed since scheduling began or the last success, whichever came later. For other schedules, the job is idle and its next run is at least a minute past due. |
| Scheduler is not running or checks are unavailable | Check the scheduler status and the application's logs. |
| Down or Backlog | Open **Uptime** and find the named check. Review the latest result and any folder limits. |
| Role fields need review | **Open details** leads to Roles. The number counts outstanding field reviews across applicable roles and grids. Access to Roles is checked separately. |
| Application check unavailable | The named check could not report a result. Other findings remain visible. |

## Check database connections

Each **Database** card identifies a connection pool by name. **Open connections** includes both **In use** and **Idle**. The gauge compares open connections with the **Connection limit**. An unlimited pool has no gauge.

For example, eight open connections with six idle means only two are in use. If requests are slow, watch whether **In use** stays near the limit across several refreshes.

## Find a slow PostgreSQL query

Skeleton sets a threshold of 500 milliseconds for its `main` pool. To change it, edit `slow_query_threshold` in `config/config.json` and restart the server. Merge the following setting into the existing connection, keeping its URL and other options.

```json
{
  "database": {
    "connections": {
      "main": {
        "provider": "postgres",
        "options": {
          "slow_query_threshold": "500ms"
        }
      }
    }
  }
}
```

Use a duration string such as `"250ms"` or `"2s"`. Omit the setting or use `"0s"` to disable tracing for that pool. Negative durations are invalid. The threshold records slow executions without cancelling them. `statement_timeout` is a separate setting.

1. On the pool's **Statistics** page, read the count beside **Slow queries**. It includes successful and failed executions strictly above the threshold.
2. Select the second dot, **Slow queries**, to see the latest 50, newest first. Each row shows the duration, completion time and, when available, a statement summary. Failed executions are marked **Query failed**.
3. Select a row to open the statement template. Use **Copy SQL** when the browser allows clipboard access, or select the text manually. Choose **Close** to return to the list.

The timer includes time spent consuming rows and excludes time waiting for a pool connection. Counts and history belong to one pool in one server process and reset on restart. Each slow execution also produces a warning with the pool name, duration and failure status. The warning omits SQL, parameter values and driver error text.

Statement templates preserve identifiers and placeholders such as `$1`. Literal values appear as `[redacted]`. **SQL withheld** means the statement contains unsupported syntax or comments, or exceeds 16 KiB. To reproduce a query, review the statement and supply test values in a local test database. The dashboard cannot execute SQL.

## Check the cache and security settings

The **Cache** card shows live entries, value payload in bytes, hits, misses and hit rate. A dash means there have been no lookups. **Not measured** means the provider cannot give a complete payload size. Payload excludes overhead such as keys and internal bookkeeping.

The **Security** card shows the effective account inactivity period. **Off** means zero days. **Restricted** means your account cannot read the policy. **Enforcement is not scheduled** means a period is set but the scheduler is disabled. An authorized user can change it under **Users & sessions → Page settings → Inactivity policy**.

The same card shows whether cross-origin resource sharing (CORS) is enabled. When enabled, it lists allowed origins, methods and request headers, exposed response headers, credential support and the preflight cache lifetime in seconds. If no methods are configured, the defaults are `GET` and `HEAD`. Change the policy under `http.cors` in the server configuration.

## Read the scheduler

Select the scheduler status badge or **View jobs**. **Active jobs** counts distinct jobs executing now. Zero is normal between runs.

**Latest failure per job** shows each job's most recent error and timestamp, newest first. A job that has since succeeded keeps its earlier failure here. **Registered jobs** shows schedule type, current or last status, run and failure counts, last completion and next run. These records belong to the running scheduler and reset on restart. The screen is read-only.

| Default job | What it does |
| --- | --- |
| `database.ping.main` | Checks the main pool every minute. `scheduler.database_check_interval` controls the interval. |
| Uptime checks | Looks for due checks every five seconds. |
| Inactive accounts | Applies the effective inactivity policy hourly. |
| API usage retention | Prunes expired daily usage totals every 24 hours. |
| Expired sessions | Cleans up a batch of expired sessions hourly. |

Uptime checks require Administration and the scheduler. With the scheduler enabled, account inactivity, session cleanup and API usage retention run even if the Administration pages are disabled. A positive database check interval also requires `scheduler.enabled` to be `true`.

## Troubleshoot missing data

- **A card is missing.** Check **Page settings → Widgets**. Uptime also requires at least one configured check.
- **The slow-query count is visible but the second dot is missing.** SQL inspection requires `policy:manage`. If the list fails to load, select **Retry**.
- **The overview says Unavailable.** Check endpoint grants and the server logs. Database and cache cards list initialized resources, including those supplied by the host. Disabled connections and caches are omitted.
- **The dashboard itself is unreachable.** With Skeleton's default routes, check `GET /health/live` for process liveness and `GET /health/ready` for readiness. If readiness returns HTTP 503, check database connectivity and pending migrations.

[Handbook](index.md) · [Configure uptime checks](uptime.md)
