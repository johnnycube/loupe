---
title: Backup and upgrade
description: Copy loupe's SQLite database safely while it runs, restore it, upgrade from 1.0 to 2.0, and check the signature of the image.
weight: 100
---

The database is the only thing to back up, plus gallery-dl's configuration if you have one. With SQLite, let the database
write the copy. Do not copy `loupe.db` alone: new decisions are in the file beside it, `loupe.db-wal`, for a long time.

After an evening with loupe the directory can look like this. The database file is almost empty, and everything is in the
WAL:

```text
-rw-r--r--    1 loupe    loupe         4096 loupe.db
-rw-r--r--    1 loupe    loupe        32768 loupe.db-shm
-rw-r--r--    1 loupe    loupe      1021792 loupe.db-wal
```

## Back up SQLite

loupe can keep running. The image has no `sqlite3` program but it has Python, which can do the same:

```sh
docker exec loupe python3 -c "import sqlite3; sqlite3.connect('/app/data/loupe.db').execute(\"VACUUM INTO '/app/data/backup.db'\")"
docker cp loupe:/app/data/backup.db ./loupe-backup.db
docker exec loupe rm /app/data/backup.db
```

For the binary: `sqlite3 data/loupe.db "VACUUM INTO 'loupe-backup.db'"`. The target must not exist yet. If you would rather
copy files, stop loupe first and copy the whole directory.

The copy contains the gallery-dl configs you typed in, with their passwords. Store it accordingly.

## Restore it

Into a new container, before its first start:

```sh
docker volume create loupe-data
docker create --name loupe --restart unless-stopped \
  -p 127.0.0.1:8787:8787 -v loupe-data:/app/data ghcr.io/johnnycube/loupe:v{{< version >}}
docker cp loupe-backup.db loupe:/app/data/loupe.db
docker run --rm --user 0 --entrypoint chown -v loupe-data:/app/data \
  ghcr.io/johnnycube/loupe:v{{< version >}} -R loupe:loupe /app/data
docker start loupe
```

In an existing volume, delete `loupe.db-wal` and `loupe.db-shm` as well while loupe is stopped. They belong to the old
database.

## PostgreSQL and MySQL

Use the tools of the database:

```sh
docker compose exec -T db pg_dump -U loupe loupe > loupe.sql
```

## Upgrade

1. Back up.
2. Change the tag of the image and recreate the container: `docker compose pull && docker compose up -d`, or `docker rm -f
   loupe` and the `docker run` from [Getting started](/docs/getting-started). The volume stays.
3. Look at the log. Changes to the tables are applied at the start, before the first poll.

There is no way back for the tables. To return to an older release after an upgrade that changed them, restore the backup.

If you come from 1.0, read [From 1.0 to 2.0](#from-10-to-20) first. Most releases only update dependencies, often gallery-dl.
Take them: a gallery-dl that is a few months old fails on sites that have changed since. What is in a release is on
[its page on GitHub](https://github.com/johnnycube/loupe/releases).

## From 1.0 to 2.0

2.0 limits what can be set in the browser, so some sources need a change before they poll again. Nothing is lost: pictures,
decisions and configs stay, and a source that is refused keeps what it has. The tables are the same, so you can go back to
1.0.9 with the same database. 1.0 gets no more fixes.

Upgrade as above, wait for the first poll and list the sources that failed, or look for red lines on the Sources page:

```sh
curl -s http://localhost:8787/api/sources | jq -r '.[] | select(.lastError != "") | "\(.name): \(.lastError)"'
```

| Message | What to do |
|---|---|
| `gallery-dl option "…" is not allowed here`, `… only accepts …`, `… is neither an option allowed here nor a site gallery-dl knows` | Inline and shared configs take [checked options](/docs/gallery-dl-options) only. Move the config into a file in [the config folder](/docs/gallery-dl-config#config-files-on-the-server), write the file's name into the field for the config file of each source, and empty the inline config or choose **none** as the shared one. The usual cases are `generic`, `proxy`, `image-filter`, a `cookies.txt` and sites you defined yourself |
| `config file not found: it must be a file in the server's gallery-dl config folder` | Move the file into that folder, `/app/.config/gallery-dl` in the container, or name your folder in `LOUPE_CONFIG_DIR` |
| `need an http(s) gallery URL` | [Write the address differently](/docs/sources#how-an-address-has-to-look), for example without a login in it |
| `… is not a known name of this site` | Use the address on the site's main host name |
| `Profile not found` at the likes of a Bluesky account | [Only the likes of your own account](/docs/troubleshooting#profile-not-found-for-the-likes-of-a-bluesky-account) can be listed now |

If there is a login in front of loupe and you would give everyone who has one a shell on the server, you can set
[`LOUPE_ALLOW_COMMANDS_FROM_WEB=true`](/docs/configuration) instead of moving configs. It only lifts the limit on options, not
those on files and addresses.

Three more things can matter to you:

- loupe now forbids being shown in a frame. For a dashboard,
  [the proxy has to allow it](/docs/reverse-proxy#show-loupe-in-a-dashboard), also if it already sent such a header of its own.
- A link on another site can no longer start [the ZIP](/docs/selects#the-zip), and requests with the origin `null` are rejected.
- Look through the configs on the server: a login that stands directly below `extractor` goes to every site.
  [Put it below its site](/docs/gallery-dl-config#put-each-login-below-its-site).

## Check the image

The images are signed with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/), without a key: the
signature names the GitHub workflow that built them.

```sh
cosign verify ghcr.io/johnnycube/loupe:v{{< version >}} \
  --certificate-identity-regexp='^https://github.com/johnnycube/loupe/' \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com
```

```text
The following checks were performed on each of these signatures:
  - The cosign claims were validated
  - Existence of the claims in the transparency log was verified offline
  - The code-signing certificate was verified using trusted certificate authority certificates
```
