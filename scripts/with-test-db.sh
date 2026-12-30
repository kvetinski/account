#!/bin/sh
# Run the supplied command against a freshly migrated, disposable database.
set -eu

project="account-test-$(date +%s)-$$"
compose() {
    docker compose -p "$project" -f docker-compose.test.yaml "$@"
}

trap 'compose down --volumes' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

compose up -d --wait db
compose run --rm -T migrate up
address=$(compose port db 5432)
export TEST_POSTGRES_URI="postgres://account:account@$address/account_test?sslmode=disable"
"$@"
