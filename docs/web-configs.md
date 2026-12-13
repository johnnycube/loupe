# gallery-dl configs entered in the web UI

An inline config on a source and a shared config are entered in the browser, or
sent to the API. gallery-dl's configuration can do a lot more than log in to a
site: some options run code or programs, or read and write files. Loupe has no
login, so a config that comes through the web may only contain the options on
this page. Everything else is refused, when you save it and again on every run,
so configs that were already in the database or came from `loupe import` are
checked as well.

The message names the option, for example

> gallery-dl option "extractor.twitter.archive" is not allowed here; it belongs
> in a config file on the server

Config files on the server are not checked. Put there whatever you need.

The options are chosen so that a visitor cannot run anything with them, reach
files, or send logins from the server's own config files to a place of their choice.
The [address of a source](#addresses) is limited for the same reason. That rests on
a look through the source of one gallery-dl version, so it lowers the risk and does
not remove it. Set up only the logins you need, each
[below its site](#logins-in-the-servers-config). This does not replace a login.
Whoever reaches Loupe's port can still read the stored configs with their cookies
and keys, change or delete sources, and see whatever the server's logins can see on
a site.

## Form

```json
{
  "extractor": {
    "sleep-request": 2,
    "rule34": { "api-key": "...", "user-id": "..." },
    "deviantart": { "original": false }
  }
}
```

Only `extractor` is accepted at the top. Below it an option can stand for all
sites or for one site. The site has to be one that gallery-dl knows; `gdlsites.go`
has the list. Sections for a kind of page of a site and for sites you define
yourself only work in config files on the server. Members named `//` or `#` with a
text are comments and are left out.

gallery-dl gets the checked value written out again, not the text you typed. If
a name occurs twice in an object, the last one counts.

## Options

### Login

`access-token`, `access-token-secret`, `api-key`, `api-secret`, `api-token`,
`client-id`, `client-secret`, `crt`, `csrf`, `fb-dtsg`, `lsd`, `password`,
`passwords`, `referer`, `refresh-token`, `token`, `user-id`, `username`

take a text. `cookies` takes an object of names and values:

```json
{ "extractor": { "twitter": { "cookies": { "auth_token": "...", "ct0": "..." } } } }
```

A `cookies.txt` is a file, so it goes into a config file on the server.

### Connection

`user-agent` takes a text. `headers` takes an object of names and values, or the
name of one of gallery-dl's presets. Only headers that describe the browser are
accepted: Accept, Accept-Language, Cache-Control, DNT, Origin, Pragma, Referer,
Sec-CH-UA and its relatives, Sec-Fetch-Dest, -Mode, -Site and -User, Sec-GPC,
Upgrade-Insecure-Requests, User-Agent and X-Requested-With.

`browser`, `request-interval`, `retries`, `retries-api`,
`retry-codes`, `sleep`, `sleep-429`, `sleep-extractor`, `sleep-request`,
`sleep-retries`, `timeout`

take a number, `true` or `false`, a short text such as `2.0-4.0`, or a list of
those.

### Which files

`chapter-range`, `chapter-reverse`, `chapter-unique`, `child-range`,
`child-unique`, `date-after`, `date-before`, `date-max`, `date-min`,
`file-range`, `file-unique`, `image-range`, `image-unique`, `page-reverse`,
`post-range`, `post-unique`

take the same values as the connection options. `whitelist-tags` and
`blacklist-tags` take a list.

Loupe sets `file-range` itself on every run, so `file-range` and its older name
`image-range` have no effect here.

### Options of single sites

These choose what a site module lists and in which form. They take `true` or
`false`, a number, a word, or a list of those; letters, digits, spaces and
`_ , . : + = -` are fine, anything else is not.

`ads`, `allowed`, `animated`, `announcements`, `api`, `archives`, `article`,
`articles`, `attachments`, `audio`, `author-followups`, `avatar`, `banners`,
`bgm`, `bought`, `captions`, `cards`, `cards-blacklist`, `comments`,
`comments-avatars`, `contexts`, `conversations`, `covers`, `data-saver`,
`depth`, `descriptions`, `dms`, `embeds`, `emoticons`, `epilepsy`, `exif`,
`expand`, `extensions`, `external`, `extra`, `favorites`, `files`, `filter`,
`flash`, `flat`, `folders`, `format`, `formats`, `full-series`, `fullsize`,
`gif`, `gifs`, `group`, `humor`, `image-revisions`, `include`, `info`,
`inline`, `intermediary`, `journals`, `lang`, `layout`, `likes`, `limit`,
`livephoto`, `mature`, `max-posts`, `max-rating`, `metadata`,
`metadata-bookmark`, `morecomments`, `movies`, `mp4`, `mviews`, `notes`,
`nsfw`, `offset`, `only`, `order`, `order-files`, `order-posts`,
`order-revisions`, `orderby`, `original`, `pagination`, `period`, `photos`,
`pinned`, `posts`, `previews`, `pro-first`, `profile`, `public`, `quality`,
`quality-videos`, `quoted`, `quoted-expand`, `ratings`, `reblogs`,
`recursion`, `recursive`, `related`, `renotes`, `replies`, `replurk`,
`reposts`, `retweets`, `revisions`, `sanity`, `search-limit`,
`search-pagination`, `search-results`, `search-stop`, `search-threshold`,
`sections`, `selftext`, `sent-requests`, `showmore`, `showreplies`, `size`,
`size-max`, `sort`, `source`, `split`, `static`, `static-videos`, `stories`,
`strategy`, `subalbums`, `subcategories`, `subfolders`, `subtitles`, `svg`,
`tags`, `text`, `text-posts`, `text-tweets`, `threads`, `threshold`,
`thumbnails`, `tiktok-range`, `tweet-endpoint`, `twitpic`, `ugoira`,
`unavailable`, `unique`, `untagged`, `videos`, `width`, `zip`

## What is left out, and why

Everything that is not in the list above is refused, also options that do no harm
but that nobody has looked at. These are left out on purpose:

- **Options that can run code or programs**: expressions, format strings, names of
  modules, post-processing, yt-dlp's options.
- **Options that name a file or make gallery-dl write one**: cookies files, cookies
  of an installed browser, archives, `netrc`, tag lists in a file, saved pages,
  logs, the cache, further config files.
- **Options that choose where a request goes or who can read it**: `proxy` and
  `proxy-env`, `verify`, the address of a site (`root`, `pattern`, `domain`,
  `endpoint` and the like), and headers such as `Host`. A visitor could use them to
  get at the logins in the server's config files.
- **Headers with a login**, `Authorization`, `Cookie` and tokens of any name.
  gallery-dl sends a header to every host it talks to for a source. The login
  options and `cookies` are there for this.
- **`enabled` for `generic`**, which has gallery-dl open any address on the web, with
  the cookies and headers that are set for all sites.
- **Options that change something in your account on a site**, such as adding
  favourites or watching an artist, or that wait for somebody at a keyboard.

`downloader` and `output` have no use here: Loupe has gallery-dl list files, not
download them.

## Config files on the server

A source can name a config file. It must be in one folder, by default the one
gallery-dl uses itself: `$XDG_CONFIG_HOME/gallery-dl`, or `~/.config/gallery-dl`
(in the container `/app/.config/gallery-dl`). `LOUPE_CONFIG_DIR` names another one.
A file name is enough; a full path works as well. Links in the folder are followed.
A name with `$` is refused, because gallery-dl would replace it with a variable.

Everybody who can open Loupe can pick any file in that folder for any source, so
keep only files there that are meant for it. The same goes for gallery-dl's own
config: its logins are used for every source on their site, whoever added it. The
folder must not be writable through some other service that its users can reach.

### Logins in the server's config

Put each login below its site, not directly below `extractor`:

```json
{ "extractor": { "deviantart": { "cookies": { "auth": "..." } } } }
```

What stands directly below `extractor` is set for every site. gallery-dl then sends
those cookies, headers and names with passwords to each site that somebody adds as
a source, and with `generic` switched on to any address on the web. A cookies file
in the format of browsers is safer than an object as well, because it says which
domain each cookie belongs to.

## Addresses

The address of a source starts with `http://` or `https://`, then comes the host
name, a port if needed, and a `/` before anything else. A name or password in front
of an `@` is refused, and so is `\`. The host name consists of letters, digits, `-`,
`_` and `.`; for names with other letters use the `xn--` form, which the address bar
of most browsers gives you when you copy the address. Spaces and other letters behind
the host name are fine. gallery-dl recognises a site by the text of the address, and
with these rules that is always the host the request goes to.

For some sites gallery-dl accepts more host names than the site has, and sends the
login for the site there. Loupe has a list of the real names of bunkr, fapreactor,
hiperdex, imgdrive, imgtaxi, imgwallet, mangapark, Pinterest and xhamster. Other
names that look like one of these are refused, also mirrors that are not on the
list. On Pinterest that concerns the country domains Loupe does not know, such as
`pinterest.com.pe`: use the same address on `www.pinterest.com`.

`https://bsky.app/profile/NAME/likes` only works for the account that is logged in.
To list the likes of others, gallery-dl asks the server of that account, and sends
the login's session to it.

## Messages

When a request fails, gallery-dl prints the full address, which for some sites
contains the API key. Loupe cuts everything behind the `?`, a login in front of the
`@`, and values behind names like `api_key`, `token`, `password` and `secret`, before
it stores and shows a message. Run gallery-dl itself on the server if you need the
full one.

## Switching the check off

`LOUPE_ALLOW_COMMANDS_FROM_WEB=true` accepts every gallery-dl option from the web.
**Whoever can open Loupe can then run commands as Loupe's user.** It is meant for
people who have put a login of their own in front of Loupe and trust everyone
behind it that far. Loupe prints a warning when it starts that way. With a value
that is neither true nor false the check stays on, and Loupe says so when it starts.

## For developers: adding an option

The list is `optionGroups` in `gdlconfig.go`; a test compares it with this page.
It was made from the source of gallery-dl 1.32.22. Before adding an option, find
every place in gallery-dl that reads it, in all site modules and not just the one
at hand, and follow the value. It must not end up in an expression, a format
string, a file name, a module name or a program. Then ask: with this option and a
source address of their choice, can a visitor make a login from the server's config
go to another host, or come back in a form they can read? If so, leave it out. Pick
the narrowest kind of value that works.

A new gallery-dl version can give an allowed name a new meaning.
`scripts/gallery-dl-names.py --check`, part of `make audit`, reads the source of the
version pinned in the Dockerfile if that is not the one the names were written for.
It fails when

- an allowed option is read in a new place outside the site modules,
- a site has the name of an option now,
- a site has a new host pattern that fits names nobody wrote down, such as
  `site\d?\.com`. If the module takes the host from the address, add the real names
  to `siteHosts` in `gdlconfig.go`.

It lists other new host patterns, and site modules that read an allowed option for
the first time. Look there for modules that open an address taken from a response,
too: the login must not go along to a host a visitor can name. Afterwards
`make gallery-dl-names` writes the list of sites and the names the tests use anew.
New sites are refused until then.
