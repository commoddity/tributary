---
title: Web app
description: Chat, the source pane, playback, and search in the Vue app.
---

The web app and the API are separate processes with separate images. This page is how a person uses the app. The [display policy](/tributary/concepts/display-policy/) decides how much text the reader returns. [Citations](/tributary/concepts/citations/) covers how a chip is built. [Getting started](/tributary/getting-started/) covers running both.

## Two services

The API and the web app are started separately; the app is the Vite build on `http://127.0.0.1:5173/`. The API listens on `127.0.0.1:8080` and does not serve the UI. The web server proxies `/v1` and `/mcp` to the API, so the browser talks only to the web origin. The [self-hosting](/tributary/self-hosting/) page lists what a deployment provides. The production web image serves the built files and proxies the same two paths.

## Chat

The app starts on a single **Sign in** button and never links to public sign-up. Sign-in is authorization code + PKCE at the configured auth server, but the exchange belongs to the API: it is a confidential client that keeps the access and refresh tokens, and the browser receives one `HttpOnly`, `SameSite=Lax` session cookie and no token at all, so a reload keeps the reader signed in and where they were (see [auth](/tributary/self-hosting/auth/)). The settings menu shows the signed-in email and **Sign out**, which drops the session and, when the server publishes one, redirects to its end-session endpoint. The floating right capsule also opens a centred **Account** modal: the signed-in email with a role badge (**Admin** or **Beta tester**), the theme control labelled **Dark mode** or **Light mode**, and a **Usage and limits** section showing today's quick and research answers against the effective daily limits and research plans made today and all-time (`GET /v1/usage/me`). The transcript is labelled Conversation. With no messages, the page shows **START A NEW RESEARCH SESSION** in the display face at 1.2rem, the library's size (**Corpus Size: 4,576 works · 150 books · 4,426 articles**), a feathered rule, three short paragraphs saying what a question becomes, another feathered rule, an **EXAMPLE QUESTIONS** panel — a bordered area on an off-colour surface, open by default, whose header is an off-colour stripe closed by a bottom border, in the display face, with a chevron that folds it away; folding it animates the body's height rather than hiding it outright, so the prompt below slides up instead of jumping, and the panel narrows with it to the width of the prompt box: closed, what remains is one stripe as wide as the column the reader types in, and the state is remembered so a reader who put the examples away does not find them open again. Every feathered rule on the screen bounds that same column — holding a segmented control for the four shipped methods in reading order, that method's own one-line description under it, and three example questions for the method, one per third of a row that spans 150% of the transcript's reading measure, and finally another rule, a **WHAT DO YOU WANT TO LEARN ABOUT?** heading and the prompt box itself, headed by its **Research setup** strip (sliders icon, title, and a one-line summary of the choices so far, with the method as a badge beside the title) — on a new chat the composer sits there rather than pinned to the bottom of the screen, because the reader has just been handed four ways in and the box to type a fifth is the next thing they want. The box starts 131px tall and can be dragged taller or shrunk back to 64px with the grip in its bottom-right corner, flush with the edge (arrow keys work too, Home and End jump to the bounds), and it holds that height for the session. A stripe across the box's full width closes it: a shade off the field's colour, separated by a top border, carrying the **Start research** submit in the display face with the same enter mark the dock uses, right-aligned. Each method has its own stored pool of up to a hundred questions (`GET /v1/research/suggestions` answers every pool at once), written by the startup refresher against the corpus, so a first paint never waits for a model and the client owns the sampling. Choosing a segment draws that method's three; each method keeps its own three for the session, so switching away and back shows the same ones. The method's description line and the bubble row each reserve their height, and a question that runs long is clamped to four lines with the whole text in its title, so changing method never moves the composer. Generation refuses a question longer than the bubble holds, so the clamp is a backstop rather than what the reader usually sees. A method whose pool is not written yet has its segment disabled, with the reason as its title, and a corpus with no examples at all draws no panel rather than a fallback pair. Clicking an example stages it instead of asking it: the method becomes that example's method, the question fills the box, the chosen bubble stays highlighted in that method's colour, and **Start research** pulses. Editing the box so it no longer holds that question drops the highlight. No tip opens: it covered the button it pointed at, and the pulse is the whole prompt to act. A comparison's example also fills **Works to compare** with the two works it names. Changing method afterwards clears those works, including a switch to literature review, which can take its own optional sources. A timeline's example states its period in words, so the picker adopts it as whole-day bounds and turns **All time** off, because a question that says "between 1960 and 1991" and a control that says All time are describing two different searches. An open period is read the same way: "since 1989" bounds the start and runs to now, and "before 1914" runs from as far back as the picker reaches. Any other method clears the period, since its control is not drawn and a stale bound would travel unseen. The prompt placeholder names where the thread stands rather than staying fixed: the start screen follows the chosen method with an instruction — `Describe the research plan you would like to begin: what do you want to learn, research, analyze, retrieve or deconstruct...` for literature review, `Describe the question you would like answered: what do you want to retrieve, look up or find in the corpus...` for simple retrieval, `Describe the comparison you would like to begin: what do you want to compare, contrast or set beside other sources...` for compare sources, and `Describe the timeline you would like to begin: what do you want to trace, order or follow over time...` for build a timeline — the dock says `What would you like to know?` on a thread that has no report yet, `Reading the corpus. Your next question can wait until this finishes.` while a job runs, and once a report is in it the placeholder follows the report's method — `Ask a follow-up in this thread — it will plan a new research turn.` for literature review, and `Ask a follow-up — it answers directly from the corpus without a plan.` after a simple-retrieval report. The reloaded page reads the job state from `GET /v1/research/{id}`, so a thread reopened while its job is still reading keeps the running hint and a disabled composer instead of looking blank. **Submit** sends the question to the action the Follow-up panel has selected — `POST /v1/research/{id}/clarify` once a report is in the thread, `POST /v1/research` before that — and both are metered: a daily limit or the subject's spending cap answers with HTTP 429 `limit_reached` and the page shows that message ([usage and limits](/tributary/reference/configuration/#usage-and-limits)). While the answer text is still empty, a shimmering status line names the phase — Searching or Writing — over a rotating one-line description of what is happening. While a job runs, the status block is bottom-aligned and every row is one clamped line — the label, the progress bar, the question being worked on — with the whole text of each in its tooltip. The height is fixed by that, not by a reserved box, so a longer sub-question cannot move anything and a short one leaves no gap above the composer. While a turn is planning, reading, writing or reviewing, the **Research setup** strip above the prompt is hidden: the status is the only band over the prompt until the job stops, and it comes back when a plan waits for review. A plan modification says it is applying the change only while the write is in flight, then hands over to the standard reading progress rather than holding its own label through the whole run. The same control is **Stop** while the answer is streaming; on a research run it asks before it acts, then returns the plan to the modify screen so the reader can change it and start again rather than throwing the question away. A copy icon appears once the answer has text, and copies that answer with its source titles. **New conversation** starts a thread, and earlier threads are listed under **Conversations**. A row truncates a long title; hovering it shows the full first question. Both side panels collapse from floating capsules fixed at the top-left and top-right of the chat screen, easing open and closed over half a second. The left capsule holds the brand mark, the conversations toggle and **New chat**, widening the brand mark while the sidebar is open and fading to an icon-only mark when it is closed. An administrator also sees a blue shield icon on the left of that capsule, which opens the admin modal. Clicking the full mark closes the conversations panel; clicking the icon-only mark opens it. The right capsule holds the source-panel toggle and the settings menu. The **DEBUG** download sits at the bottom right of the admin modal. When both side panels are open, each capsule sits 8px from the centred research question card. The conversations panel keeps its left-only width when the source panel is closed. The conversations panel widens into spare room when the source panel is closed, at three quarters of that spare width, so more of each thread title stays visible. The turn navigator stays hidden while the first turn is still planning, and fades in once that turn's report is in, including the first completed turn, which then has both a plan line and a report line. A later turn stays on the rail while it runs. A follow-up that skips plan review still has a plan line; clicking it jumps to the working panels while that turn runs, and to the question that started the turn once the report is in. Report tooltips use the same titles as the headings: **Research report** for the first, then **Research report - Round two**. It and the export rail stay a fixed inset from the open side panel, or from the screen edge when that panel is closed. The Account modal holds the theme selector. There is one strip above the composer, and its context decides what it is: **Research Setup** on a thread with no plan, **Modify Research Plan** while a plan awaits review (the strip offers **Modify** or **Start research**, and the plan card's **What I will investigate** and **The ideas in play** headings each open that panel on the matching section), **Continue Report** once a report is in the thread, and none after a `simple-retrieval` report, where the dock keeps only its prompt and **Retrieval** submit. Only one is ever mounted, so the reader never faces two bands of chrome over one prompt, and no strip shows while a turn is planning or reading, where the status line is the only band worth reading. Every context wears the same band — square at the bottom with a bottom border, a sliders icon, a one-line summary and a `?` — and opens the same way: the body slides up over a blurred page so the transcript never moves, and an X in its top corner closes it. Setup and the plan editor disable the prompt while open, because their own buttons are the submit; the continuation strip does not, because it configures the turn the reader is typing into. The body holds the method picker — the four shipped methods in reading order, simple retrieval first and build a timeline last, and no way to leave it unset — a pill for each work kind the library holds with a live row naming the current selection (**All media types**, **Books only**, **Articles, Books**), which reads the draft as the pills change rather than only after Save, a **News outlets** choice of **All**, **News only** and **Exclude News** with a sentence that follows the choice just made — disabled, and left out of the question, when every selected media type is Books, because a book cannot be news — and, when the chosen method declares a works mode (a timeline's optional period range appears when it declares one; simple-retrieval draws neither the works controls nor the date range), the works the reader chose as removable chips beside a **Choose works** button. That button opens a dialog with a query box, a **Search** button and a media-type filter that is the setup's own choice; the search matches title, authors, publication and subjects, and pages twenty at a time with the match total shown, so a broad subject query says "21–40 of 3,053" rather than passing off its first page as the library. Each result names the author, publication, year and media type, so two works sharing a title can be told apart. **Save** sends those choices with the first question and closes, and **Discard** asks before putting the draft back. A thread shows the same strip with the job's stored scope locked and the method still adjustable. Its blocking sentence explains a disabled save. A **View all Sources** button sits above the prompt and opens upward over the transcript, listing every work cited in the conversation once each. A failure to list conversations or to load one is an alert on the page. The transcript does not show a provider-fallback banner; that event is on the [SSE](/tributary/reference/sse/) stream. With a fake chat model the answer is one sentence and has no citation chips. A chip appears when the answer contains a verified `[n]` marker. A marker with no citation is plain text, not a link.

