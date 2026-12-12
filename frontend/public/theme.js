/*
 * Sets the theme class before the first paint.
 *
 * A classic script in the head, not a module: modules are deferred, so the page would
 * paint in the wrong theme and then flip. Falls back to the OS setting on a first visit.
 */
;(function () {
  var stored = null
  try {
    stored = localStorage.getItem('tributary.theme')
  } catch (e) {
    // Storage can be disabled; the OS setting is still a good answer.
  }
  var dark =
    stored === 'dark' ||
    (stored === null && window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', dark)
  document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
})()
