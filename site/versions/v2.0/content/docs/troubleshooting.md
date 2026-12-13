---
title: Troubleshooting
description: The error messages of loupe and what to do about each, from Unsupported URL and timeouts to host not allowed, empty cards and sources that stay at 0.
weight: 140
---

When a source cannot be polled, loupe shows the reason in red below its address on the Sources page. Most of these messages
come from gallery-dl. Try the address without loupe first; the same message there means that the answer is in gallery-dl's
documentation or its issue list:

```sh
docker exec loupe gallery-dl -v -g --range 1-5 'https://gallery.example.org/post?tags=sea'
```

loupe cuts an address in a message behind the `?`, because an API key can be there. The command prints it in full.

## Messages at a source

### `gallery-dl option "…" is not allowed here`

The inline or shared config contains an option that loupe [does not accept from the browser](/docs/gallery-dl-options). The
message names it, and at a source it begins with the config that contains it:

```text
inline config: gallery-dl option "extractor.proxy" is not allowed here; it belongs in a config file on the server
```

Either remove the option, or move the config into
[a file on the server](/docs/gallery-dl-config#config-files-on-the-server), write its name into the field for the config file and
empty the inline config. A config saved with loupe 1.0 can get this message after [the upgrade](/docs/backup#from-10-to-20).

Two similar messages:

- `gallery-dl option "…" only accepts … here` is about an option that is allowed, with another kind of value. `cookies`, for
  one, takes names and values here, and the path of a `cookies.txt` only in a config file on the server.
- `"extractor.…" is neither an option allowed here nor a site gallery-dl knows` is about a site you defined yourself, about
  `generic`, or about a typing error.

### `[gallery-dl][error] Unsupported URL`

gallery-dl does not know the site, or not this kind of page on it. Look for an address of the same gallery in its
[list of supported sites](https://github.com/mikf/gallery-dl/blob/master/docs/supportedsites.md). For a plain web page,
[switch on the generic extractor](/docs/sources#a-web-page-that-gallery-dl-does-not-know) for this source. If the site is in
the list and the address looks right, your gallery-dl is too old: [update](/docs/backup#upgrade).

### `HttpError: '401 Unauthorized'` or `'403 Forbidden'`

The site wants a login, or yours has expired. [Give gallery-dl cookies or a key](/docs/gallery-dl-config). A 403 can also be
the site's protection against robots; cookies from your browser often help there too.

### `HttpError: '429 Too Many Requests'`

You ask too often. [Poll less and let gallery-dl wait](/docs/polling#ask-less-often).

### `gallery-dl timed out after 120s`

A single call took longer than `LOUPE_GDL_TIMEOUT_SEC`. It happens on the first full scan of a large gallery that the site
delivers in many small pages. Set the variable to `600` or more, restart, and press **Rescan**. The message appears only when
the first 1000 pictures take too long. Later there is none, see
[A source stops at exactly 1000 or 2000 pictures](#a-source-stops-at-exactly-1000-or-2000-pictures).

### `config file not found: it must be a file in the server's gallery-dl config folder`

loupe takes config files from [one folder](/docs/gallery-dl-config#config-files-on-the-server) only, `/app/.config/gallery-dl` in
the container. The message is the same whether the file is missing there, lies somewhere else or has a `$` in its name. Put the
file into that folder and write only its name into the field, or set `LOUPE_CONFIG_DIR` to the folder you have.

### `need an http(s) gallery URL`

You get this when you save an address, or at a source whose address was saved with loupe 1.0. The address contains a login in
front of an `@`, a `\`, something else than a `/` behind the host name, or a host name with other letters than a to z.
[How an address has to look](/docs/sources#how-an-address-has-to-look) says what to write instead.

### `… is not a known name of this site`

```text
www.pinterest.com.pe is not a known name of this site - use the same address on pinterest.com
```

gallery-dl would accept this host name and send it the login for the site, but loupe does not know that it belongs to the site.
Open the gallery under the name the message suggests and copy the address from there.

### `Profile not found` for the likes of a Bluesky account

An address such as `https://bsky.app/profile/NAME/likes` works for the account that is logged in, and for no other. For the likes
of others, gallery-dl would have to send your session to a server that their account names. Log in as that account in
[gallery-dl's configuration](/docs/gallery-dl-config), or remove the source.

### `shared config not found (was it deleted?)`

The source uses a shared config that no longer exists. Edit the source and choose another one or none.

### `gallery-dl not installed`

loupe found no `gallery-dl` in its `PATH`. A service has another `PATH` than your shell: set `LOUPE_GALLERY_DL` to the full
path, which `command -v gallery-dl` prints. The banner "gallery-dl isn't installed" disappears after a restart.

### `database error` when you save a source

Not with SQLite. loupe cuts names after 80 bytes and descriptions after 400. A letter such as `ü` takes two bytes, one such
as `あ` three, and when the cut falls inside a letter, PostgreSQL, MySQL and MariaDB refuse the text. Nothing is saved.
Shorten the name or the description. The same goes for the names of collections and shared configs.

The log has the reason after `db error:`, here `invalid byte sequence for encoding "UTF8"` or `Incorrect string value`.

### A source stops at exactly 1000 or 2000 pictures

The gallery has more, but the next call of gallery-dl failed. A full scan makes one call per 1000 pictures, and loupe takes
a failure after the first one [for the end of the gallery](/docs/polling#when-a-full-scan-stops-early), without an error. Ask
for the pictures behind the point where it stopped:

```sh
docker exec loupe gallery-dl -g --range 1001-1010 'https://gallery.example.org/post?tags=sea'
```

- It prints addresses after a long time: the call hit `LOUPE_GDL_TIMEOUT_SEC`. Set it to `600` or more and restart.
- It prints an error such as `429` or `403`: the site refuses. [Let gallery-dl wait](/docs/polling#ask-less-often) between
  its requests.
- It prints nothing: the gallery ends there, or gallery-dl cannot see more of it without
  [a login](/docs/gallery-dl-config).

Then press **Rescan**. If a site refuses in the middle of a call, the source stops at some other number. At 100 000 pictures
it is [`LOUPE_RESCAN_MAX`](/docs/configuration).

### A source stays at 0 without an error

In this order:

1. The scan is still running. The number appears after the first 1000 pictures or at the end.
2. The address leads to a list of galleries instead of pictures, see [Which addresses work](/docs/sources#which-addresses-work).
   `gallery-dl -g` then prints addresses of web pages, not of picture files.
3. The gallery is empty for a visitor without a login.
4. Your gallery-dl configuration contains `"output": {"jsonl": true}`. loupe cannot read that format.
5. `LOUPE_GALLERY_DL` is a path that does not exist. Only a name that is not found in `PATH` gives an error at the source.
6. The log has a line with `db error`, see [below](#db-error-mergeextracted-error-invalid-byte-sequence-for-encoding-utf8).

## Messages in the browser

### `host not allowed — set LOUPE_ALLOWED_HOSTS`

You opened loupe under a name it does not know, or a monitor or dashboard did. Add the name to
[`LOUPE_ALLOWED_HOSTS`](/docs/reverse-proxy#tell-loupe-its-name) and restart. Container names such as `loupe` count too.

### `cross-origin request rejected`

The page opens, but nothing you do is saved. The proxy passes another `Host` on than the one in your browser's address bar.
`LOUPE_ALLOWED_HOSTS` solves this as well: it has to contain the name in the address bar. A page in a sandboxed frame and a
local HTML file send the origin `null` and are always rejected.

### `cross-site request rejected - open the zip from Loupe`

The browser says that another site led to the download: a link on a dashboard, or the login page of your proxy that sent you
back. Open loupe and press **Download ZIP** there. A bookmark and `curl` work too.

### An empty or broken frame in a dashboard

The browser's console says `violates the following Content Security Policy directive: "frame-ancestors 'none'"`. loupe forbids
other pages to show it. [Let the proxy name your dashboard](/docs/reverse-proxy#show-loupe-in-a-dashboard).

### `504 Gateway Time-out` on Rescan

The scan takes longer than your proxy waits. It goes on in the background; reload the page later, or
[raise the proxy's limit](/docs/reverse-proxy#nginx).

### The card is empty, but the number goes up

Polling works, but your browser cannot load the picture. Press **original** on the card to see what the site answers. Usual
reasons: the picture has been deleted, the site shows its files only to members or only on its own pages, or loupe is opened
over HTTPS and [the picture has an `http://` address](/docs/reverse-proxy#pictures-over-https).

### Backspace in the filter field undoes a decision

The keys of the Review page also work while the cursor is in the filter field. That is how version {{< version >}} behaves.
Select the text and type over it.

## Messages in the log

### `LOUPE_ALLOW_COMMANDS_FROM_WEB is on`

You have set the variable to `true`, and everyone who can open loupe can run commands on the server. If that is not what you
want, remove it. If the line ends with `is neither true nor false`, the value is wrong and the check is still on.

### `panic: non-positive interval for NewTicker`

`LOUPE_POLL_MINUTES` is `0` or negative. Polling cannot be switched off; use a large number instead.

### `db open: migrate: unable to open database file (14)`

loupe may not write to its data directory. A directory of the host that you mount to `/app/data` has to belong to user 1000:

```sh
sudo chown -R 1000:1000 ./data
```

### `db open: unknown DB_DRIVER`

`LOUPE_DB_DRIVER` is neither `sqlite`, `postgres` nor `mysql`.

### `server error: listen tcp: address ::1:8787: too many colons in address`

Write an IPv6 address in `LOUPE_HTTP_ADDR` in brackets: `[::1]`.

### `db error (mergeExtracted): ERROR: invalid byte sequence for encoding "UTF8"`

Only with PostgreSQL. loupe cuts titles after 120 bytes, and when that is in the middle of a letter such as `ü` or `あ`,
PostgreSQL refuses it. The pictures of that call are then not stored, up to 1000 of them, and the source shows no error.
This is a bug in version {{< version >}}. SQLite, MySQL and MariaDB accept the same title, so use one of them if
your galleries have long titles in such letters.

### The container is `unhealthy`, but loupe works

`LOUPE_HTTP_PORT` is set to something else than 8787. [Change the port mapping instead](/docs/configuration#the-container).
