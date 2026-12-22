# Go Application Template

Template repository for HTTP services written in Go and intended to run in Docker/Kubernetes.

Replace this paragraph with the project-specific description: what the service owns, which external systems it talks to, and which API or background jobs it exposes.

## What Is Included

- HTTP API generated from OpenAPI with `oapi-codegen`.
- PostgreSQL queries generated with `sqlc`.
- Goose migrations.
- Transaction helper for PostgreSQL-backed use cases.
- JSON logging with build metadata.
- Liveness/readiness probes.
- Docker image build with version, commit hash, and build time.
- Basic lint, format, generation, and test commands.

## Requirements

- Go 1.27
- Docker
- `sqlc`
- `oapi-codegen`
- `yq`
- `golangci-lint`
- `mockgen` is run through `go run go.uber.org/mock/mockgen@v0.6.0`

## Configuration

Configuration is read from environment variables in `internal/app/config.go`.

| Variable | Default | Description |
| --- | --- | --- |
| `IMAGE_NAME` | `docker.io/fr33dman/go-template` | Docker image name used by `make build`. |
| `LOGGER_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, or `error`. Logs are always JSON. |
| `SERVER_HOST` | `0.0.0.0` | Host for API and probes servers. |
| `SERVER_API_PORT` | `8000` | HTTP API port. |
| `SERVER_HEALTHCHECK_PORT` | `8081` | Liveness/readiness probes port. |
| `SERVER_METRICS_PORT` | `9090` | Reserved metrics port. |
| `EMBEDDINGS_CONFIG_YAML` | | YAML embedding providers and model allowlist. Takes precedence over `EMBEDDINGS_CONFIG_BASE64`. |
| `EMBEDDINGS_CONFIG_BASE64` | required if YAML is unset | Base64-encoded YAML embedding providers and model allowlist. |

Embedding configuration is loaded by `internal/clients/embeddings` at startup.
The YAML shape is:

```yaml
providers:
  - name: openai
    type: openai_compatible
    base_url: https://api.openai.com/v1
    api_key_env_var: OPENAI_API_KEY
    timeout: 30s
models:
  - name: text-embedding-3-small
    provider: openai
    upstream_model: text-embedding-3-small
    dimensions: 1536
    max_input_tokens: 8191
    multilingual: true
    enabled: true
```

Only enabled models from this allowlist are exposed by `GET /models` and accepted
by `POST /generate`.

`api_key_env_var` names the environment variable containing the provider's API
key. Set that variable in the service environment before startup (for example,
`OPENAI_API_KEY`). Every configured provider requires a non-empty key. The service
loads the key once at startup and exits with a configuration error if the
variable is missing or empty.

## Commands

```sh
make init
```

Initializes local files and dependencies.

```sh
make gen
```

Runs SQL and OpenAPI code generation.

```sh
make sqlcgen
```

Runs only SQL code generation from `sql/queries/sqlc.yaml`.

```sh
make test
```

Runs Go tests.

```sh
make lint
```

Runs `golangci-lint`.

```sh
make format
```

Formats Go files.

```sh
make build
```

Builds the Docker image. The image tag and binary metadata are derived from:

- `VERSION`: `git describe --tags --always`
- `COMMIT_HASH`: last commit short hash
- `DATETIME`: UTC build time

These values are passed to the image build and written into `internal/build`.

## GitHub Actions

Pull requests run tests, linters, and a BuildKit image build without publishing
the image. Each operation runs as a separate GitHub Actions job. Pushing a Git
tag builds and publishes the image to Docker Hub.

Configure the following repository settings before using the release workflow:

- repository variable `DOCKERHUB_REPOSITORY`, for example `my-user/my-service`;
- repository or organization secret `DOCKERHUB_USERNAME`;
- repository or organization secret `DOCKERHUB_TOKEN` containing a Docker Hub access token.

Organization secrets must be available to this repository.

The release workflow publishes the image with the exact Git tag as its Docker
tag.

The workflows use `k8s-runners` for all jobs. The ARC runners must support
GitHub Actions container jobs and reach the BuildKit server at
`tcp://buildkitd.buildkit.svc.cluster.local:1234`. Image jobs use
`moby/buildkit:v0.33.0-ubuntu` and `buildctl` to build images; releases also
push images to Docker Hub.

## API

The API contract is defined in `api/openapi.yml`.

Generated files:

- `internal/server/gen/server.gen.go`
- `internal/server/gen/spec.gen.go`
- `internal/server/gen/types.gen.go`

After editing OpenAPI, run:

```sh
make gen
```

## Database

Migrations live in `sql/migrations`.

SQL queries live under `sql/queries/<repository>/`.

The sqlc configuration is `sql/queries/sqlc.yaml`. Generated repository code is written to `internal/repo/<repository>/sqlc`.

After editing SQL queries or sqlc config, run:

```sh
make sqlcgen
```

## Runtime

The main API server is started by `cmd/server`.

The migration binary is started by `cmd/migrate`.

The application handles `SIGINT` and `SIGTERM`, gracefully shuts down API and probes servers, and closes the PostgreSQL pool.

Logs are emitted as JSON and include the application version.

## Kubernetes

Kubernetes manifests are under `deploy/` and use the `embedding-system` namespace.
The Deployment reads the provider YAML from `providers-config` and supplies
`OLLAMA_LOCAL_KEY` as an example environment variable. Replace the example value
with a reference to a Kubernetes Secret containing the real key and add
corresponding environment variables for any additional providers.

The manifests use `docker.io/fr33dman/go-template:latest` as the template
image. Override it in an application overlay or update the `images` section in
`deploy/kustomization.yaml` for the concrete Docker Hub repository and tag.

Apply the base manifests with:

```sh
kubectl apply -k deploy/
```
