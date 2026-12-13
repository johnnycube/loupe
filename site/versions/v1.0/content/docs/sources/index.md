---
title: Sources and collections
description: Which gallery addresses loupe accepts, what each field of a source does, what editing or removing one does to your decisions, and how to group sources.
weight: 30
---

A source is one gallery address that loupe polls. Everything you decide belongs to the source it came from, so the same
picture in two sources is asked twice. Collections group sources so that you can review them together.

## Which addresses work

Any address that starts with `http://` or `https://` and for which gallery-dl returns **pictures**. gallery-dl has a
[list of supported sites](https://github.com/mikf/gallery-dl/blob/master/docs/supportedsites.md). To try one first:

```sh
docker exec loupe gallery-dl -g --range 1-5 'https://gallery.example.org/post?tags=sea'
```

```text
https://gallery.example.org/img/sea-sundown.jpg
https://gallery.example.org/img/sea-sundown-over.jpg
https://gallery.example.org/img/sea-empty.jpg
https://gallery.example.org/img/sea-night.jpg
```

Some addresses lead to a list of galleries, such as the overview of all albums of a user. The command above then prints
addresses of web pages instead of files. loupe does not follow them: the source stays at 0 without an error. Add the albums one by
one, or an address that lists the pictures themselves.

### A web page that gallery-dl does not know

gallery-dl can look for pictures in any web page, but that part is switched off. Switch it on for one source by pasting
this into the field for the inline config:

```json
{ "extractor": { "generic": { "enabled": true } } }
```

loupe then takes every picture address it finds on that one page, including logos. All of them carry the title of the
page. Do not put this into the global configuration: gallery-dl would then try it on every address it does not recognise,
and you would no longer see the error.

## The fields

| Field | Effect |
|---|---|
| name | What the card and the filter show. At most 80 bytes; empty means the address |
| gallery URL | The address that is polled |
| gallery-dl config file | Path of a file on the server that is used for this source in addition to gallery-dl's own configuration. `~/` is the home directory of the user loupe runs as |
| inline gallery-dl config | The same, as JSON in the field |
| shared config | One of the configurations under **Shared configs**. The field appears once there is one |
| description | A note for yourself, at most 400 bytes |

Longer texts are cut. With PostgreSQL, MySQL and MariaDB that
[can fail](/docs/troubleshooting#database-error-when-you-save-a-source) when the text has letters outside ASCII, which take
more than one byte.

The three configurations are explained under [Sites that need a login](/docs/gallery-dl-config).

## The list

![The Sources page: a form filled in for a web page with the generic extractor switched on, and below it the list of sources. Each has a yellow and a green number and the buttons Rescan, Edit and Remove. One source shows a red error, 401 Unauthorized.](sources.webp)

The yellow number counts pictures waiting for a decision, the green one those you kept. A third number appears when there
are [stale pictures](#change-the-address). Press the name to review this source alone, or the green number to see what you
kept from it. A red line is the error of the last poll.

**Rescan** reads the whole gallery again, instead of only the newest pictures.
[How polling works](/docs/polling) explains when you need that.

## Change the address

When you edit the address of a source, loupe keeps everything that came from the old one and marks it stale: out of the
normal queue, but not deleted. It then polls the new address. A picture that appears there too stops being stale and keeps
its decision. That poll reads only the newest pictures, so press **Rescan** after changing the address of a large gallery.

You can still review the undecided ones: pick **Stale** in the filter on the Review page. **Clear stale** deletes the
stale pictures of the source, except those you kept.

## Remove a source

**Remove** asks no question. It deletes the source and its undecided pictures. What you kept stays under Selects. Your
decisions do not move to another source: if you add the same address again, every picture in it is new.

## Collections

Create one under **Collections**, then add sources to it. A source can be in any number of them, and deleting a collection
does not touch its sources. On the Review page, a collection shows only the pictures of its sources; on the Selects page,
only what you kept from them.
