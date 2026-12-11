---
title: Web app
description: Chat, the source pane, playback, and search in the Vue app.
---

The web app and the API are separate Compose services. This page is how a person uses the app on the local stack. The [display policy](/tributary/concepts/display-policy/) decides how much text the reader returns. [Citations](/tributary/concepts/citations/) covers how a chip is built. [Getting started](/tributary/getting-started/) covers `make dev-up`.

## Two services

`make dev-up` starts the database, the API, and the Vite app. Open the app at `http://127.0.0.1:5173/`. The API listens on `127.0.0.1:8080` and does not serve the UI. The web server proxies `/v1` and `/mcp` to the API, so the browser talks only to the web origin. The [self-hosting](/tributary/self-hosting/) page lists the services. The production web image serves the built files and proxies the same two paths.

## Chat

The app starts on a single **Sign in** button and never links to public sign-up. Sign-in is authorization code + PKCE at the configured auth server, and the access token is held in memory only, never in `localStorage` or `sessionStorage`, so a reload needs a new sign-in (see [local auth setup](/tributary/self-hosting/auth/)). The settings menu shows the signed-in subject and **Sign out**, which clears the token and ends the auth-server session. The transcript is labelled Conversation. With no messages, the page says **Ask a question.** and offers **What subjects are in the corpus?** and **Which documents mention a place?** The prompt placeholder names where the thread stands rather than staying fixed: `What would you like to know?` on an empty thread, `Reading the corpus. Your next question can wait until this finishes.` while a job runs, and `Ask a follow-up in this thread — it will plan a new research turn.` once a report is in it. The reloaded page reads the job state from `GET /v1/research/{id}`, so a thread reopened while its job is still reading keeps the running hint and a disabled composer instead of looking blank. **Submit** sends the question to the action the Follow-up panel has selected — `POST /v1/research/{id}/clarify` once a report is in the thread, `POST /v1/research` before that — and both are metered: a daily limit or the instance spending cap answers with HTTP 429 `limit_reached` and the page shows that message ([usage and limits](/tributary/reference/configuration/#usage-and-limits)). While the answer text is still empty, a shimmering status line names the phase — Searching or Writing — over a rotating one-line description of what is happening. The same control is **Stop** while the answer is streaming. A copy icon appears once the answer has text, and copies that answer with its source titles. **New conversation** starts a thread, and earlier threads are listed under **Conversations**. Both side panels collapse: the conversations rail sits at the far left and the source rail at the far right, and each stays visible with its panel closed. A **View all Sources** button sits above the prompt and opens upward over the transcript, listing every work cited in the conversation once each. A failure to list conversations or to load one is an alert on the page. The transcript does not show a provider-fallback banner; that event is on the [SSE](/tributary/reference/sse/) stream. With `make dev-up` the chat model is the local fake, so the answer is one sentence and has no citation chips. A chip appears when the answer contains a verified `[n]` marker. A marker with no citation is plain text, not a link.

## Source pane

A citation chip or a search hit opens a pane labelled Source on the same page. The pane closes from the rail toggle at the far right, and closing it keeps the passage loaded. The address stays on `/` or `/search`. The pane shows one source. Opening a different source replaces it and stops playback. Opening another citation of the same media seeks in place.

The thread's whole source list is a centred modal of dark frosted glass, opened by **⤢ View all Sources (n)** under the pinned research question. The button used to appear above the composer as well; it was removed from there so the **Continue Report** panel could take that row, which is where the plan editor sits. The card is centred by the overlay's grid rather than a translated box, is most of the viewport wide, and only the list scrolls: the card has a max height and the list is the flex child that takes it, so twenty-five works scroll inside the modal instead of running off the page. It groups by work — a book cited from nine passages is one entry with nine numbers.

A number opens the standard citation popover **over the list**, showing the publication, the cited passage and its context; the modal stays open, so checking several sources is not a sequence of open-and-close. That popover is portalled into the dialog's own element rather than `<body>`, because the dialog hides everything outside itself from assistive technology and traps focus. Only **Show in context** leaves: it closes the modal and opens the passage in the source pane, since the pane sits beside the transcript and a dialog left on top would cover it.

## Reader

A book or an article shows the passage. The cited span is a highlighted mark, scrolled into view, when the content response includes that span. A sticky header carries the title, authors, kind, publication and date, and a sticky footer offers the file download or the publisher page. The policy key is `display.full_text`. The shipped default is `quotes_only`. `tributary.example.yaml` sets `display.full_text` to `all`, so the local stack returns the passage. When the policy shortens the text, the pane says **This passage was shortened.** Pasting `/read/{document_id}` opens that reader as a full page. Downloading a book asks first, showing its title, author, format and host.

## Playback

A podcast episode uses the audio player. A direct video file uses the video player. The player seeks to the cited second after the media can seek. **Play from here** seeks to that second again. A YouTube citation uses a `youtube-nocookie` iframe titled Video and does not load the YouTube IFrame API script. Any other video host is **Open video** in a new tab at `#t=`. The app has no persistent mini-player and no transcript that follows the playhead. Both are deferred in the repository `planning/FUTURE.md`.

## Search

Open `http://127.0.0.1:5173/search`. The field is **Query** and the button is **Search**. The page calls `POST /v1/search`. Choosing a hit opens the same source pane, and the address stays on `/search`.