## Source pane

A citation chip opens a pane labelled Source on the same page. The pane closes from the source-panel toggle in the floating right capsule, and closing it keeps the passage loaded. The address stays on `/`. The pane shows one source. Opening a different source replaces it and stops playback. Opening another citation of the same media seeks in place.

The thread's whole source list is a centred modal of dark frosted glass, opened by **⤢ View all Sources (n)** under the pinned research question. The button used to appear above the composer as well; it was removed from there so the **Continue Report** panel could take that row, which is where the plan editor sits. The card is centred by the overlay's grid rather than a translated box, is most of the viewport wide, and only the list scrolls: the card has a max height and the list is the flex child that takes it, so twenty-five works scroll inside the modal instead of running off the page. It groups by work — a book cited from nine passages is one entry with nine numbers. After a follow-up report, the list is headed by the round that added each source — **Round one**, **Round two** — and a work cited in two rounds appears under each with that round's numbers.

A number opens the standard citation popover **over the list**, showing the publication, the cited passage and its context; the modal stays open, so checking several sources is not a sequence of open-and-close. That popover is portalled into the dialog's own element rather than `<body>`, because the dialog hides everything outside itself from assistive technology and traps focus. Only **Show in context** leaves: it closes the modal and opens the passage in the source pane, since the pane sits beside the transcript and a dialog left on top would cover it.

