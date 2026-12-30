# PostgreSQL migrations

The [SQL pairs](../migrations/) are the schema source for Compose and the integration tests. Version `20250813125114` [creates `accounts`](../migrations/20250813125114_init.up.sql) with a UUID primary key, unique nickname and phone, creation and update timestamps, and a nullable deletion timestamp.

**The [initial down migration](../migrations/20250813125114_init.down.sql) drops the entire table, including soft-deleted rows.** Reapplying it restores the schema only. Use a disposable database for rollback practice.

## Apply and inspect

`make run` starts PostgreSQL 16, waits for its health check and runs `migrate up` before starting the service. Check the result from the repository root with the database running.

```sh
docker compose logs migrate
docker compose run --rm -T migrate version
docker compose exec -T db psql -U account -d account -c 'SELECT version, dirty FROM schema_migrations;'
```

The current version should be `20250813125114` with `dirty = f`. To apply pending files to the running development database, run `docker compose run --rm -T migrate up`. A repeat run with no pending files reports `no change`.

If a migration fails, read its error and inspect which schema changes took effect. Repair the cause before retrying. A dirty version requires reconciliation with the actual schema. Changing the recorded version alone cannot restore lost data.

## Rehearse a rollback in isolation

This shell block creates a new Compose project and a private `account_test` volume. It runs inside a subshell so cleanup also runs on error. It can run alongside the demo.

```sh
(
  set -eu
  project="account-migration-$(date +%s)-$$"
  migration_demo() {
    docker compose -f docker-compose.test.yaml -p "$project" "$@"
  }
  trap 'migration_demo down --volumes' EXIT
  migration_demo up -d --wait db
  migration_demo run --rm -T migrate up
  migration_demo run --rm -T migrate version
  migration_demo run --rm -T migrate down 1
  migration_demo exec -T db psql -U account -d account_test \
    -c "SELECT to_regclass('public.accounts') IS NULL AS table_removed;"
  migration_demo run --rm -T migrate up
  migration_demo run --rm -T migrate version
)
```

With the current single migration, `table_removed` should be true. The two version checks should match. Once more migrations exist, `down 1` undoes only the latest one. Check that migration's specific effects instead.

## Add a change

1. Choose a UTC timestamp greater than the last version. For example, `date -u +%Y%m%d%H%M%S` gives a 14-digit prefix.
2. Create matching `<version>_<description>.up.sql` and `<version>_<description>.down.sql` files in `migrations/`. Preserve already applied files. Document any irreversible operations before running them.
3. Rehearse the new pair in isolation, check the resulting schema and run `make test-up-int-down`. The [repository](../internal/adapters/repository/repository.go) identifies phone and nickname conflicts by the constraint names `accounts_phone_key` and `accounts_nick_key`.
4. Copy each new up file into the [Kubernetes ConfigMap](../k8s/account/migrations-configmap.yaml) under the same filename. Keep its SQL identical. Compose mounts the files directly, while Kubernetes uses this separately maintained copy.

For the local kind cluster, `make k8s-apply` updates the ConfigMap. Then `make k8s-migrate` waits for PostgreSQL, recreates the [migration Job](../k8s/account/migration-job.yaml), waits for completion and prints the logs. The Job mounts the ConfigMap at `/migrations` and reads `POSTGRES_URI` from the account secret. The [app init container](../k8s/account/account-app.yaml) checks for `public.accounts`, so check the Job result for later migrations too.
