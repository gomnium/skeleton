# Building and deploying Skeleton

Use [Build, test and deploy](../handbook/operations.md) for dependency pins, build steps, migrations, tests and first-run access. The [configuration reference](../handbook/configuration.md) lists origin, port, storage and environment settings.

## Run locally

Follow the [local quickstart](../handbook/quickstart.md) or the [fresh Compose demo](../handbook/operations.md#start-a-fresh-compose-demo). Initialize the development roles with the seed command before serving a fresh database. The demo seed is unavailable in production.

## Rebuild or deploy from private GitLab

A private deployment can consume the CI archive with `docker load -i skeleton-linux-amd64.tar.gz` or rebuild the selected revision. Record the framework commit and match the Vue and Administration pins. Keep deployment credentials, backups, the TLS proxy and the persistent database volume under the private deployment’s control.

On a fresh production installation, plan for explicit first-operator provisioning. Run `migrate`, then run `bootstrap` once with your private operator credentials. See [Migrations and first access](../handbook/operations.md#migrations-and-first-access) before deployment.
