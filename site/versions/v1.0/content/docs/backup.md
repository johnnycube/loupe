---
title: Backup and upgrade
description: Copy loupe's SQLite database safely while it runs, restore it, move to a new release, and check the signature of the image.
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

Most releases only update dependencies, often gallery-dl. Take them: a gallery-dl that is a few months old fails on
sites that have changed since. What is in a release is on
[its page on GitHub](https://github.com/johnnycube/loupe/releases).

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
