# Local observability

The app exposes [Prometheus metrics](http://localhost:9091/metrics) on every start. Use the [quick start](../readme.md) to send requests before opening a dashboard.

| Command | What to open |
| --- | --- |
| `make run-tracing` | Find `account-service` traces in [Jaeger](http://localhost:16686). |
| `make run-metrics` | Query [Prometheus](http://localhost:9090), inspect [cAdvisor](http://localhost:8081/metrics) or open [Grafana](http://localhost:3000). |
| `make run-observability` | Start both profiles together. |
| `make down` | Stop the app and both profiles. Keep the PostgreSQL volume. |

Sign in to the local Grafana instance with `admin` for both fields. Open **Account → Account Service Observability** to see gRPC, query, pool, runtime and container metrics. The metrics profile runs cAdvisor with privileged access to the Linux host and needs `/dev/kmsg`.

The tracing targets set `OTEL_ENABLED=true`. The app exports OTLP over gRPC to `otel-collector:4317`. The [collector](../deploy/otel-collector.yaml) forwards spans to Jaeger.

## PromQL examples

| Measurement | Query |
| --- | --- |
| gRPC RPS by method | `sum(rate(account_grpc_requests_total[1m])) by (method)` |
| gRPC p95 latency by method | `histogram_quantile(0.95, sum(rate(account_grpc_request_duration_seconds_bucket[5m])) by (le, method))` |
| DB QPS by method | `sum(rate(account_db_queries_total[1m])) by (method)` |
| DB p95 by method | `histogram_quantile(0.95, sum(rate(account_db_query_duration_seconds_bucket[5m])) by (le, method))` |
| DB pool open connections | `max by (pod) (account_db_pool_open_connections)` |
| DB pool in-use connections | `max by (pod) (account_db_pool_in_use_connections)` |
| DB pool idle connections | `max by (pod) (account_db_pool_idle_connections)` |
| DB pool wait count per second | `rate(account_db_pool_wait_count_total[1m])` |
| DB pool avg wait duration (ms) | `1000 * rate(account_db_pool_wait_duration_seconds_total[1m]) / clamp_min(rate(account_db_pool_wait_count_total[1m]), 1e-9)` |
| Go CPU seconds | `rate(process_cpu_seconds_total[1m])` |
| Go memory RSS | `process_resident_memory_bytes` |
| Container CPU by container | `sum(rate(container_cpu_usage_seconds_total[1m])) by (name)` |
| Container memory working set | `sum(container_memory_working_set_bytes) by (name)` |
