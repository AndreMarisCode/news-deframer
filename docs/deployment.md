# Deployment to appsrv3

Production runs with Docker Compose on `appsrv3` (`10.90.1.7`). Source code is
built by GitHub Actions and is not checked out on the server.

## Locations and health checks

- Backend Compose project: `/home/devops/projects/news-deframer`
- Portal Compose project: `/home/devops/projects/news-deframer-portal`
- Backend health check: `http://127.0.0.1:8080/ping` (must return `pong`)
- Backend build marker: `http://127.0.0.1:8080/build-info`
- Portal check: `http://127.0.0.1:8081/` (currently redirects with HTTP 302)

Never print or copy the `.env` files into logs. They contain production secrets.

## Build and publish

Push the tested commit to `main`. GitHub Actions publishes `service` and
`worker` images to `ghcr.io/andremariscode/news-deframer`. Every build receives
both a movable `main` tag and an immutable `sha-<short-commit>` tag.

Wait until all CI jobs, including tests and both multi-platform image builds,
have succeeded. Use only the `sha-...` tag for production.

## Deploy only the API service first

1. Record the current image and digest:

   ```sh
   cd /home/devops/projects/news-deframer
   docker inspect news-deframer-service-1 \
     --format '{{.Config.Image}} {{.Image}}'
   ```

2. Change only the `service` image in `docker-compose.yml` to the new immutable
   tag, for example:

   ```text
   ghcr.io/andremariscode/news-deframer/service:sha-abcdef0
   ```

3. Validate and pull before recreating anything:

   ```sh
   docker compose config --quiet
   docker compose pull service
   ```

4. Recreate only the API service:

   ```sh
   docker compose up -d --no-deps service
   curl --fail --silent http://127.0.0.1:8080/ping
   curl --fail --silent http://127.0.0.1:8080/build-info
   docker compose ps service
   docker compose logs --since 5m --tail 200 service
   ```

The expected build marker is:

```text
github.com/AndreMarisCode/news-deframer
```

## Deploy workers

Only after the service has remained healthy, replace every active worker image
with the matching immutable worker tag. Validate the Compose file, pull, and
recreate the worker services:

```sh
docker compose config --quiet
docker compose pull ingester thinker thinker2 thinker-fixer thinker-fixer2
docker compose up -d --no-deps ingester thinker thinker2 thinker-fixer thinker-fixer2
docker compose ps
docker compose logs --since 5m --tail 200 ingester thinker thinker2 thinker-fixer thinker-fixer2
```

Do not run the migration binary unless the release explicitly contains a schema
change and that migration has been reviewed.

## Rollback

Restore the previously recorded image reference or pin the previous digest in
`docker-compose.yml`, then recreate only the affected service:

```sh
docker compose config --quiet
docker compose up -d --no-deps service
curl --fail --silent http://127.0.0.1:8080/ping
```

Keep the old image locally until all checks have passed. Do not use `docker image
prune` as part of a deployment.
