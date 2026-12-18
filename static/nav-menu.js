;(() => {
  const menu = document.querySelector('.nav-menu')
  if (!menu) return

  function close(restoreFocus = false) {
    if (!menu.open) return
    menu.open = false
    if (restoreFocus) menu.querySelector('summary').focus()
  }

  document.addEventListener('pointerdown', event => {
    if (!menu.contains(event.target)) close()
  })
  document.addEventListener('keydown', event => {
    if (event.key === 'Escape') close(true)
  })
  menu.addEventListener('click', event => {
    if (event.target.closest('a')) close()
  })
  // A hidden open menu would keep the piano shortcuts disabled.
  matchMedia('(max-width: 640px)').addEventListener('change', event => {
    if (!event.matches) close()
  })
})()
