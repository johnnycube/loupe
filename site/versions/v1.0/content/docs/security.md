---
title: Security
description: What someone who reaches loupe's port can do, what loupe protects against, which connections it and your browser make, and how to report a hole.
weight: 130
---

Access to loupe's port is worth as much as a shell on that machine, as the user loupe runs as. loupe has no login of its
own. Keep it on localhost or a VPN, or put [a proxy with a login](/docs/reverse-proxy) in front, and let in only people to
whom you would give that shell.

## What an unprotected loupe gives away

- The machine, as far as loupe's user can go: its files, its programs, and its network.
- Your logins at the galleries. The shared and inline gallery-dl configs are handed out as plain text.
- Your collection. Anybody who gets in can decide on pictures and change or delete sources.

In the container, loupe's user has the uid 1000, not root, and sees what you mount into the container. The
[systemd unit](/docs/install-binary#as-a-systemd-service) lets loupe write to its own directory only. Both limit the damage.
Neither replaces a login.

## What it does protect against

A web page that you visit while loupe runs on your machine cannot change anything in it and cannot read its answers:

- Requests that change something have to be POST with a JSON content type, which a form on another page cannot send.
- Requests with the `Origin` of another site are rejected.
- Requests for an unknown host name are rejected, so a page cannot reach loupe by pointing its own name at your machine (DNS
  rebinding).

Two things remain possible for such a page. It can make loupe build a ZIP of your selects, without getting it. And it can
show loupe in a frame and lead you to click in it. The proxy examples therefore send
[a header that forbids frames](/docs/reverse-proxy#no-frames); loupe itself sends none.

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
