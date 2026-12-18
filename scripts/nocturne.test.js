// Run the shipped classic script with controllable sample loading and inputs.
// These timing tests need no browser or audio device.
const { test } = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const vm = require('node:vm')
const { setImmediate: nextTurn } = require('node:timers/promises')

const script = new vm.Script(fs.readFileSync('static/nocturne.js', 'utf8'))

function instrument() {
  const events = {}
  const record = (name, listener) => { events[name] = listener }
  let elapsed = 0
  const audio = []
  const sample = Promise.withResolvers()
  class AudioContext {
    state = 'running'
    currentTime = 0
    decodeAudioData() { return sample.promise }
    createBuffer() { return { numberOfChannels: 0, duration: 2 } }
    createGain() {
      return { gain: { setValueAtTime() {}, setTargetAtTime() {} }, connect() {} }
    }
    createBufferSource() {
      return {
        playbackRate: {},
        connect: node => node,
        start: () => audio.push('start'),
        stop: () => audio.push('stop'),
      }
    }
  }

  const lit = new Set()
  const note = {
    dataset: { note: '0' }, textContent: 'Z', setAttribute() {},
    classList: { add: x => lit.add(x), remove: x => lit.delete(x), contains: () => false },
    closest: () => note,
    parentNode: { transform: { baseVal: { getItem: () => ({ matrix: { e: 19, f: 180 } }) } } },
  }
  const keyboard = {
    addEventListener: record, setAttribute() {}, setPointerCapture() {},
    querySelectorAll: () => [note],
  }
  const ripples = []
  const elements = {
    '#keyboard': keyboard,
    '#echo': { append() {}, animate() {} },
    '#shortcuts': {},
    'dialog[open], .nav-menu[open]': null,
  }
  const document = {
    addEventListener: record,
    querySelector: selector => selector in elements ? elements[selector] : { setAttribute() {} },
    elementFromPoint: () => note,
    createElementNS: () => ({
      append() {}, setAttribute() {},
      animate(frames) { ripples.push(frames[0].transform); return {} },
    }),
  }
  script.runInNewContext({
    document, window: { AudioContext, addEventListener: record }, AudioContext,
    matchMedia: () => ({ matches: false }), clearTimeout,
    performance: { now: () => elapsed },
    fetch: async () => ({ arrayBuffer() {} }),
  })
  const pointer = { pointerId: 1, button: 0, target: note, preventDefault() {} }
  const key = { code: 'KeyZ', key: 'z', target: { closest: () => null } }
  return {
    lit, audio, ripples,
    down: () => keyboard.onpointerdown(pointer),
    up: () => events.pointerup(pointer),
    cancel: () => events.pointercancel(pointer),
    press: () => events.keydown(key),
    release: () => events.keyup(key),
    async load(delay = 0) {
      elapsed += delay
      sample.resolve({ numberOfChannels: 0, sampleRate: 44100 })
      await nextTurn()
    },
  }
}

test('a pointer and a shortcut share one note until the last input lifts', async () => {
  const piano = instrument()
  piano.down()
  piano.press()
  await piano.load()
  piano.up()
  assert.deepEqual(piano.audio, ['start'])
  assert.ok(piano.lit.has('lit'))
  assert.deepEqual(piano.ripples, ['translate(190px,385px) scale(.1)'])
  piano.release()
  assert.deepEqual(piano.audio, ['start', 'stop'])
  assert.equal(piano.lit.size, 0)
})

test('cancelling a strike during decoding leaves no late sound or highlight', async () => {
  const piano = instrument()
  piano.down()
  piano.cancel()
  await piano.load()
  assert.deepEqual(piano.audio, [])
  assert.equal(piano.lit.size, 0)
})

test('a brief intentional tap still plays its attack after decoding', async () => {
  const piano = instrument()
  piano.down()
  piano.up()
  await piano.load()
  assert.deepEqual(piano.audio, ['start', 'stop'])
  assert.equal(piano.lit.size, 0)
})

test('a released tap does not start when decoding finishes too late', async () => {
  const piano = instrument()
  piano.down()
  piano.up()
  await piano.load(351)
  assert.deepEqual(piano.audio, [])
  assert.equal(piano.lit.size, 0)
})
