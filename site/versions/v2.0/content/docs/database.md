---
title: Data and databases
description: What loupe stores and where, and how to run it on PostgreSQL, MySQL or MariaDB instead of the built-in SQLite file.
weight: 90
---

loupe stores the addresses and titles of pictures, your decisions, the sources and collections, and the gallery-dl configs
you typed in. It never stores pictures. By default all of it is in one SQLite file, `data/loupe.db`, below the directory
loupe is started in; in the container that is `/app/data/loupe.db`.

SQLite is enough for one household and needs no setup. Use PostgreSQL or MySQL when you already run one and want loupe in
its backups. The tables are created and updated at every start, whatever the database is.

## PostgreSQL

```yaml {filename="compose.yaml"}
services:
  loupe:
    image: ghcr.io/johnnycube/loupe:v{{< version >}}
    restart: unless-stopped
    ports:
      - "127.0.0.1:8787:8787"
    environment:
      LOUPE_DB_DRIVER: postgres
      LOUPE_DB_DSN: postgres://loupe:change-me@db:5432/loupe?sslmode=disable
    depends_on:
      db:
        condition: service_healthy

  db:
    image: postgres:18
    restart: unless-stopped
    environment:
      POSTGRES_USER: loupe
      POSTGRES_PASSWORD: change-me
      POSTGRES_DB: loupe
    volumes:
      - loupe-pgdata:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U loupe -d loupe"]
      interval: 5s
      timeout: 3s
      retries: 10

volumes:
  loupe-pgdata:
```

loupe connects once at the start and exits when that fails, which is why it waits for the health check here.

> [!WARNING]
> In version {{< version >}}, titles longer than 120 bytes with letters outside ASCII can make PostgreSQL refuse a whole
> batch of new pictures. [What it looks like and what to do](/docs/troubleshooting#db-error-mergeextracted-error-invalid-byte-sequence-for-encoding-utf8).

## MySQL and MariaDB

```sh
LOUPE_DB_DRIVER=mysql
LOUPE_DB_DSN='loupe:change-me@tcp(db.example.org:3306)/loupe?parseTime=true'
```

Create the database and the user first. The format of the address is that of the
[Go driver](https://github.com/go-sql-driver/mysql#dsn-data-source-name).

## SQLite at another place

```sh
LOUPE_DB_DSN='file:/srv/loupe/loupe.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)'
```

The part after the question mark is what loupe uses by default. Keep it when you change the path, because your value
replaces the default as a whole. Missing directories are created. Keep the file on a local disk: SQLite's WAL mode does not
work on network file systems.

## Change the database later

There is no command that moves the data from one database to another. The change starts with an empty one, and every picture
is new again. Choose before you have decided on a few thousand.

## What is in it

| Table | Contents |
|---|---|
| `sources` | Name, address, description, inline config, last poll and last error of each source |
| `collections` | Name and members |
| `configs` | The shared gallery-dl configs, as plain text |
| `items` | One row per picture and source: address, preview address, title, decision, dates |
| `app_state` | Time and result of the last poll |
| `goose_db_version` | Which schema changes have been applied |