## Reader

A book or an article shows the passage. The cited span is a highlighted mark, scrolled into view, matching the quote the citation popover highlighted rather than the wider chunk around it. Passage text wraps inside the source panel and the full-screen reader, so a line never runs past the available width and neither view opens a horizontal scrollbar. A sticky header carries the title, authors, kind, publication and date, plus a **Contents** control listing the document's section titles in order and jumping to a chosen one, and a sticky footer offers the file download or the publisher page. The policy key is `display.full_text`. The shipped default is `quotes_only`. `tributary.template.yaml` sets `display.full_text` to `all`, so a template-based config returns the passage. When the policy shortens the text, the pane says **This passage was shortened.** Pasting `/read/{document_id}` opens that reader as a full page. Downloading a book asks first, showing its title, author, format and host.

## Playback

A podcast episode uses the audio player. A direct video file uses the video player. The player seeks to the cited second after the media can seek. **Play from here** seeks to that second again. A YouTube citation uses a `youtube-nocookie` iframe titled Video and does not load the YouTube IFrame API script. Any other video host is **Open video** in a new tab at `#t=`. The app has no persistent mini-player and no transcript that follows the playhead. Both are deferred in the repository `planning/FUTURE.md`.

## Search

The standalone `/search` and `/research` views have been retired; unknown paths are answered by the existing non-HTML 404 handling. The search API itself remains at `GET` and `POST /v1/search`.

## Admin panel and instance branding

`/admin` is visible only to a session holding `admin:manage`; the API answers 403 for
any other token. The panel opens as a centred modal from the blue shield on the left of the
left capsule or the Settings menu, and `/admin` redirects to `/?admin=1`
to open the same modal. It has a left section nav (Users, Invites, Settings, Spend,
Branding) with inline per-section feedback. The left panel footer shows the
running API version and a disabled Beta feedback placeholder marked available
after F09.

