;(function () {
  var stored = null
  try {
    stored = localStorage.getItem('tributary.theme')
  } catch (e) {
  }
  var dark =
    stored === 'dark' ||
    (stored === null && window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', dark)
  document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
})()
