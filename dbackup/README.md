# dbackup

A cross-platform CLI tool for backing up and restoring databases.
Supports MySQL, PostgreSQL, MongoDB, and SQLite, with gzip compression,
local storage, scheduled backups, and Slack notifications.

Single binary output — the only runtime dependencies are the DB-specific
CLI tools (`mysqldump`/`mysql`, `pg_dump`/`psql`, `mongodump`/`mongorestore`),
which must be on `PATH` for MySQL, PostgreSQL, and MongoDB respectively.
SQLite needs no external tools.

## Prerequisites

- Go 1.25+
- For MySQL: `mysqldump` and `mysql` on `PATH`
- For PostgreSQL: `pg_dump` and `psql` on `PATH`
- For MongoDB: `mongodump` and `mongorestore` on `PATH`
- SQLite: nothing extra (pure-Go driver)

## Build

```sh
go build -o dbackup.exe .
```

## Configure

Copy the example config and edit it:

```sh
cp configs/config.example.yaml config.yaml
```

`dbackup` looks for `config.yaml` in the current directory (or `$HOME/.dbackup`)
by default, or use `--config path/to/file.yaml`.

## Usage

```sh
# Verify dbackup can reach the database
dbackup test-connection
dbackup test-connection --type sqlite --name ./mydb.db

# Run a one-off backup (uploads to configured storage)
dbackup backup
dbackup backup --type full --tables users,orders

# List available backups
dbackup restore --list

# Restore the most recently listed backup
dbackup restore --key mydatabase_full_2026-08-07T12-00-00.sql.gz

# Restore only specific tables, dropping them first
dbackup restore --key <file> --tables users --drop-existing

# Run continuously, backing up on the configured cron schedule
dbackup schedule
```

Global flags (`--config`, `-v/--verbose`) apply to every subcommand.

## Notes on cloud storage

`storage.type: s3 | gcs | azure` are recognized in config but not yet
implemented — they return a clear "not yet implemented" error. Only
`storage.type: local` (the default) currently works. See
`internal/storage/{s3,gcs,azure}.go` for where to wire up the respective
SDKs.

Incremental/differential backup types are likewise recognized but not
implemented for any database yet; use `full`.
