---
title: How polling works
description: When loupe asks gallery-dl for new pictures, how it recognises one it has already shown you, and when a poll misses pictures and you need a rescan.
weight: 40
---

loupe asks gallery-dl for the newest 50 pictures of every source, every 15 minutes, and stores those it does not know yet.
A picture you have decided on is never shown again. A rescan reads the whole gallery instead of the newest 50.

## The schedule

The first poll starts one second after loupe does, then one every [`LOUPE_POLL_MINUTES`](/docs/configuration). Sources are
read one after the other, with a pause of 0.8 seconds between them. The round button at the top of the page starts a poll
at once. If one is already running, it does nothing and says "Nothing new".

## The newest 50, or everything

| | Scheduled poll | Adding a source, or Rescan |
|---|---|---|
| Reads | the first `LOUPE_PER_SOURCE` pictures, 50 | everything, in steps of 1000, up to `LOUPE_RESCAN_MAX`, 100 000 |
| Costs | one call of gallery-dl | one call per 1000 pictures |
| Finds | what is new at the top of the gallery | the backlog, and what a poll missed |

A poll misses pictures when more than 50 are added between two of them, for example while loupe was switched off for a
week. Press **Rescan** at the source, or raise `LOUPE_PER_SOURCE` for busy galleries. It misses them too in a gallery that
does not list the newest pictures first.

Every call has to finish within `LOUPE_GDL_TIMEOUT_SEC`, 120 seconds. gallery-dl prints its result only at the end, so a
call that is cut off yields nothing. [Raise the limit](/docs/troubleshooting#gallery-dl-timed-out-after-120s) for large
galleries.

## When a full scan stops early

A full scan has no way to tell you that it is incomplete. loupe stores what each call brings. If a later call runs into the
time limit, or the site refuses to answer, loupe takes that for the end of the gallery: the scan counts as complete and no
error appears at the source. When the site stops answering in the middle of a call, loupe keeps the pictures up to there and
stops as well, even in the first call.

Compare the number at the source with the number the site gives for the gallery.
[A source stops at exactly 1000 or 2000 pictures](/docs/troubleshooting#a-source-stops-at-exactly-1000-or-2000-pictures)
says what to do.

## How loupe recognises a picture

Within a source, a picture is identified by its MD5 sum if the site tells it, else by the site's number for it, else by its
address. If a site gives neither and changes the addresses of its files, the same pictures come back as new.

Nothing is compared between sources. A picture that is in two of them is asked twice, and the two answers are independent.

## The states of a picture

| State | How it gets there | What you see |
|---|---|---|
| new | found by a poll | in the review queue |
| kept | you kept it | under [Selects](/docs/selects) |
| passed | you passed it, or removed it from Selects | nothing; it only counts in the database |
| stale | you changed the address of its source, and the new one does not have it | under Stale, if undecided; marked in Selects, if kept |

loupe does not notice when a picture disappears from its site. An undecided one stays in the queue and shows an empty card
when its file is gone. Pass it.

## Ask less often

Sites limit how often one visitor may ask, and thirty galleries every few minutes are many requests. Two settings help:

- Raise `LOUPE_POLL_MINUTES`. 60 is enough for most galleries, as long as fewer than 50 pictures arrive in an hour.
- Let gallery-dl wait between its requests, in [its configuration](/docs/gallery-dl-config) or in a shared or inline config:

```json
{ "extractor": { "sleep-request": 2.0 } }
```

gallery-dl's `downloader` options, such as `rate`, change nothing here, and the browser does not accept them. loupe only
ever asks it for addresses; it never lets it download.
