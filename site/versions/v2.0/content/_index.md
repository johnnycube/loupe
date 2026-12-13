---
title: loupe
statement: loupe checks image galleries for new pictures and asks you about each one once.
lead: >-
  It is a web app you host yourself, built on [gallery-dl](https://github.com/mikf/gallery-dl). It polls the galleries you
  follow and shows you only the pictures you have not decided on. Try it on this film.
decided: [keep, pass, keep, pass] # the first frames when the page opens; the loupe lies on the next one
frames:
  - { file: 01-ridge-dawn, title: Ridge at dawn }
  - { file: 02-ridge-dawn-tilted, title: "Ridge at dawn, tilted" }
  - { file: 03-dune-crest, title: Dune crest }
  - { file: 05-oranges-blurred, title: "Oranges, out of focus" }
  - { file: 06-oranges, title: Two oranges and a lime }
  - { file: 04-pool-ladder, title: Pool ladder }
  - { file: 07-wall-ochre-close, title: Ochre wall }
  - { file: 08-wall-pink, title: Pink wall }
  - { file: 09-sea-sundown-over, title: "Sundown, overexposed" }
  - { file: 10-sea-sundown, title: Sundown }
  - { file: 11-palm-rose, title: Palm shadow }
  - { file: 12-lights, title: City lights }
app:
  title: The same in the app
  text:
    - >-
      Swipe on a phone, use the arrow keys at a desk, or press the buttons. Pictures of all your sources take turns, so a
      gallery with a thousand new pictures does not bury the one with two. Sources can be grouped into collections and
      reviewed on their own.
    - >-
      What you keep is listed under Selects. You take it with you as a list of addresses or as a ZIP of the files.
  desk: { src: review.webp, width: 1280, height: 820, alt: "loupe in a browser window: the list of sources with the number of new pictures on the left, a picture of mountains at sunset on a white card, and below it the buttons undo, pass and keep." }
  phone: { src: review-phone.webp, width: 780, height: 1560, alt: "loupe on a phone: a picture of a window in an ochre wall on a white card, the buttons undo, pass and keep below it." }
facts:
  title: How it works
  rows:
    - term: Polls
      text: >-
        Every 15 minutes it asks gallery-dl for the 50 newest pictures of each source. A source you add is read from
        beginning to end once. [How polling works](/docs/polling)
    - term: Reads
      text: >-
        Whatever gallery-dl can: several hundred sites, with your own cookies or API keys where a site wants a login.
        [Sites that need a login](/docs/gallery-dl-config)
    - term: Stores
      text: >-
        Addresses, titles and your decisions, in SQLite, PostgreSQL or MySQL. Never the pictures: your browser loads
        them from the site they are on. [Data and databases](/docs/database)
    - term: Runs as
      text: >-
        One container for linux/amd64 with everything in it, or one Go binary beside your own gallery-dl. There is no
        second service.
start:
  title: Get it running
  text: "This starts loupe on your own machine and keeps its data in a volume. Open http://localhost:8787, go to Sources and paste the address of a gallery."
  command: |
    docker run -d --name loupe \
      -p 127.0.0.1:8787:8787 \
      -v loupe-data:/app/data \
      ghcr.io/johnnycube/loupe:v{version}
  link: /docs/getting-started
  linkText: Getting started, with Docker Compose and the first source
limits:
  title: What it does not do
  rows:
    - "It has no login. Whoever reaches its port can read the logins stored in it and change everything, so keep it on localhost or [put a login in front](/docs/reverse-proxy). There are no user accounts either: everybody who gets in shares one queue."
    - "It is not an archive. When a site deletes a picture, loupe can no longer show it. To mirror whole galleries, run [gallery-dl](https://github.com/mikf/gallery-dl) itself."
    - "It does not sort the photos on your disk. For those you want a photo manager."
    - "It does not recognise the same picture in two galleries. You are asked once per source."
    - "It does not send notifications. New pictures wait until you look."
docs:
  title: Documentation
---
