# Building and deploying Skeleton

GitHub Actions runs on pushes, pull requests and manual dispatch. The framework job resolves the configured Gomnium branch once and checks that the pinned Monitor revision matches the submodule. The three backend jobs use that framework commit for `make verify`, `make coverage` and `make integration`. Integration tests start disposable PostgreSQL 18 containers. Reports, including JUnit XML and the source revisions, are retained for 14 days.

The package job builds Vue, runs its unit and Chromium tests, starts the Compose stack and probes readiness and the JavaScript bundle. It saves the tested Linux/amd64 image as a compressed Docker archive. Public CI has read-only repository access. The [Docs repository](https://github.com/gomnium/Docs) builds the documentation from the sources in this checkout.

## Run locally

From a fresh clone with Docker Engine or Docker Desktop and Compose v2:

```sh
docker compose up --build -d --wait app
curl -f http://127.0.0.1:8080/health/ready
```

Open http://127.0.0.1:8080. Compose starts PostgreSQL, runs the existing migrations, then starts the application. The database uses a named volume. `docker compose down` stops the stack and keeps its data. By default only the app publishes a loopback port. If you change `SKELETON_PORT`, also set `GOMNIUM_ORIGIN` to the corresponding browser origin.

For demo logins, set the three dedicated development passphrases described in the README in your shell or a private `.env` file, then run:

```sh
docker compose run --rm --no-deps \
  -e GOMNIUM_DEMO_EMPLOYEE_PASSWORD \
  -e GOMNIUM_DEMO_MANAGER_PASSWORD \
  -e GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD app seed
```

## Rebuild or deploy from private GitLab

Check out the Skeleton tag or full commit that you intend to deploy. Run the same Compose command on your Docker host, or load the exact CI image with `docker load -i skeleton-linux-amd64.tar.gz` and run `docker compose up --no-build -d --wait app`. The standalone Docker build uses the framework, Vue and Monitor SHAs in `internal/tooling/framework-revision.env`. Set `FRAMEWORK_COMMIT` to the SHA recorded by Actions to rebuild with the same framework snapshot as a specific CI run.

Keep deployment credentials, branch protections, backups, TLS and reverse-proxy settings in the private project. Set `SKELETON_ENVIRONMENT=production`, an HTTPS `GOMNIUM_ORIGIN` and a private URL-safe `POSTGRES_PASSWORD` before initializing a deployed database. Supply your own Compose override for the proxy network and routing. A private deployment can select the image name with `APP_IMAGE`. Configure its persistent volume explicitly when adopting an existing database. Seeding is a manual development operation.
