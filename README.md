# Mini-Scan

This project simulates an internet scanning tool in order to demonstrate the data processing. It has a `scanner` and an `ingester` service, which both depend on a Google Pub/Sub emulator. The `scanner` publishes scan results to the topic. The `ingester` pulls scan results from the subscription, maintains an up-to-date record of each unique `(ip, port, service)`, and persists the data in a postgres database.

## Initialize Database

The `ingester` service depends on the database and its schema. Use the `cli` to create the database and initialize its schema.

The `cli` container is a [cobra CLI](https://github.com/spf13/cobra) that exposes commands for initializing the application database. The CLI uses [goose](https://github.com/pressly/goose) for executing the SQL migration files against the application database and managing the schema by timestamped versions.

Build the `cli`:

```shell
docker compose build cli
```

Run the `postgres` container:

```shell
docker compose up -d postgres
```

To create a database (the application's environment variables assume the name `mini_scan`):

```shell
docker compose run --rm cli create db <name>
```

To drop a database:

```shell
docker compose run --rm cli drop db <name>
```

To create a new SQL migration file:

```shell
docker compose run --rm cli create migration <name>
```

You must rebuild the `cli` image after adding new migrations.

To run all migrations through goose:

```shell
docker compose run --rm cli migrate up
```

The `goose` tool maintains its own table tracking which migrations have been run. The `up` command will only run migrations that have yet to be run, allowing the lifecycle of the database schemas to exist in version control.

To roll back a migration through goose:

```shell
docker compose run --rm cli migrate down
```

For troubleshooting the `postgres` container, you can exec into it with this command:

```shell
docker exec -it postgres psql -U postgres postgres
\c mini_scan
```

## Run

```shell
docker compose up
```

## Manual Testing

Exec into the `postgres` container:

```shell
docker exec -it postgres psql -U postgres postgres
\c mini_scan
```

Spot-checking rows:

```sql
SELECT * from scans;
```

Ensuring no duplicate rows of ip, port, service combinations:

```sql
SELECT
    COUNT(*) AS total_rows,
    COUNT(DISTINCT ip || ':' || port || ':' || service) AS distinct_rows
FROM scans;
```

## Run Unit Tests

The unit tests are written using Ginkgo.

Run all the tests:

```shell
go test ./... -v
```

Run a single test suite:

```shell
go test ./config -v
```