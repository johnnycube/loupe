---
title: HTTP API
description: All endpoints of the JSON API that loupe's web interface uses, with their fields and the rules every request has to follow.
weight: 120
---

The web interface talks to loupe through a JSON API under `/api/`, and scripts can use the same endpoints. There is no
version in the address, so check your scripts when you upgrade. There is no authentication either, so
[keep the port to yourself](/docs/security).

```sh
curl -s http://localhost:8787/api/stats
```

```json
{
  "counts": { "new": 12, "good": 13, "bad": 7, "gone": 1, "staleNew": 0 },
  "total": 32,
  "sources": 7, "collections": 2,
  "lastPoll": 1797118472478, "lastAdded": 0,
  "pollMinutes": 15, "preloadDepth": 3,
  "gdl": { "available": true, "version": "1.32.22" }
}
```

In all answers `good` means kept, `bad` passed, and `gone` stale. `staleNew` are the stale ones without a decision. Times are
milliseconds since 1970.

## Rules for requests

- Everything that changes something is a POST with `Content-Type: application/json`, also when the body is empty (`{}`).
- The `Host` must be `localhost`, an IP address or a name from [`LOUPE_ALLOWED_HOSTS`](/docs/reverse-proxy#tell-loupe-its-name).
- An `Origin` header, if there is one, must be loupe's own address or such a name. `null` is rejected. Programs such as curl send
  none, which is fine.
- The answers must not be shown in a frame; every one carries `X-Frame-Options: DENY`.

| Status | Error | Reason |
|---|---|---|
| 400 | depends on the request | A field is missing or wrong. [Addresses](/docs/sources#how-an-address-has-to-look) and [configs](/docs/gallery-dl-options) have rules of their own |
| 403 | `host not allowed — set LOUPE_ALLOWED_HOSTS` | Unknown `Host` |
| 403 | `cross-origin request rejected` | Foreign `Origin`, or `null` |
| 403 | `cross-site request rejected - open the zip from Loupe` | `selects.zip` only: the browser reports that another site started the request |
| 404 | `unknown id`, `unknown source`, `unknown config` | Only from `vote`, `sources/rescan` and `configs/update` |
| 405 | `POST required` | GET on an endpoint that changes something |
| 415 | `Content-Type must be application/json` | The header is missing |
| 500 | `database error` | The reason is in the log |

The other endpoints answer an unknown id with status 200 and `"ok": true`, and change nothing.

Errors are objects with one field, `error`. An address below `/api/` that does not exist answers with the web interface and
status 200, so a typo gives you HTML instead of an error.

## Pictures

| Request | What it does |
|---|---|
| `GET /api/next?scope=all&count=30` | The next undecided pictures, in the order of the review page. `count` is at most 100. `first=<id>` puts one picture at the front |
| `POST /api/vote` `{"id", "decision"}` | Decides. `decision` is `good` or `bad` |
| `POST /api/unvote` `{"id"}` | Takes a decision back, however old it is |
| `GET /api/selects?scope=all` | The kept pictures, the latest decision first |
| `POST /api/unselect` `{"id"}` | Turns a kept picture into a passed one |
| `GET /api/selects.txt?scope=all` | The addresses of the kept pictures, one per line |
| `GET /api/selects.zip?scope=all` | The files in a ZIP, see [Selects and export](/docs/selects#the-zip) |

`scope` is `all`, `source:<id>` or `collection:<id>`; `/api/next` also knows `stale`.

A picture has the fields `id`, `sourceId`, `label` (the name of the source), `url`, `sample` (the preview), `title`, `status`
(`new`, `good` or `bad`) and `gone`.

## Sources

| Request | What it does |
|---|---|
| `GET /api/sources` | All sources with their counts, `lastPoll` and `lastError`. Addresses in `lastError` are cut behind the `?` |
| `POST /api/sources` `{"url", "name", "description", "configFile", "configJson", "configId"}` | Adds a source and scans it in the background. Only `url` is required. A wrong `configFile` is not reported here but in `lastError` |
| `POST /api/sources/update` `{"id", …}` | Changes the fields that are given. `urlChanged` in the answer says whether the old pictures became stale |
| `POST /api/sources/rescan` `{"id"}` | Reads the whole gallery. Answers when it is done, with `added` and `lastError` |
| `POST /api/sources/purge-stale` `{"id"}` | Deletes the stale pictures that are not kept |
| `POST /api/sources/remove` `{"id"}` | Deletes the source and its undecided pictures |
| `POST /api/poll` `{}` | Polls all sources now. Answers when it is done |

```sh
curl -s -H 'Content-Type: application/json' \
  -d '{"name": "Sea", "url": "https://gallery.example.org/post?tags=sea"}' \
  http://localhost:8787/api/sources
```

```json
{ "id": "f22360df-8155-3b92-0125-9619a9f7864a", "ok": true }
```

This prints every source that failed at its last poll:

```sh
curl -s http://localhost:8787/api/sources | jq -r '.[] | select(.lastError != "") | "\(.name): \(.lastError)"'
```

## Collections and shared configs

| Request | What it does |
|---|---|
| `GET /api/collections` | All collections with members and counts |
| `POST /api/collections` `{"name", "description"}` | Creates one |
| `POST /api/collections/member` `{"collectionId", "sourceId", "action"}` | `action` is `add` or `remove` |
| `POST /api/collections/remove` `{"id"}` | Deletes the collection, not its sources |
| `GET /api/configs` | All shared configs, **with their contents**, and how many sources use each |
| `POST /api/configs` `{"name", "configJson"}` | Creates one. `configJson` is a string that contains JSON |
| `POST /api/configs/update` `{"id", "name", "configJson"}` | Changes one |
| `POST /api/configs/remove` `{"id"}` | Deletes one, also when sources still use it |

## The program

| Request | What it does |
|---|---|
| `GET /api/stats` | Counts, time of the last poll, gallery-dl's version. The container's health check uses it |
| `GET /api/version` | Release, commit, build time and Go version |
