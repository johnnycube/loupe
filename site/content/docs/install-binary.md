---
title: Install the binary
description: Build the loupe binary with make, install gallery-dl beside it and run both as a systemd service under a user of its own.
weight: 20
---

loupe is one Go binary with the web interface inside. It calls gallery-dl, which you install yourself. The releases contain
no ready-made binaries, so you build it once from the source. If you would rather not, use the
[container image](/docs/getting-started).

## Build it

You need Go 1.26 or newer, Node.js 24 or newer and make. Go downloads the exact toolchain the project pins.

```sh
git clone --branch v{{< version >}} --depth 1 https://github.com/johnnycube/loupe.git
cd loupe
make build
```

This builds the web interface, puts it into the binary and leaves `./loupe`. The machine that runs it needs neither Go nor
Node.

## Run it

```sh
pipx install gallery-dl
LOUPE_HTTP_ADDR=127.0.0.1 ./loupe
```

```text
gallery-dl 1.32.22 found
Loupe service on http://localhost:8787 · polling every 15 min
```

loupe creates `data/loupe.db` in the directory you start it from. Start it from another directory and you get another,
empty database. Without `LOUPE_HTTP_ADDR` it listens on all interfaces. Do not do that without a login in front: whoever
reaches the port can [read your logins and change everything](/docs/security).

## As a systemd service

The repository contains a unit, `samples/loupe.service`. It runs loupe as the user `loupe` with its home in
`/var/lib/loupe`, listens on localhost only, and lets the service write nowhere else.

```sh
sudo useradd -r -m -d /var/lib/loupe loupe
sudo -u loupe pipx install gallery-dl
sudo cp loupe /usr/local/bin/
sudo cp samples/loupe.service /etc/systemd/system/
sudo systemctl enable --now loupe
```

| What | Where |
|---|---|
| Database | `/var/lib/loupe/data/loupe.db` |
| gallery-dl's configuration | `/var/lib/loupe/.config/gallery-dl/config.json`, and beside it the [config files for single sources](/docs/gallery-dl-config#config-files-on-the-server) |
| Log | `journalctl -u loupe` |

Settings are `Environment=` lines. Put your own into a drop-in with `sudo systemctl edit loupe`, so that a newer unit file
does not overwrite them:

```ini
[Service]
Environment=LOUPE_POLL_MINUTES=60
```

## Update

Sites change, and gallery-dl is what adapts. Update it more often than loupe:

```sh
sudo -u loupe pipx upgrade gallery-dl
```

The next poll uses the new version, without a restart. For loupe itself, build the new tag, replace the binary and restart
the service. [Back up the database](/docs/backup) first, and read [what changed in 2.0](/docs/backup#from-10-to-20) if you come from 1.0.
