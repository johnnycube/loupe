---
title: Selects and export
description: Get the pictures you kept out of loupe, as a list of addresses for gallery-dl or wget or as a ZIP, and what the ZIP leaves out.
weight: 60
---

Everything you keep is listed under **Selects**, the latest decision first. From there you take it out of loupe in one of
two ways: **URL list** gives you a text file with one address per line, **Download ZIP** the files themselves.

![The Selects page: 13 kept pictures in a grid, the filter by collection and source above it, and the buttons URL list and Download ZIP.](selects.webp)

The filter applies to both, so you can export one collection or one source. The cross on a picture takes it out of Selects
and counts it as passed; it does not go back into the queue.

## The list of addresses

The list is the better choice for anything large or anything behind a login, because the tool that downloads it can have
cookies, retries and a rate limit:

```sh
curl -s http://localhost:8787/api/selects.txt -o selects.txt
gallery-dl -D ~/Pictures/kept -i selects.txt
```

The lines are the addresses of the files. `wget -i selects.txt` works as well where a site needs no cookies. Both keep files
apart that have the same name: gallery-dl puts the address into the name, wget adds a number.

## The ZIP

loupe fetches every file from its site while you download the archive, one after the other. It does that as a plain HTTP
client: without gallery-dl's configuration, so without your cookies.

- A file that the site does not hand out with status 200 is left out, without a message. Compare the number of files with
  the number on the Selects page.
- Each file gets 60 seconds, and that includes your browser's download of it, because loupe passes the file on as it
  arrives. What takes longer is cut short, and nothing shows it: the archive opens without an error. On a slow connection,
  or with big videos, use the list of addresses.
- Of files with the same name, the second is called `1_name.jpg`, and so is every further one. When you unpack the archive,
  they overwrite each other. Use the list if your sites number their files per album.
- Start the download on the Selects page, with a bookmark or with a script. A link on another site, such as a dashboard, gets
  [`cross-site request rejected`](/docs/troubleshooting#cross-site-request-rejected---open-the-zip-from-loupe).
- If nothing is selected, you get the text `no selects` instead of an archive.

Both exports leave Selects as it is. There is no "exported" mark.

## From a script

`scope` takes the same values as in the [HTTP API](/docs/api):

```sh
curl -s 'http://localhost:8787/api/selects.zip?scope=collection:22b64fa2-f114-48a3-7e4a-77141f208f0f' -o outdoors.zip
```
