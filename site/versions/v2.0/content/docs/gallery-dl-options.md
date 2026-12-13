---
title: gallery-dl options in the browser
description: Which gallery-dl options loupe accepts in shared and inline configs, what values they take, and which belong in a config file on the server.
weight: 75
---

A gallery-dl config that you type into loupe, or send to [its API](/docs/api), may contain the options on this page and no
others. A [config file on the server](/docs/gallery-dl-config#config-files-on-the-server) may contain all of them. What an
option does is in [gallery-dl's list of options](https://gdl-org.github.io/docs/configuration.html).

## The form

```json
{
  "extractor": {
    "sleep-request": 2,
    "rule34": { "api-key": "YOUR_API_KEY", "user-id": "YOUR_USER_ID" },
    "deviantart": { "original": false }
  }
}
```

At the top there is only `extractor`. An option below it counts for all sites, or for one site when it stands below the name of
that site. It has to be a site that gallery-dl knows. Sections for one kind of page, such as `twitter` → `timeline`, and sites
you define yourself work only in a config file on the server.

Members with the name `//` or `#` and a text as their value are comments. When a name occurs twice in an object, the last one
counts.

## Logins

`access-token`, `access-token-secret`, `api-key`, `api-secret`, `api-token`, `client-id`, `client-secret`, `crt`,
`csrf`, `fb-dtsg`, `lsd`, `password`, `passwords`, `referer`, `refresh-token`, `token`, `user-id`, `username`

They take a text. `cookies` takes an object of names and values:

```json
{ "extractor": { "twitter": { "cookies": { "auth_token": "PASTE_THE_VALUE", "ct0": "PASTE_THE_VALUE" } } } }
```

The path of a `cookies.txt` works only in a config file on the server.

## How to ask

`browser`, `request-interval`, `retries`, `retries-api`, `retry-codes`, `sleep`, `sleep-429`, `sleep-extractor`,
`sleep-request`, `sleep-retries`, `timeout`

They take a number, `true` or `false`, a short text such as `2.0-4.0`, or a list of those.

`user-agent` takes a text, but not `browser`. `headers` takes the name of one of gallery-dl's presets, or an object with these
headers: `Accept`, `Accept-Language`, `Cache-Control`, `DNT`, `Origin`, `Pragma`, `Referer`, `Sec-CH-UA` and the headers that
begin with it, `Sec-Fetch-Dest`, `Sec-Fetch-Mode`, `Sec-Fetch-Site`, `Sec-Fetch-User`, `Sec-GPC`, `Upgrade-Insecure-Requests`,
`User-Agent` and `X-Requested-With`.

## Which pictures

`chapter-range`, `chapter-reverse`, `chapter-unique`, `child-range`, `child-unique`, `date-after`, `date-before`,
`date-max`, `date-min`, `file-range`, `file-unique`, `image-range`, `image-unique`, `page-reverse`, `post-range`,
`post-unique`

They take the same values. `whitelist-tags` and `blacklist-tags` take a list of texts. `file-range` and its older name
`image-range` have no effect, because loupe sets the range itself on every call.

## What a site lists

These belong to single sites. They take `true` or `false`, a number, a word or a list of those. A word may contain letters,
digits, spaces and `_ , . : + = -`.

`ads`, `allowed`, `animated`, `announcements`, `api`, `archives`, `article`, `articles`, `attachments`, `audio`,
`author-followups`, `avatar`, `banners`, `bgm`, `bought`, `captions`, `cards`, `cards-blacklist`, `comments`,
`comments-avatars`, `contexts`, `conversations`, `covers`, `data-saver`, `depth`, `descriptions`, `dms`, `embeds`,
`emoticons`, `epilepsy`, `exif`, `expand`, `extensions`, `external`, `extra`, `favorites`, `files`, `filter`, `flash`,
`flat`, `folders`, `format`, `formats`, `full-series`, `fullsize`, `gif`, `gifs`, `group`, `humor`, `image-revisions`,
`include`, `info`, `inline`, `intermediary`, `journals`, `lang`, `layout`, `likes`, `limit`, `livephoto`, `mature`,
`max-posts`, `max-rating`, `metadata`, `metadata-bookmark`, `morecomments`, `movies`, `mp4`, `mviews`, `notes`, `nsfw`,
`offset`, `only`, `order`, `order-files`, `order-posts`, `order-revisions`, `orderby`, `original`, `pagination`,
`period`, `photos`, `pinned`, `posts`, `previews`, `pro-first`, `profile`, `public`, `quality`, `quality-videos`,
`quoted`, `quoted-expand`, `ratings`, `reblogs`, `recursion`, `recursive`, `related`, `renotes`, `replies`, `replurk`,
`reposts`, `retweets`, `revisions`, `sanity`, `search-limit`, `search-pagination`, `search-results`, `search-stop`,
`search-threshold`, `sections`, `selftext`, `sent-requests`, `showmore`, `showreplies`, `size`, `size-max`, `sort`,
`source`, `split`, `static`, `static-videos`, `stories`, `strategy`, `subalbums`, `subcategories`, `subfolders`,
`subtitles`, `svg`, `tags`, `text`, `text-posts`, `text-tweets`, `threads`, `threshold`, `thumbnails`, `tiktok-range`,
`tweet-endpoint`, `twitpic`, `ugoira`, `unavailable`, `unique`, `untagged`, `videos`, `width`, `zip`

## What is left out

Everything that is not on this page is refused, including options that would do no harm but that nobody has checked. These are
left out on purpose:

- Options that run code or programs: expressions, format strings, names of modules, postprocessors, the options of yt-dlp.
- Options that name a file or make gallery-dl write one: a `cookies.txt`, the cookies of an installed browser, archives, `netrc`,
  logs, the cache, further config files.
- Options that decide where a request goes or who can read it: `proxy`, `verify`, the address of a site, and headers such as
  `Host`. With them, the logins in the server's config files could be sent somewhere else.
- The headers `Authorization` and `Cookie` and every header with a token. gallery-dl sends a header to each host it talks to. Use
  the login options and `cookies`.
- `enabled` for `generic`, the part of gallery-dl that [opens any web page](/docs/sources#a-web-page-that-gallery-dl-does-not-know).
- Options that change something in your account on a site, such as adding favourites, or that wait for somebody at a keyboard.

`downloader` and `output` would have no use: loupe lets gallery-dl list files, not download them.

[`LOUPE_ALLOW_COMMANDS_FROM_WEB`](/docs/configuration) switches the limit off, and with it everyone who can open loupe can run
commands on the server.
