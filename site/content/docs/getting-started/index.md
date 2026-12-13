---
title: Getting started
description: Run loupe with Docker or Docker Compose, add the first gallery and decide on its pictures. Takes one command and one gallery address.
weight: 10
---

loupe runs as one container that already contains gallery-dl. You start it, open it in a browser, paste the address of a
gallery under Sources, and go through the pictures. You need Docker on a linux/amd64 machine; the image is built for that
platform only. On anything else, [build the binary](/docs/install-binary).

## Start it with Docker

```sh
docker run -d --name loupe --restart unless-stopped \
  -p 127.0.0.1:8787:8787 \
  -v loupe-data:/app/data \
  ghcr.io/johnnycube/loupe:v{{< version >}}
```

`docker logs loupe` shows two lines when it is up:

```text
gallery-dl 1.32.22 found
Loupe service on http://localhost:8787 · polling every 15 min
```

Open `http://localhost:8787`. The `127.0.0.1:` in front of the port keeps loupe off the network. Leave it there: loupe has
no login, and whoever reaches the port can [read your logins and change everything](/docs/security). To use it from your phone,
go through a VPN or [a reverse proxy with a password](/docs/reverse-proxy).

## Or with Docker Compose

```yaml {filename="compose.yaml"}
services:
  loupe:
    image: ghcr.io/johnnycube/loupe:v{{< version >}}
    container_name: loupe
    restart: unless-stopped
    ports:
      - "127.0.0.1:8787:8787"
    volumes:
      - loupe-data:/app/data

volumes:
  loupe-data:
```

```sh
docker compose up -d
```

All settings are environment variables and all of them are optional. They are listed under
[Configuration](/docs/configuration).

## Which image tag

| Tag | What it is |
|---|---|
| `v{{< version >}}` | A release. Most releases bring a newer gallery-dl, which is what keeps sites working |
| `latest` | The newest state of the main branch, which can be ahead of the newest release |

## Add the first gallery

1. Open **Sources**.
2. Enter a name and the address of a gallery: an artist's page, a tag search, an album. Copy it from the address bar.
3. Press **Add**.

loupe now reads the whole gallery once, from the newest picture to the oldest. That takes seconds for an album and several
minutes for a large one. The yellow number beside the source is the number of pictures waiting for you.

If the number stays at 0, look for a red line below the address. It is the reason in gallery-dl's words, and
[Troubleshooting](/docs/troubleshooting) explains the usual ones. To ask gallery-dl without loupe in between:

```sh
docker exec loupe gallery-dl -g --range 1-5 'https://gallery.example.org/post?tags=sea'
```

It prints the addresses of the first five pictures when the gallery works.

## Decide

Open **Review**. Press `→` to keep the picture and `←` to pass, or swipe it. `↑` takes the last answer back. The pictures of
the first scan come oldest first.

![loupe on a phone. A card shows a window in an ochre wall, its source Walls and its title. Below it are the buttons undo, pass and keep.](review-phone.webp)

Passed pictures are gone from the queue for good. Kept ones are under **Selects**.

## Where to go from here

- [Keep, pass and undo](/docs/review): all keys and gestures, and reviewing one source at a time
- [Sources and collections](/docs/sources): which addresses work, and grouping them
- [Sites that need a login](/docs/gallery-dl-config): cookies and API keys
