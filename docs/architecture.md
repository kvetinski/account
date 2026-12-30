# How an account request works

The service runs one Go process with two listeners. Clients call [four unary RPCs](api.md) on port 8080. Prometheus can scrape `/metrics` on port 9091. PostgreSQL holds the accounts.

```mermaid
flowchart TD
    Client[Internal client] -->|gRPC 8080| Adapter
    Adapter[gRPC adapter] --> Service[Account service]
    Service -->|Repository interface| Repo[SQL repository]
    Adapter -.-> Domain[Account and domain errors]
    Service -.-> Domain
    Repo -.-> Domain
    Repo -->|SQL| PG[(PostgreSQL)]
    Migrate[Migration job] -->|Apply schema| PG
```

Solid arrows follow calls. Dotted arrows show packages that use the [shared account type and error values](../internal/domain/account.go). The [service](../internal/service/account/service.go) defines the repository interface it needs. [Startup code](../cmd/account/main.go) supplies the SQL implementation. Unit tests can supply a fake through the same interface.

## Creating an account

1. The [gRPC adapter](../internal/adapters/grpcapi/server.go) extracts the phone. The service trims it and checks the digit pattern before touching the database.
2. The service generates a UUID and a nickname. The [repository](../internal/adapters/repository/repository.go) uses a single `INSERT ... RETURNING` to fetch the stored row, including timestamps set by PostgreSQL.
3. PostgreSQL enforces uniqueness even if two requests arrive together. A collision on `accounts_nick_key` makes the service try a new nickname with the same UUID, up to ten attempts in total. A conflict on `accounts_phone_key` ends the request immediately.
4. The adapter converts the result to `AccountResponse`. A duplicate phone or exhausted nickname retries produce `AlreadyExists`. Unexpected errors produce a generic `Internal` response.

Reading, renaming and deleting all require `deleted_at IS NULL`. Deletion sets `deleted_at` and `updated_at` in one update. The row retains its unique phone and nickname, so a later lookup returns `NotFound` and a new registration with that phone returns `AlreadyExists`.

## Startup and shutdown

[Compose](../docker-compose.yaml) waits for a healthy PostgreSQL instance, runs the [migrations](migrations.md) and starts the app after the migrator exits successfully. A direct binary launch requires a migrated database. The process checks connectivity with `Ping`, registers metrics and starts both listeners.

The [configuration](../config/config.go) reads `POSTGRES_URI`, `GRPC_ADDR` and `METRICS_ADDR` from the environment. On SIGTERM or SIGINT the process allows up to ten seconds for HTTP and gRPC shutdown, then forces any remaining gRPC calls to stop. It closes the database and flushes traces on exit.

## Metrics and traces

```mermaid
flowchart TD
    Grafana -->|queries| Prometheus
    Prometheus -->|scrapes /metrics| App[Account service]
    Prometheus -->|scrapes| cAdvisor
    App -->|OTLP gRPC 4317| Collector[OpenTelemetry Collector]
    Collector --> Jaeger
```

The [unary interceptor](../internal/adapters/grpcapi/interceptors.go) logs method, status and elapsed time. The [metrics package](../internal/telemetry/metrics.go) measures calls in flight, request and SQL durations, and database pool usage. Go and process metrics share the same endpoint.

Tracing is off by default. When enabled, the gRPC stats handler records spans and the [tracer](../internal/telemetry/tracing.go) exports batches to the collector. See the [optional profiles and queries](observability.md).
