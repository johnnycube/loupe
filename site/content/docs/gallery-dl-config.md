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
3. a **config file** on the server, by its name. JSON as well
4. the **inline config** of the source itself

This is what one looks like, with cookies given by name and value:

```json
{ "extractor": { "twitter": { "cookies": { "auth_token": "PASTE_THE_VALUE", "ct0": "PASTE_THE_VALUE" } } } }
```

`twitter` is gallery-dl's name for the site, which it prints in front of its messages. Shared and inline configs have to be
valid JSON and at most 100 000 bytes long.

If you delete a shared config that a source still uses, the source stops with
[`shared config not found`](/docs/troubleshooting#shared-config-not-found-was-it-deleted) instead of polling without it.

## What the browser accepts

Shared and inline configs take a limited set of options: logins, cookies by name and value, headers that describe the
browser, how fast to ask, and what a site's module lists. [The list](/docs/gallery-dl-options) names all of them. gallery-dl
has other options that run programs, read and write files or send a login elsewhere, and loupe cannot tell who is typing.

loupe checks a config when you save it and again at every poll. A config that is refused stops its source with
[`gallery-dl option "…" is not allowed here`](/docs/troubleshooting#gallery-dl-option--is-not-allowed-here). Put such options
into a config file.

## Config files on the server

A config file can contain every option gallery-dl has. Put it into the folder of the global configuration, beside
`config.json`, and write its name into the field for the config file at the source, such as `web-page.json`:

```json {filename="gallery-dl/web-page.json"}
{ "extractor": { "generic": { "enabled": true } } }
```

loupe takes config files from this one folder only: `/app/.config/gallery-dl` in the container, `~/.config/gallery-dl`
without one, or `gallery-dl` below `$XDG_CONFIG_HOME` if that is set. A full path works when it leads there. Links in the
folder are followed, and a name with a `$` is refused. [`LOUPE_CONFIG_DIR`](/docs/configuration) names another folder for
these files; gallery-dl goes on reading its own configuration from the usual place.

Everybody who can open loupe can choose any file in the folder for any source. Keep only files there that are meant for
that, and do not let another service write to it.

## Put each login below its site

In the files on the server, write a login below the name of its site, as in the examples on this page, and not directly
below `extractor`. What stands there is sent to every site that somebody adds as a source. A `cookies.txt` is safer than
cookies by name and value, because it says which domain each cookie belongs to.

## Check it

Ask gallery-dl for one picture, with the configuration loupe uses:

```sh
docker exec loupe gallery-dl -v -g --range 1 'https://gallery.example.org/post?tags=private'
```

`-v` prints which configuration files it has read. For a source with a config file, add it as loupe does:
`-c /app/.config/gallery-dl/web-page.json`. A wrong or expired login looks like this:

```text
[example][error] HttpError: '401 Unauthorized' for 'https://gallery.example.org/post.json?tags=private&page=1&limit=100'
```

The source shows the same message in red, without what follows the `?`. Some sites want their API key there, and everybody
who can open loupe reads the message.

## Keep sessions over an update

For some sites gallery-dl logs in and remembers the session in a cache, `~/.cache/gallery-dl/cache.sqlite3`. In the
container that file is gone when you replace it, and gallery-dl logs in again. If a site dislikes that, move the cache into
loupe's volume:

```json
{ "cache": { "file": "/app/data/gallery-dl-cache.sqlite3" } }
```

This belongs in the global `config.json`; the browser does not accept it.

## Where your secrets are

The global configuration and the config files stay on the server's disk, and loupe does not show them. The logins in the global
one are used for every source on their site, though, whoever added it. Shared and inline configs are stored in loupe's database
as plain text, and the web interface shows them to everyone who can open it. Put nothing there that you would not give to every user of this
loupe, or [put a password in front](/docs/reverse-proxy).

The login is for polling only. Your browser loads the pictures itself, with its own cookies.
