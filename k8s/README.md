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

Then use `grpcurl` against `localhost:8080`.

## Make shortcuts

`make k8s-up` creates or reuses the local `account` kind cluster, loads the app image, applies the manifests and runs the migration job. `make k8s-down-all` removes the cluster and its data.

| Task | Target |
| --- | --- |
| Create a cluster or load a new build | `make k8s-kind-create`, `make k8s-load-image` |
| Apply manifests or restart workloads | `make k8s-apply`, `make k8s-refresh` |
| Rerun migrations | `make k8s-migrate` |
| Forward gRPC or PostgreSQL | `make k8s-pf-account`, `make k8s-pf-postgres` |
| Forward observability services | `make k8s-pf-grafana`, `make k8s-pf-jaeger`, `make k8s-pf-prometheus`, `make k8s-pf-cadvisor` |
