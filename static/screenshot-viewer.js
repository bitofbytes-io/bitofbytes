// Keep real image links for unsupported browsers and modified clicks.
;(() => {
  'use strict'
  const dialog = document.querySelector('dialog.nc-viewer')
  if (!dialog?.showModal) return

  const links = Array.from(document.querySelectorAll('[data-nc-shots] .nc-shot a'))
  const stage = dialog.querySelector('.nc-viewer__stage')
  const image = dialog.querySelector('img')
  const title = dialog.querySelector('.nc-viewer__title')
  const note = dialog.querySelector('.nc-viewer__note')
  const count = dialog.querySelector('.nc-viewer__count')
  const prev = dialog.querySelector('.nc-viewer__prev')
  const next = dialog.querySelector('.nc-viewer__next')
  prev.hidden = next.hidden = count.hidden = links.length < 2
  dialog.hidden = false
  let index = 0

  function show(i) {
    index = (i + links.length) % links.length
    const link = links[index]
    const caption = link.closest('figure').querySelector('figcaption')
    image.src = link.href
    image.alt = link.querySelector('img').alt
    title.textContent = caption.querySelector('b').textContent
    note.textContent = caption.querySelector('span').textContent
    count.textContent = (index + 1) + ' of ' + links.length
  }

  links.forEach((link, i) => {
    link.addEventListener('click', event => {
      if (event.defaultPrevented || event.button !== 0 || event.metaKey ||
          event.ctrlKey || event.shiftKey || event.altKey) return
      show(i)
      // WebKit may leave a clicked link unfocused. Set the dialog's return target.
      link.focus({ preventScroll: true })
      dialog.showModal()
      event.preventDefault()
    })
  })
  prev.onclick = () => show(index - 1)
  next.onclick = () => show(index + 1)
  dialog.querySelector('.nc-viewer__close').onclick = () => dialog.close()
  dialog.onkeydown = event => {
    if (links.length < 2 || !['ArrowLeft', 'ArrowRight'].includes(event.key)) return
    event.preventDefault()
    show(index + (event.key === 'ArrowLeft' ? -1 : 1))
  }
  dialog.onclick = event => {
    if (event.target === dialog || event.target === stage) dialog.close()
  }
  dialog.onclose = () => image.removeAttribute('src')
})()
