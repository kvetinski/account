# Local Kubernetes (kind) Guide

## 1. Create cluster
```bash
kind create cluster --name account
```

## 2. Build and load app image
```bash
docker build -t account:local .
kind load docker-image account:local --name account
```

## 3. Apply infrastructure
```bash
kubectl apply -k k8s
```

Or by namespace group:
```bash
kubectl apply -k k8s/account
kubectl apply -k k8s/observability
```

## 4. Run migration job
```bash
kubectl -n account delete job account-migrate --ignore-not-found
kubectl apply -f k8s/account/migration-job.yaml
kubectl -n account logs -f job/account-migrate
```

## 5. Verify
```bash
kubectl get pods -n account
```

## 6. Port-forward UIs
```bash
kubectl -n account port-forward svc/grafana 3000:3000
kubectl -n account port-forward svc/prometheus 9090:9090
kubectl -n account port-forward svc/jaeger 16686:16686
```

## 7. Call gRPC service locally
```bash
kubectl -n account port-forward svc/account 8080:8080
```

Then try the [gRPC examples](../docs/api.md) against `localhost:8080`.

## Make shortcuts

Run Make from the repository root. The targets explicitly select the `kind-account` context. To use a different local kind cluster, set `KIND_CLUSTER` consistently, for example `make k8s-up KIND_CLUSTER=account-demo`.

| Lifecycle | Effect |
| --- | --- |
| `make k8s-up` | Create or reuse the cluster, build and load the app image, then run `k8s-start`. |
| `make k8s-stop` | Stop the Account and observability workloads. Keep the cluster, services and PostgreSQL volume. |
| `make k8s-start` | Reapply the manifests using the loaded image, run pending migrations and wait for the Account replicas. |
| `make k8s-down-all` | **Delete the entire kind cluster and its data.** |

Stop and migration commands fail if a migration job is active. Wait for it to finish before retrying. `make k8s-refresh` reapplies manifests and restarts the app and observability workloads, leaving PostgreSQL running.

The gRPC forward binds to localhost by default. To listen on all IPv4 interfaces, use `make k8s-pf-account ACCOUNT_FORWARD_ADDRESS=0.0.0.0` only on a trusted network. The local service accepts unauthenticated plaintext calls.

| Task | Target |
| --- | --- |
| Create a cluster or load a new build | `make k8s-kind-create`, `make k8s-load-image` |
| Apply manifests or restart workloads | `make k8s-apply`, `make k8s-refresh` |
| Rerun migrations | `make k8s-migrate` |
| Forward gRPC or PostgreSQL | `make k8s-pf-account`, `make k8s-pf-postgres` |
| Forward observability services | `make k8s-pf-grafana`, `make k8s-pf-jaeger`, `make k8s-pf-prometheus`, `make k8s-pf-cadvisor` |
