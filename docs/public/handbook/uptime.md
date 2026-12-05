# Configure uptime checks and review outages

Use **Administration → Monitoring → Uptime** to configure checks and see their latest results. Open **Dashboard → Uptime** for recent heartbeats and the last downtime, even after a service recovers.

**Set an idle heartbeat for overnight monitoring.** New checks pause when nobody is viewing them. A service can fail and recover between checks without leaving a record.

## Add an HTTPS check

1. Open **Uptime → Add check**. Choose a unique name such as **Catalog readiness**.
2. Select `https` and `GET`. Enter the full URL of a health endpoint you control, such as `https://catalog.example.org/health/ready`.
3. Set **Heartbeat while viewed** to `60` and **Heartbeat while idle** to `300`. Both fields use seconds.
4. Set **Timeout** to `10` and **Retries before reporting down** to `0` to record the first failed attempt as downtime.
5. Select **Save**. Leave the page visible for a scheduler cycle and check **Last checked** and **Status**.

Skeleton runs the check from the server. The target must be reachable from that host or container. Saving a check does not trigger an immediate test.

Viewing results and acknowledging incidents require `settings:read`. Adding, editing and deleting checks also require `policy:manage`. The role must have access to the corresponding pages and endpoints.

## Choose the protocol

| Protocol | Target and success condition |
| --- | --- |
| Ping | Hostname or IP address. One ICMP echo succeeds using the server's ping utility. |
| HTTP or HTTPS | Full URL with a matching scheme. A response from 200 through 399 succeeds. Redirects are accepted without following them. |
| SMTP | Host and port, default `25`. Checks the plain SMTP greeting and a `NOOP` response. No mail is sent. |
| SFTP | Host and port, default `22`, username, password and trusted `SHA256:` host key fingerprint. Checks authentication and access to the SFTP subsystem. Folder checks are optional. |
| PostgreSQL | Host and port, default `5432`. Opens a TLS connection with certificate and hostname verification, then runs the health query. |
| MySQL or MariaDB | Host and port, default `3306`. Runs the health query using the installed `mysql` or `mariadb` client. |
| SQL Server | Host and port, default `1433`. Runs the health query using the installed `sqlcmd` client. |

### Web requests

Use `GET` or `HEAD` for a routine health check. `POST`, `PUT` and `PATCH` accept an optional JSON, form or plain-text body. Each attempt sends the request again, so choose a target that can safely handle repeated calls. The check evaluates the status code only. A redirect to a login page can therefore look healthy.

### SFTP folders

Select **Add folder** for each unique path. The check counts regular files directly in that folder and measures the oldest file's age from its modification time. It skips subdirectories and symbolic links.

- **File count limit** triggers a backlog when the count exceeds the limit. Set `0` if the folder should stay empty.
- **Age limit (min)** triggers a backlog when the oldest file reaches the limit. The minimum is one minute.
- Leave either limit blank to ignore it. Use **Remove folder** to stop checking that path.

For example, set the count limit to `20` and the age limit to `15`. The check reports **Backlog** at 21 files or as soon as one file is 15 minutes old.

### Database checks

Enter the host, port, username, password and database separately, or select the protocol and paste a connection URI into **Paste connection URI**. Omit query parameters and fragments. Use an account with only the read permissions the check needs.

Leave **Health query** empty for `SELECT 1`. You can also select a nonnegative integer, as in `SELECT 42`, or count rows with a query such as `SELECT COUNT(*) FROM public.orders`. The check succeeds when the query completes, even if the count is zero.

## Set the timing

| Setting | Default | Accepted values |
| --- | --- | --- |
| Heartbeat while viewed | 60 seconds | 5–86,400 seconds |
| Heartbeat while idle | 0, off | 0 or 5–604,800 seconds |
| Timeout per attempt | 10 seconds | 1–120 seconds |
| Retries before reporting down | 3 | 0–20 |

While visible, the Uptime page or dashboard widget fetches results every ten seconds. Each fetch keeps the server in **Live** mode for 35 seconds. When that window expires, the **Idle** interval applies. One viewer can keep checks live for everyone on the same server instance.

The scheduler looks for due checks every five seconds, with at most four probes running at once per instance. Choose a multiple of five seconds for predictable timing. Allow for delays when several checks are due or an earlier probe is still running. Skeleton supports up to 64 checks.

Retries happen on subsequent heartbeats. With three retries, the first three consecutive failures show **Retrying** and the fourth shows **Down**. At a five-minute idle interval, that can mean another 15 minutes after the first failed attempt before downtime is recorded. A successful attempt resets the failure count.

## Read and acknowledge an incident

The Uptime grid shows the name, protocol, status, last check time, duration in milliseconds and SFTP file counts by folder. Sort or filter by name or protocol to find a check.

