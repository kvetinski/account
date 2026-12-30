.PHONY: build check-demo test test-race test-integration test-up-int-down proto run run-tracing run-metrics run-observability down \
	k8s-kind-create k8s-kind-delete k8s-load-image k8s-apply k8s-delete \
	k8s-migrate k8s-pf-grafana k8s-pf-prometheus k8s-pf-jaeger k8s-pf-account k8s-pf-postgres k8s-pf-cadvisor \
	k8s-refresh k8s-up k8s-down-all k8s-stop k8s-start k8s-clear-migration

build:
	go build -o bin/account ./cmd/account

test:
	go test ./...

test-race:
	go test -race -count=1 ./...

INTEGRATION_TEST = go test -race -count=1 -tags=integration -run '^TestIntegration' ./...

test-up-int-down:
	@sh scripts/with-test-db.sh $(INTEGRATION_TEST)

test-integration:
	$(INTEGRATION_TEST)

check-demo:
	@sh scripts/check-demo.sh

proto:
	@PATH="$$PATH:$$HOME/go/bin" protoc \
		--go_out=. --go_opt=module=github.com/kvetinski/account \
		--go-grpc_out=. --go-grpc_opt=module=github.com/kvetinski/account \
		proto/account/v1/account.proto

run:
	docker compose up --build -d

run-tracing:
	OTEL_ENABLED=true docker compose --profile tracing up --build -d

run-metrics:
	docker compose --profile metrics up --build -d

run-observability:
	OTEL_ENABLED=true docker compose --profile tracing --profile metrics up --build -d

down:
	docker compose --profile tracing --profile metrics down --remove-orphans

KIND_CLUSTER ?= account
ACCOUNT_FORWARD_ADDRESS ?= localhost
KUBECTL = kubectl --context "kind-$(KIND_CLUSTER)"
ACCOUNT_KUBECTL = $(KUBECTL) -n account
APP_DEPLOYMENTS := deployment/account deployment/grafana deployment/jaeger \
	deployment/otel-collector deployment/prometheus

k8s-kind-create:
	@set -e; \
	clusters=$$(kind get clusters); \
	if ! printf '%s\n' "$$clusters" | grep -Fxq -- "$(KIND_CLUSTER)"; then \
		kind create cluster --name "$(KIND_CLUSTER)"; \
	fi

k8s-kind-delete:
	timeout 120s kind delete cluster --name "$(KIND_CLUSTER)"

k8s-load-image:
	docker build -t account:local .
	kind load docker-image account:local --name "$(KIND_CLUSTER)"

k8s-apply:
	timeout 60s $(KUBECTL) --request-timeout=20s apply -k k8s

k8s-refresh: k8s-apply
	@set -e; \
	for workload in $(APP_DEPLOYMENTS) daemonset/cadvisor; do \
		$(ACCOUNT_KUBECTL) rollout restart "$$workload"; \
	done

k8s-delete:
	timeout 40s $(KUBECTL) --request-timeout=20s delete -k k8s --ignore-not-found --wait=false

# A second invocation must not interrupt a running schema change.
k8s-clear-migration:
	@set -e; \
	active=$$($(ACCOUNT_KUBECTL) get job/account-migrate --ignore-not-found -o jsonpath='{.status.active}'); \
	if [ "$${active:-0}" -gt 0 ]; then \
		echo "account-migrate is running. Wait for it to finish and retry." >&2; \
		exit 1; \
	fi
	$(ACCOUNT_KUBECTL) delete job/account-migrate --ignore-not-found --timeout=60s

k8s-migrate: k8s-clear-migration
	@if ! $(ACCOUNT_KUBECTL) rollout status deployment/postgres --timeout=420s; then \
		$(ACCOUNT_KUBECTL) get pods -o wide; \
		$(ACCOUNT_KUBECTL) describe deployment/postgres; \
		$(ACCOUNT_KUBECTL) logs deploy/postgres --tail=200; \
		exit 1; \
	fi
	$(KUBECTL) apply -f k8s/account/migration-job.yaml
	@if ! $(ACCOUNT_KUBECTL) wait --for=condition=complete --timeout=420s job/account-migrate; then \
		$(ACCOUNT_KUBECTL) describe job/account-migrate; \
		$(ACCOUNT_KUBECTL) logs job/account-migrate; \
		exit 1; \
	fi
	$(ACCOUNT_KUBECTL) logs job/account-migrate

k8s-pf-grafana:
	$(ACCOUNT_KUBECTL) port-forward svc/grafana 3000:3000

k8s-pf-prometheus:
	$(ACCOUNT_KUBECTL) port-forward svc/prometheus 9090:9090

k8s-pf-jaeger:
	$(ACCOUNT_KUBECTL) port-forward svc/jaeger 16686:16686

k8s-pf-account:
	$(ACCOUNT_KUBECTL) port-forward --address "$(ACCOUNT_FORWARD_ADDRESS)" svc/account 8080:8080

k8s-pf-cadvisor:
	$(ACCOUNT_KUBECTL) port-forward svc/cadvisor 8081:8080

k8s-pf-postgres:
	$(ACCOUNT_KUBECTL) port-forward svc/postgres 5432:5432

k8s-up: k8s-kind-create
	$(MAKE) k8s-load-image
	$(MAKE) k8s-start

k8s-down-all: k8s-kind-delete

# Stop only the manifest workloads. Keep the namespace, services and Postgres PVC.
k8s-stop: k8s-clear-migration
	$(ACCOUNT_KUBECTL) delete hpa/account daemonset/cadvisor --ignore-not-found --timeout=60s
	$(ACCOUNT_KUBECTL) scale $(APP_DEPLOYMENTS) --replicas=0 --timeout=60s
	$(ACCOUNT_KUBECTL) scale deployment/postgres --replicas=0 --timeout=60s

k8s-start: k8s-apply
	$(MAKE) k8s-migrate
	$(ACCOUNT_KUBECTL) rollout status deployment/account --timeout=420s
