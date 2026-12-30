# Account Service

A Go gRPC service for creating accounts by phone number, looking them up by UUID, changing nicknames and soft-deleting accounts. PostgreSQL enforces unique phones and nicknames. The service generates the initial nickname and retries collisions.

## Run locally

Use Docker with Compose v2 and Make. Run the following commands from the repository root. The demo needs free loopback ports **5432** for PostgreSQL, **8080** for gRPC and **9091** for metrics. Docker builds the Go binary. The example requests use `grpcurl` and `curl`.

```sh
make run
docker compose ps -a
```

Wait for `db` to be healthy, `migrate` to exit with code 0 and `app` to be running. If startup fails, inspect `docker compose logs db migrate app`.

### Create and read an account

```sh
grpcurl -plaintext -import-path proto -proto account/v1/account.proto \
  -d '{"phone":"+15555550110"}' \
  localhost:8080 account.v1.AccountService/CreateAccount
```

The response includes a generated UUID and nickname. An example response looks like this.

```json
{
  "account": {
    "id": "b1ee1cb4-7188-4446-85dc-5db61716d48b",
    "nick": "@hang3tm4no",
    "phone": "+15555550110",
    "createdAt": "2026-12-30T06:50:18.606155Z",
    "updatedAt": "2026-12-30T06:50:18.606155Z"
  }
}
```

Replace the example UUID with the one you received. The second command shows a request counter for each method and status.

```sh
grpcurl -plaintext -import-path proto -proto account/v1/account.proto \
  -d '{"id":"b1ee1cb4-7188-4446-85dc-5db61716d48b"}' \
  localhost:8080 account.v1.AccountService/GetAccount

curl -fsS http://localhost:9091/metrics | grep '^account_grpc_requests_total'
```

Repeating the phone returns `AlreadyExists`, even after soft deletion. Use a fresh phone for another account. The service uses plaintext gRPC and local demo credentials. Compose publishes its ports on loopback.

### Stop or reset

Run `docker compose down` to stop the demo. The account will still be there after the next `make run`. Use `make down` to also stop the optional profiles.

**Reset only when you want to delete local accounts.** Running `docker compose down -v` removes the PostgreSQL volume.

## Run tests

Use Go 1.24 or newer as specified in [go.mod](go.mod). Race detection also requires CGO and a C compiler. The integration suites run a separate gRPC server and connect to PostgreSQL.

| Command | Scope |
| --- | --- |
| `make test` | Service and in-memory gRPC unit tests |
| `make test-race` | Unit tests with Go race detection |
| `make test-up-int-down` | Start disposable PostgreSQL 16, apply migrations, run repository and gRPC tests with race detection and remove the test project |
| `make test-integration` | Run the same integration suites against a pre-migrated `account_test` database specified by `TEST_POSTGRES_URI` |

The disposable target uses Docker Compose v2, a dynamic loopback port and a private volume. You can leave the demo running. The suites reject the development database and clean up their own records by UUID.

[GitHub Actions](.github/workflows/ci.yml) verifies dependencies, runs vet, builds the service and runs both race-enabled suites on pushes and pull requests.

### Verify the full demo

With the three demo ports free, run `make check-demo`. This requires the test tools above plus `grpcurl`, `jq` and `curl`. It starts a temporary demo, creates an account, checks the RPC counter and verifies that the same account survives the integration suites and a restart. It removes its own demo volume on exit.

## Further reading

- [Request flow, storage and telemetry](docs/architecture.md)
- [gRPC examples and error codes](docs/api.md) and [protobuf contract](proto/account/v1/account.proto)
- [Database migrations and rollback rehearsal](docs/migrations.md)
- [Optional tracing, dashboards and PromQL examples](docs/observability.md)
- [Local Kubernetes with kind](k8s/README.md) using `make k8s-up` and `make k8s-down-all`

## License

[MIT](LICENSE)