| Status | Meaning |
| --- | --- |
| Pending | No completed check yet. |
| Up | The latest attempt succeeded and no folder limit was reached. |
| Retrying | An attempt failed and retries remain. |
| Down | Consecutive failures exceeded the retry count. |
| Backlog | SFTP responded, but a folder exceeded its count limit or reached its age limit. |

On the dashboard, the **Statistics** gauge shows the share of configured checks currently **Up**. The **Running** badge describes the scheduler job. Select it to open the full Uptime page.

1. Select the **Heartbeats** dot for the last ten results per check. Hover over or tap a bar for its timestamp, **Live** or **Idle** mode and status. The bars represent individual samples.
2. Read **Last downtime** for the most recent unacknowledged incident. **Recovered** shows when the check first returned to **Up** or **Backlog**. The start time is when the check first reached **Down**.
3. Select **Acknowledge** to dismiss this incident for your account. The next unacknowledged incident from another check can then appear. Other users keep their own acknowledgements.

Acknowledging an incident leaves the check status and heartbeat history intact. A current **Down** or **Backlog** finding stays in **Attention needed**. Each check retains only its latest downtime, which remains visible in **Heartbeats** after acknowledgement. A new outage requires a new acknowledgement.

## Edit, delete or troubleshoot a check

Select **Edit** on the row to change settings. Leave the password blank to keep it for the same protocol, target, database, username and host key. The editor also hides saved HTTP URL parameters and request bodies. Keep the destination and method unchanged to retain hidden values. Supply the body again if you change the URL or content type. Use the **Forget saved** checkboxes to remove hidden values. Changing protocol clears the connection fields. If another user saved first, reopen the editor and apply your changes to the latest version.

Select **Delete**, check the name in the dialog and confirm to remove the definition, recorded results and acknowledgements.

- **Save is disabled.** Hover over or focus **Save** to see the first validation issue. Verify the name, protocol, target and any required credentials.
- **Results are stale.** Check the idle interval, then look for **Uptime checks** under **Scheduler**. A browser refresh reads the latest result without starting a probe.
- **A check fails only in Docker.** Verify DNS, network access and required executables inside the runtime container. Skeleton's default image does not install ping or the database command-line clients.
- **An acknowledgement failed.** Check whether a newer outage replaced the displayed incident. Review the new timestamp before acknowledging it.

Skeleton stores definitions, recent results and acknowledgements in PostgreSQL. If several instances share a database, run the probes on one scheduler instance to avoid duplicate requests.

## Protect stored credentials

A check with a password, HTTP request body or URL parameters requires `SKELETON_ADMINISTRATION_KEY`. Generate a random 32-byte key in standard base64, for example with `openssl rand -base64 32`. Store it in your deployment's secret store and supply the same value to the server after each restart. Keep a recovery copy separate from the database. Losing the key makes the protected settings unreadable. Checks without confidential values need no key.

Administration encrypts these values before writing them to PostgreSQL. The editor never receives the saved values. Check names, URL paths, usernames, folder paths and SQL health queries remain readable. Keep secrets out of those fields.

### Upgrade an existing installation

1. Stop the server and back up the database. Earlier backups and legacy files may contain plaintext credentials.
2. Enable Administration, set the installation key and apply pending schema changes with `go run . migrate`.
3. Run `go run . encrypt-settings` against the same database. This encrypts existing confidential probe and translation provider settings in one transaction. It preserves probe history and acknowledgements. Invalid data or an incorrect key aborts the transaction.
4. Start the server with the same key. Check a new heartbeat and confirm the expected target in the editor.

For the macOS launcher's private database, stop the launcher, back up its data and export the persistent `SKELETON_ADMINISTRATION_KEY` in your terminal. Use the same `GOMNIUM_MAC_STATE_DIR` as before if you customized it. From the Skeleton directory, run the following commands in that terminal. The first applies pending migrations, encrypts settings and exits. The second resumes the application.

```sh
./Start-Gomnium.command --workspace --encrypt-settings
./Start-Gomnium.command --workspace
```

Use `--workspace` when developing against sibling checkouts. Omit it if the launcher should resolve dependencies. Supply the same key each time you launch the application.

The upgrade can be repeated with the same key. It does not rotate keys or remove plaintext from older backups. Normal reads reject unencrypted confidential settings.

### Import an old uptime file

Before the first server startup with Administration enabled on a new database, set `SKELETON_UPTIME_IMPORT` to the file's path and supply the key if the checks contain confidential values. Import runs only during the first initialization of uptime storage. No file is discovered automatically, and the source is never rewritten. Unset the import path after verifying the checks. For an initialized database, add checks in the editor.

[Handbook](index.md) · [Monitor Skeleton](monitoring.md)
