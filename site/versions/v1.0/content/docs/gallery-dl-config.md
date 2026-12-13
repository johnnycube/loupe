---
title: Sites that need a login
description: Give loupe the cookies, API keys and tokens some galleries need, through gallery-dl's configuration, for all sources or for a single one.
weight: 70
---

loupe has no settings for logins of its own. It uses gallery-dl's configuration, which knows cookies, user names, API keys
and tokens for every site it supports. You can set it once for all sources, or add something for a single one.

## For all sources

gallery-dl reads `~/.config/gallery-dl/config.json` by itself, and so does every poll. In the container that is
`/app/.config/gallery-dl/config.json`. Mount a directory there:

```yaml {filename="compose.yaml"}
services:
  loupe:
    # …
    volumes:
      - loupe-data:/app/data
      - ./gallery-dl:/app/.config/gallery-dl:ro
```

```json {filename="gallery-dl/config.json"}
{
  "extractor": {
    "twitter": {
      "cookies": "~/.config/gallery-dl/twitter-cookies.txt"
    },
    "flickr": {
      "api-key": "YOUR_FLICKR_API_KEY",
      "api-secret": "YOUR_FLICKR_API_SECRET"
    },
    "pixiv": {
      "refresh-token": "YOUR_PIXIV_REFRESH_TOKEN"
    }
  }
}
```

The files must be readable for user 1000, the user in the container. `~` is `/app` there. The cookies file is the
Netscape format that browser extensions export as `cookies.txt`. What each site wants is in
[gallery-dl's list of options](https://gdl-org.github.io/docs/configuration.html).

The next poll uses the new configuration; loupe does not need a restart.

## For one source

A source can add to the global configuration in three places. They are applied in this order, and the later one wins:

1. gallery-dl's own configuration files
2. a **shared config**: a piece of JSON with a name, written once under **Sources → Shared configs** and picked at any
   number of sources. When you edit it, every source that uses it has the change at the next poll
3. a **config file** on the server, by its path. JSON as well
4. the **inline config** of the source itself

This is what one looks like, with a cookie given by name and value:

```json
{ "extractor": { "example": { "cookies": { "session": "PASTE_THE_VALUE" } } } }
```

`example` is gallery-dl's name for the site, which it prints in front of its messages. Shared and inline configs are
checked when you save them: they have to be valid JSON and at most 100 000 bytes long.

If you delete a shared config that a source still uses, the source stops with
[`shared config not found`](/docs/troubleshooting#shared-config-not-found-was-it-deleted) instead of polling without it.

## Check it

Ask gallery-dl for one picture, with the configuration loupe uses:

```sh
docker exec loupe gallery-dl -v -g --range 1 'https://gallery.example.org/post?tags=private'
```

`-v` prints which configuration files it has read. A wrong or expired login looks like this, here and in red at the source:

```text
[example][error] HttpError: '401 Unauthorized' for 'https://gallery.example.org/post.json?tags=private&page=1&limit=100'
```

## Keep sessions over an update

For some sites gallery-dl logs in and remembers the session in a cache, `~/.cache/gallery-dl/cache.sqlite3`. In the
container that file is gone when you replace it, and gallery-dl logs in again. If a site dislikes that, move the cache into
loupe's volume:

```json
{ "cache": { "file": "/app/data/gallery-dl-cache.sqlite3" } }
```

## Where your secrets are

The global configuration stays in its file. Shared and inline configs are stored in loupe's database as plain text, and
the web interface shows them to everyone who can open it. Put nothing there that you would not give to every user of this
loupe, or [put a password in front](/docs/reverse-proxy).

The login is for polling only. Your browser loads the pictures itself, with its own cookies.
