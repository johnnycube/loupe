---
title: Keep, pass and undo
description: All keys and gestures for deciding on pictures in loupe, the full screen view, the order of the queue, and how far back undo reaches.
weight: 50
---

On the Review page loupe shows one picture at a time. You keep it or pass it, and the next one follows. The answer is saved
at once, so you can close the page at any point and go on later on another device.

## Keys and gestures

| | Key | Pointer or touch | Button |
|---|---|---|---|
| Keep | `→` | drag the card to the right | heart |
| Pass | `←` | drag the card to the left | cross |
| Undo | `↑` or `Backspace` | | curved arrow |
| Full screen | | tap or click the card | |
| Leave full screen | `Esc` | tap or click beside the picture | cross, top right |

A drag counts from 100 pixels on. Let go earlier and the card slides back. While you drag, the card shows which answer it
is about to be.

![A card dragged to the right on the Review page: it is tilted and stamped KEEP, and the next card is visible behind it. On the left is the list of collections and sources with the number of waiting pictures.](keep.webp)

The keys also work in full screen. They work while the cursor is in the filter field too, so `Backspace` there undoes your
last decision instead of deleting a letter. Select the text and type over it. And they work together with `Alt`, `Ctrl` or
`Shift`: `Alt`+`←`, which goes back a page in many browsers, passes the picture here.

**original** at the top of the card opens the picture at its site's address in a new tab.

## Undo

Undo puts the last picture back on top, for the last 50 decisions since you opened the page or picked another source. A
**Rescan** of what you are reviewing also starts the count anew.

The last picture of a queue cannot be undone: once the card is gone, so is the button, and the keys do nothing. There is no
list of passed pictures to go back to. A picture you kept can still be [taken out of Selects](/docs/selects).

## What comes next

Pictures of different sources take turns, so that a gallery with a thousand new pictures does not bury the one with two.
Within a source the picture loupe stored last comes first. gallery-dl reads a gallery from the newest picture to the oldest, so
the pictures of one scan come oldest first. Those of a later poll come before them.

The list on the left, or above the card on a phone, narrows the queue to one collection or one source. The number is what
waits there. **Stale** appears when there are undecided pictures whose source got
[another address](/docs/sources#change-the-address).

## What the card loads

The card shows the preview the site offers and full screen the original file. Your browser loads both from the site, not
from loupe, and warms up the next three in advance; `LOUPE_PRELOAD_DEPTH` [changes that number](/docs/configuration).
Animated GIFs run on the card. Videos (MP4, WebM, MOV, OGV) play without sound there, and with controls in full screen.

Because the browser does the loading, a site that shows its files only to members, or only on its own pages, leaves the
card empty even when polling works. loupe does not pass gallery-dl's cookies on to the browser.

## Two devices at once

There is one queue for everybody who uses the same loupe. Each open page fetches 30 pictures in advance, so two people at
once will see some of them twice. The last answer counts.
