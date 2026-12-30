#!/bin/sh
# Exercise the README on its normal ports, with a volume reserved for this run.
set -eu

for tool in grpcurl jq curl; do
    command -v "$tool" >/dev/null || { echo "Missing $tool" >&2; exit 1; }
done

export COMPOSE_PROJECT_NAME="account-demo-$(date +%s)-$$"
export COMPOSE_FILE=docker-compose.yaml
export COMPOSE_PROFILES=""
trap 'docker compose down --volumes --rmi local' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

start_demo() {
    make run
    curl -fsS --retry 10 --retry-delay 1 --retry-connrefused \
        http://localhost:9091/metrics >/dev/null
}

account_rpc() {
    grpcurl -max-time 10 -plaintext -import-path proto -proto account/v1/account.proto \
        -d "$2" localhost:8080 "account.v1.AccountService/$1"
}

check_account() {
    current=$(account_rpc GetAccount "$by_id")
    echo "$current" | jq -e --argjson original "$created" '.account == $original.account' >/dev/null
}

start_demo
created=$(account_rpc CreateAccount '{"phone":"+15555550110"}')
by_id=$(echo "$created" | jq -ce 'select(.account.id and .account.nick) | {id: .account.id}')
check_account
curl -fsS http://localhost:9091/metrics | grep '^account_grpc_requests_total{.*method="GetAccount"'

make test-up-int-down
check_account
make down
start_demo
check_account
echo "Demo account survived integration tests and a restart."
