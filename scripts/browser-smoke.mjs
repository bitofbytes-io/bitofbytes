import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { chromium } from 'playwright-core'

// Run from the repository root against a local server.
const baseURL = process.argv[2] || 'http://127.0.0.1:3000'
const design = JSON.parse(readFileSync('docs/design/nocturne/tokens.json', 'utf8'))
function night(name) {
  const hex = design.color.tokens.find(t => t.name === name).value
  return 'rgb(' + hex.slice(1).match(/../g).map(n => parseInt(n, 16)).join(', ') + ')'
}
const expected = [night('ink'), night('ink-subtle'), night('ink-subtle')]

async function checkGallery(page) {
  await page.goto('/projects/noted')
  const link = page.locator('[data-nc-shots] a').first()
  const shots = await page.locator('[data-nc-shots] a').evaluateAll(links => links.map(a => a.href))
  assert.ok(shots.length > 1)
  const [first] = shots
  await link.click()
  const dialog = page.getByRole('dialog', { name: 'Screenshot viewer' })
  await dialog.waitFor()
  const image = dialog.locator('img')
  assert.equal(await image.getAttribute('src'), first)
  for (const width of [1280, 390]) {
    await page.setViewportSize({ width, height: 900 })
    for (const colorScheme of ['dark', 'light']) {
      await page.emulateMedia({ colorScheme })
      const scheme = await page.evaluate(() => getComputedStyle(document.documentElement).colorScheme)
      assert.equal(scheme, colorScheme)
      const colors = await dialog.evaluate((el, names) => names.map(name => {
        const part = el.querySelector('.nc-viewer__' + name)
        if (!part?.textContent.trim() || !part.getClientRects().length) throw Error('Missing ' + name)
        return getComputedStyle(part).color
      }), ['title', 'note', 'count'])
      assert.deepEqual(colors, expected, colorScheme + ' at ' + width + 'px')
    }
  }
  await page.keyboard.press('ArrowLeft')
  assert.equal(await image.getAttribute('src'), shots.at(-1))
  await dialog.getByRole('button', { name: 'Next screenshot' }).click()
  assert.equal(await image.getAttribute('src'), first)
  await page.keyboard.press('Escape')
  await dialog.waitFor({ state: 'hidden' })
  assert.ok(await link.evaluate(a => document.activeElement === a))
}

async function checkHome(page) {
  const samples = []
  page.on('request', req => {
    if (req.url().endsWith('.mp3')) samples.push(new URL(req.url()).pathname)
  })
  await page.goto('/')
  const missing = await page.evaluate(() => [...document.links]
    .filter(a => a.origin === location.origin && a.pathname === '/' && a.hash && !document.getElementById(a.hash.slice(1)))
    .map(a => a.hash))
  assert.deepEqual(missing, [])
  const revision = process.argv[3]
  if (revision) assert.equal(await page.locator('link[rel="stylesheet"]').getAttribute('href'), '/static/styles.css?v=' + revision)
  for (const [colorScheme, picture] of [['light', 'day'], ['dark', 'lake']]) {
    await page.emulateMedia({ colorScheme })
    await page.waitForFunction(name => {
      const img = document.querySelector('picture img')
      return img.currentSrc.endsWith('/static/piano/' + name + '.webp') && img.complete && img.naturalWidth
    }, picture)
  }
  for (const face of ['16px "DM Sans"', '16px "IBM Plex Mono"', '16px "Instrument Serif"', 'italic 16px "Instrument Serif"']) {
    assert.ok(await page.evaluate(async font => (await document.fonts.load(font)).length, face), face)
  }

  await page.setViewportSize({ width: 390, height: 844 })
  await page.locator('.nav-menu summary').click()
  await page.locator('.nav-menu[open]').waitFor()
  await page.keyboard.down('z')
  assert.equal(await page.locator('.key.lit').count(), 0)
  await page.keyboard.up('z')
  await page.setViewportSize({ width: 1280, height: 900 })
  await page.locator('.nav-menu[open]').waitFor({ state: 'detached' })
  assert.deepEqual(samples, [])
  const loaded = ['A2', 'A3', 'A4', 'Ds3', 'Ds4', 'Ds5'].map(name =>
    page.waitForResponse('**/static/piano/' + name + '.mp3'))
  await page.keyboard.down('z')
  assert.equal(await page.locator('[data-note="0"].lit').count(), 1)
  await page.keyboard.up('z')
  for (const response of await Promise.all(loaded)) {
    assert.ok(response.ok() && (await response.body()).length, response.url())
  }
  assert.equal(samples.length, 6)

  await page.locator('#guide').click()
  assert.ok(await page.locator('#key-help').isVisible())
  await page.locator('[data-note="12"][tabindex="0"]').focus()
  await page.keyboard.press('ArrowRight')
  const next = page.locator('[data-note="13"][tabindex="0"]:focus')
  assert.equal(await next.count(), 1)
  await page.keyboard.down('Space')
  assert.ok(await next.evaluate(key => key.classList.contains('lit')))
  await page.keyboard.up('Space')
}

const browser = await chromium.launch()
try {
  const page = await browser.newPage({ baseURL, reducedMotion: 'reduce' })
  page.setDefaultTimeout(8000)
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.route('**/*', route => new URL(route.request().url()).origin === new URL(baseURL).origin
    ? route.continue() : route.abort())
  await checkHome(page)
  await checkGallery(page)
  assert.deepEqual(errors, [])
  console.log('Home, keyboard, menu and gallery passed.')
} finally {
  await browser.close()
}
