# Getting started

The [Skeleton handbook](handbook/index.md) covers the reference application, Administration and the HTTP API. Start with [Run Skeleton locally](handbook/quickstart.md) to choose a setup and initialize access.

## Run with Docker

Follow the [fresh Compose demo](handbook/operations.md#start-a-fresh-compose-demo). A new development database needs migrations and an explicit seed before the application starts. Use compatible framework, Vue and plugin revisions.

## Run the application on macOS

Use the [macOS launcher](handbook/quickstart.md#start-on-macos). Choose workspace mode if you are working with existing dependency checkouts. The launcher keeps the private database and demo passwords between runs.

## Try the starter

1. Sign in as Employee. Open [Directory → Employees](handbook/directory.md) and apply a quick filter.
2. Sign in as Manager to see Salary. Compare the available actions with Administrator.
3. As Administrator, open [Dashboard and Scheduler](handbook/monitoring.md) and check for recent failures.
4. Inspect the [roles and permissions](handbook/roles.md) behind the differences.

Read [Architecture](architecture.md) to see how the host loads its applications.