Each user card in **Users** carries a balance line and a **Refresh balance** button
scoped to that card: the figure is read from the provider only when pressed, never while
the list loads, so opening the panel does not fan out one outbound call per user. A user
with no stored key shows that their calls use the instance key and keeps their spend
figure. A failed read is an inline error with the button still available, never a zero.
The **Spend** section opens with the instance account's own provider balance, naming the
total, the part of it that is expiring free credit when non-zero, the topped-up amount
and the drop over the last seven days. The **Spend** section's chat block changes the live
primary model, the router strategy and the instance key without a restart.

Below that, **Who spent what** lists every user who spent in the current UTC month, by
email, with their month-to-date cost, the amount still in flight, the token split (uncached
input, cached input, output, reasoning), and the cost broken down by usage kind, research
method, provider/model and route reason. A route reason names why a call left the primary
provider: `trigger` for a question the operator's list marked, `pin` for a job already on
the refusal hop, `refusal` for a real refusal, and `provider_error` for an outage. The
**Jobs** button on a row opens that user's research jobs for the month with their method,
corrected spend, state and whether the job was pinned. The view never shows a question or
a passage, and a user the identity provider no longer knows still appears with their spend
and an empty email.

An admin can upload a full-width logo, an icon-only logo, a favicon and a link-preview
image (PNG, WebP, JPEG, ICO or SVG, up to 256 KiB each). The set is stored in the database so backups cover it,
served publicly from `GET /v1/branding/logo` and `GET /v1/branding/favicon`, and used on
the sign-in screen, the floating left capsule and the browser tab. Without an upload, or
after clearing it, the web app and the tab fall back to the bundled Tributary SVGs.

A browser tab cannot inherit the page's CSS, so a one-colour SVG is recoloured for the
reader's colour scheme: black on light chrome, white on dark. A raster upload is served
unchanged, because recolouring a photograph is not a decision the server may make.

### Site name and link previews

The same section sets the instance's own **site name**, a **description** and a
**link-preview image**. An instance that sets a name shows none of the product's own name
anywhere a visitor or a crawler can see it: the tab, the page title, the social preview,
and the wordmark's alt text. An instance that sets nothing keeps the product's name, which
is the correct default rather than a leak.

The tags have to be in the served HTML. A link unfurler fetches the response and never
runs the app, so `og:title` and `og:image` set by a script are invisible to it. The web
server reads `GET /v1/branding/meta`, caches the answer for 30 seconds, and writes the
tags into `index.html` as it serves it — escaping the name, and making the image path
absolute from the request's `Host` and `X-Forwarded-Proto`, because the API does not know
the public origin. An unreachable API serves the shell unchanged rather than an error
page, so a preview never records a failure.

The preview image falls back to the uploaded full logo, then to the bundled mark, so a
minimal setup still previews with the instance's own mark.

### The bundle carries no product name

Everything the browser downloads is public: a visitor can read the JavaScript, and an
asset filename is in the HTML. So the product's name is kept out of the bundle entirely —
storage keys are `ui.…`, the bundled marks are `brand-full.svg` and `brand-icon.svg`, the
session cookies are `session`, `auth_state` and `auth_return`, and an instance that sets no
site name is labelled `Research`.

The name belongs in this repository, the README and these pages. It does not belong in
something a visitor downloads, because a string in the bundle is a direct link from a
deployment back to this repository. `make lint-web-bundle` reads `frontend/dist` after the
build and fails if the name reappears anywhere in it.

### Keeping the site out of search results

An instance is **not indexable by default**. Until an operator ticks "Let search engines
index this site", the deployment asks crawlers to stay away through every mechanism that
exists, because each one alone is easy to ignore:

| Signal | Where it is served | What it does |
| --- | --- | --- |
| `robots.txt` | `GET /robots.txt` | `Disallow: /` — refuses every path rather than listing a few, since a partial list still lets a crawler walk the rest. The web server forwards this one dotted path to the API, because it owns the policy and a dotted path would otherwise be treated as a static asset |
| robots meta tag | in the served HTML | `noindex, nofollow, noarchive, nosnippet, noimageindex` |
| `X-Robots-Tag` | every response | the same directive as a header, so it covers an asset a crawler fetches directly |

None of this is secrecy. A crawler that ignores `robots.txt` is not stopped by it, so treat
the setting as "do not advertise" rather than "cannot be reached": an unguessable hostname
and a sign-in wall are the things that actually keep a beta private. Turning the setting on
removes all three signals at once, which is the point at which a site becomes discoverable.
