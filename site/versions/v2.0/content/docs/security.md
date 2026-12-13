---
title: Security
description: What someone who reaches loupe's port can do, what loupe protects against, which connections it and your browser make, and how to report a hole.
weight: 130
---

loupe has no login of its own. Whoever reaches its port can use it as you do: read the logins stored in it, change your
sources, and have your server open web addresses. Keep it on localhost or a VPN, or put
[a proxy with a login](/docs/reverse-proxy) in front, and let in only people you trust with all of that.

## What an unprotected loupe gives away

- Your logins at the galleries. The shared and inline gallery-dl configs are handed out as plain text. The files on
  the server are not, but a visitor can add sources that use the logins in them, and sees what those logins can see.
- Your collection. Anybody who gets in can decide on pictures and change or delete sources.
- Requests from your server. loupe opens the addresses it is given, also those inside your network.

In the container, loupe's user has the uid 1000, not root, and sees what you mount into the container. The
[systemd unit](/docs/install-binary#as-a-systemd-service) lets loupe write to its own directory only. Both limit the damage.
Neither replaces a login.

## What the browser cannot set

gallery-dl's configuration can run programs, reach files and send a login to another host. What comes through the web
interface or [the API](/docs/api) is therefore limited, when it is saved and again at every poll:

- Shared and inline configs may contain [checked options](/docs/gallery-dl-options) only.
- A source can only name a config file that lies in [one folder on the server](/docs/gallery-dl-config#config-files-on-the-server).
- The [address of a source](/docs/sources#how-an-address-has-to-look) has to be written so that its host is beyond doubt. For
  some sites, only their known host names are accepted.
- A login at Bluesky is sent to Bluesky only, which is why
  [other people's likes](/docs/troubleshooting#profile-not-found-for-the-likes-of-a-bluesky-account) cannot be listed.
- Error messages are stored and shown without the query of an address, without logins in it, and without values behind names
  such as `api_key` or `token`.

The list of options was made by reading the source of one version of gallery-dl. It lowers the risk and does not remove it,
and it does not replace a login. Set up only the logins you need, each
[below its site](/docs/gallery-dl-config#put-each-login-below-its-site).

`LOUPE_ALLOW_COMMANDS_FROM_WEB=true` makes loupe accept every option from the browser. Access to the port is then worth as
much as a shell on that machine, as the user loupe runs as. Use it only behind a login, and only if you would give that shell
to everyone who has one.

## What other web pages cannot do

A web page that you visit while loupe runs on your machine cannot change anything in it and cannot read its answers:

- Requests that change something have to be POST with a JSON content type, which a form on another page cannot send.
- Requests with the `Origin` of another site are rejected, and so are those with the origin `null`, which a sandboxed frame or
  a local file sends.
- Requests for an unknown host name are rejected, so a page cannot reach loupe by pointing its own name at your machine (DNS
  rebinding).
- Browsers do not show loupe inside another page, where you could be led to click on something you do not see. loupe forbids it
  with the headers `Content-Security-Policy: frame-ancestors 'none'` and `X-Frame-Options: DENY`.
- The ZIP of your selects is refused when a link or a picture on another site asks for it, because building it makes your
  server download every file. Browsers say where a request started only on HTTPS and on `localhost`. Under
  `http://192.0.2.10:8787`, a page can still make loupe build the ZIP, without getting it.

Titles and addresses from the sites are treated as text, and names in the ZIP cannot point outside the directory you unpack
into.

## Connections

| From | To | Why |
|---|---|---|
| gallery-dl, on your server | the sites of your sources | polling, with the logins you configured |
| loupe, on your server | the addresses of the kept pictures | the ZIP export, without logins |
| your browser | the sites of your sources | it loads the pictures it shows. The sites see your IP address and, as the referrer, the address of your loupe |
| your browser | `fonts.googleapis.com`, `fonts.gstatic.com` | the fonts of the web interface. If you block them, loupe works with your system's fonts |

loupe itself reports nothing to anybody and does not look for updates.

## Report a vulnerability

Please do not open a public issue. Use
[Report a vulnerability](https://github.com/johnnycube/loupe/security/advisories/new) on GitHub. You get an answer within
7 days, and a fix or a decision within 30. Only the latest minor release gets fixes.
