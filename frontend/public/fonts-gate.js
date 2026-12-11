/*
  Holds the page back until the two faces the first screen draws with are in hand,
  then reveals it in one go.

  Without this, `font-display` decides what the reader sees, and every value is a
  compromise: `swap` flashes the fallback serif and re-lays out (measured: the new-chat
  heading jumped 438px -> 387px while visible), `block` hides only the text set in that
  face, and `optional` keeps the fallback serif for the whole load on a slow connection.
  Gating means the swap happens before anything is on screen, so there is nothing to
  watch and `block` never has to hide anything.

  A classic script, not a module: modules are deferred, so the reveal would race the
  first paint. It is loaded from `public/` because the production CSP is
  `script-src 'self'` with no `unsafe-inline`, which refuses an inline script.

  The page is never left blank, in three independent ways:
    - `index.html` hides the app with a CSS animation that flips it visible after 3s,
      which needs no JavaScript at all;
    - `<noscript>` in `index.html` reveals immediately;
    - and the timeout below calls reveal() itself.
*/
(function () {
  var root = document.documentElement
  var revealed = false

  function reveal() {
    if (revealed) return
    revealed = true
    root.classList.remove('fonts-pending')
  }

  // Belt and braces with the CSS timeout: whatever happens, show the page.
  window.setTimeout(reveal, 3000)

  if (!document.fonts || typeof document.fonts.load !== 'function') {
    reveal()
    return
  }

  // load() is what actually starts the request; waiting on fonts.ready alone would
  // resolve immediately here, because nothing has asked for a face yet.
  var faces = [
    document.fonts.load('400 1rem Aboreto'),
    document.fonts.load('400 1rem "Chivo Variable"'),
  ]

  Promise.all(faces)
    .then(function () {
      var app = document.getElementById('app')
      if (!app) {
        reveal()
        return
      }
      // Revealing onto an empty root would just trade one flash for another.
      if (app.childElementCount > 0) {
        reveal()
        return
      }
      var observer = new MutationObserver(function () {
        if (app.childElementCount > 0) {
          observer.disconnect()
          reveal()
        }
      })
      observer.observe(app, { childList: true })
    })
    .catch(reveal)
})()
