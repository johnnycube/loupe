---
title: Configuration
description: Every LOUPE_ environment variable with its default and effect, the paths, port and user of the container, and the import command.
weight: 80
---

loupe is configured with environment variables. All of them start with `LOUPE_`, all are optional, and they are read once at
the start. There is no configuration file and there are no flags.

## Environment variables

`LOUPE_HTTP_ADDR`, default: all interfaces
: The address to listen on, such as `127.0.0.1`. Write IPv6 in brackets: `[::1]`.

`LOUPE_HTTP_PORT`, default `8787`
: The port to listen on.

`LOUPE_ALLOWED_HOSTS`, default: none
: Host names under which loupe may be opened, separated by commas, without port. Needed for every name except `localhost`;
  IP addresses always work. See [Reverse proxy](/docs/reverse-proxy#tell-loupe-its-name).

`LOUPE_CONFIG_DIR`, default: gallery-dl's own folder, `~/.config/gallery-dl`
: The folder with the [config files a source can name](/docs/gallery-dl-config#config-files-on-the-server). A source cannot use
  a file from anywhere else. gallery-dl's global configuration is not moved by it.

`LOUPE_ALLOW_COMMANDS_FROM_WEB`, default `false`
: With `true`, shared and inline configs may contain every gallery-dl option instead of
  [the checked ones](/docs/gallery-dl-options). Everyone who can open loupe can then run commands on the server as loupe's user,
  so use it only [behind a login](/docs/security#what-the-browser-cannot-set). loupe prints a warning at every start.

`LOUPE_POLL_MINUTES`, default `15`
: Minutes between two polls of all sources. At least 1: with `0` or less loupe crashes after the first poll.

`LOUPE_PER_SOURCE`, default `50`
: How many of the newest pictures of a source a poll looks at.

`LOUPE_RESCAN_MAX`, default `100000`
: Where a full scan of one source stops. It reads in steps of 1000, so the value is in effect rounded up to the next 1000.

`LOUPE_GDL_TIMEOUT_SEC`, default `120`
: Seconds one call of gallery-dl may take. A full scan makes one call per 1000 pictures.

`LOUPE_GALLERY_DL`, default `gallery-dl`
: The gallery-dl program: a name that is looked up in `PATH`, or a path.

`LOUPE_PRELOAD_DEPTH`, default `3`
: How many of the next pictures the browser loads in advance. It does not go below one: the next picture always lies behind
  the current one, also with `0`. When the page opens, the first three are loaded whatever the value is.

`LOUPE_DB_DRIVER`, default `sqlite`
: `sqlite`, `postgres` or `mysql`; `mariadb` is the same as `mysql`.

`LOUPE_DB_DSN`, default for SQLite `data/loupe.db`
: Where the database is. Required for the other two. See [Data and databases](/docs/database).

A value that should be a number and is not, such as `15m`, is ignored without a message, and the default applies. The first
lines of the log and the Sources page say which interval is in effect. `LOUPE_ALLOW_COMMANDS_FROM_WEB` takes `true` or `false`,
also as `1` or `0`. Anything else, such as `yes`, counts as `false`, and the log says so.

## The container

| What | Value |
|---|---|
| Image | `ghcr.io/johnnycube/loupe`, linux/amd64 |
| Port | 8787 |
| User | `loupe`, uid and gid 1000 |
| Data | `/app/data`, declared as a volume |
| gallery-dl's configuration | `/app/.config/gallery-dl/config.json`, see [Sites that need a login](/docs/gallery-dl-config) |
| Config files for single sources | `/app/.config/gallery-dl/` |
| Health check | `GET http://localhost:8787/api/stats` every 30 seconds |

To use another port, change the left side of the mapping (`127.0.0.1:9000:8787`) and leave `LOUPE_HTTP_PORT` alone. The
health check always asks port 8787, so a container that listens on another one is reported as unhealthy although it works.

## Commands

| Command | What it does |
|---|---|
| `loupe` | Starts the service. Other arguments are ignored |
| `loupe import [file]` | Copies the data of a `store.json`, the format loupe used before it had a database, into the configured database and exits. Without a file it reads `data/store.json` |

Import once. A second run keeps your decisions, but it sets the sources and collections of the file back to what the file
says: names, descriptions, addresses, gallery-dl configs and members. Sources you added later stay as they are. The gallery-dl configs in the file are copied as they are and
[checked](/docs/gallery-dl-config#what-the-browser-accepts) at the first poll.

## Log

loupe writes to standard output: the version of gallery-dl, a warning about `LOUPE_ALLOW_COMMANDS_FROM_WEB` if there is
one, the address, and database errors, which start with `db error`.
Why a source could not be polled is not in the log but at the source, in red, and in [the API](/docs/api) as `lastError`.
