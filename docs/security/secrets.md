# Container runtime configuration

The runtime image expects configuration to be provided entirely by the
orchestrator at container start, through environment variables. The application
needs no secrets: every route is a read-only GET, so there is no CSRF token or
key to provision or rotate. Missing variables cause the
application to exit with a clear error message, preventing an unexpectedly
insecure default.

## Local development

The application reads only the process environment and does not load a `.env`
file. Local developers copy `.env.template` to `.env`, provide explicit values
for each variable, and start the app with `make run` (or `make local` for live
reload), which exports `.env` first. The container image does not read a
bind-mounted `.env` file.

## Required configuration

The application requires the following environment variables at runtime:

* `SERVER_ADDRESS`
* `CSRF_SECURE` (`true` behind production HTTPS, `false` for local HTTP); it
  controls the secure response headers (HSTS). The name is historical and is kept
  so deployed stacks need no change

Swarm services should set these through `--env` flags or their compose
equivalents. The Dockerfile defaults `SERVER_ADDRESS=:3000` and
`CSRF_SECURE=true`.

## Upgrading from the CSRF key

Earlier versions required a `csrf_key` Docker Swarm secret (or `CSRF_KEY` /
`CSRF_KEY_FILE`). Those values are now ignored. Existing deployments keep working
with the secret still mounted; remove it from the stack and run
`docker secret rm csrf_key` whenever convenient.
