// Midnight Counterpoint. The server renders the instrument, including its
// static fallback. Fetch the recordings only on the first musical gesture.
;(() => {
  'use strict'
  const keyboard = document.querySelector('#keyboard')
  if (!keyboard) return
  const sound = document.querySelector('[data-nc-sound]')
  const shortcuts = document.querySelector('#shortcuts')
  const guide = document.querySelector('#guide')
  const phrase = document.querySelector('#phrase')
  const help = document.querySelector('#key-help')
  const error = document.querySelector('#audio-error')

  function preference(name, value) {
    try {
      if (value !== undefined) localStorage.setItem(name, value ? 'on' : 'off')
      return localStorage.getItem(name) !== 'off'
    } catch {
      return true
    }
  }
  let audible = preference('nocturne-sound')
  shortcuts.checked = preference('nocturne-shortcuts')
  shortcuts.onchange = () => preference('nocturne-shortcuts', shortcuts.checked)

  // Alexander Holm, Salamander Grand Piano. See /static/piano/credits.txt for the audio license.
  // Each recording covers up to three semitones on either side of its own pitch.
  const piano = (() => {
    // Name, loop start in seconds, length in 44.1 kHz frames, and sustain gain.
    // Loop A4 earlier because its stereo channels nearly cancel in mono after 1s.
    const samples = [
      ['A2', 1, 15687, 1],
      ['Ds3', 1, 12494, 1],
      ['A3', 1, 12421, 1.25],
      ['Ds4', 1, 14028, 1.5],
      ['A4', 0.5, 12420, 1],
      ['Ds5', 1, 12382, 2.25],
    ].map(([name, loopStart, frames, gain], i) => ({
      url: '/static/piano/' + name + '.mp3',
      pitch: 45 + i * 6,
      loopStart,
      loopLength: frames / 44100,
      gain,
    }))
    let context
    const voices = new Set()

    function wake() {
      if (!audible) return
      if (!window.AudioContext) {
        error.hidden = false
        return
      }
      if (!context) {
        try {
          context = new AudioContext()
        } catch {
          error.hidden = false
          return
        }
      }
      if (context.state !== 'running')
        context.resume().catch(() => {
          error.hidden = false
        })
      for (const sample of samples) {
        sample.buffer ??= fetch(sample.url)
          .then((response) => response.arrayBuffer())
          .then((bytes) => context.decodeAudioData(bytes))
          .catch(() => {
            sample.buffer = null
            return null
          })
      }
    }
    // Crossfade the tail into the quarter-second before the loop. The hammer
    // strike only plays once. Timed notes still use the unmodified recording.
    function sustainBuffer(buffer, { loopStart, loopLength, gain }) {
      const rate = buffer.sampleRate
      const start = Math.round(loopStart * rate)
      const end = start + Math.round(loopLength * rate)
      const fade = Math.round(rate / 4)
      const result = context.createBuffer(buffer.numberOfChannels, end, rate)
      for (let c = 0; c < buffer.numberOfChannels; c++) {
        const data = result.getChannelData(c)
        data.set(buffer.getChannelData(c).subarray(0, end))
        for (let i = 0; i < fade; i++) {
          const mix = i / fade
          data[end - fade + i] = data[end - fade + i] * (1 - mix) + data[start - fade + i] * mix
        }
        // Ease in the gain after the strike, reaching full level at the loop.
        for (let i = Math.ceil(rate * 0.1); i < end; i++) {
          const progress = Math.min(1, (i / rate - 0.1) / (loopStart - 0.1))
          data[i] *= 1 + (gain - 1) * progress
        }
      }
      return result
    }
    function play(pitch, volume = 0.7, duration = 1.5) {
      if (!audible) return () => {}
      wake()
      if (!context) return () => {}
      const s = samples[Math.max(0, Math.min(samples.length - 1, Math.round((pitch - 45) / 6)))]
      const speed = 2 ** ((pitch - s.pitch) / 12)
      const held = duration === Infinity
      const voice = {}
      voices.add(voice)
      const finish = () => voices.delete(voice)

      const requested = performance.now()
      s.buffer.then((buffer) => {
        if (!voices.has(voice)) return
        if (!buffer) {
          error.hidden = false
          finish()
          return
        }
        // Skip stale taps and melody notes when a slow connection finishes loading.
        if ((!held || voice.released) && performance.now() - requested > 350) return finish()
        error.hidden = true
        if (held) s.sustain ??= sustainBuffer(buffer, s)
        voice.release = playBuffer(
          held ? s.sustain : buffer,
          speed,
          volume,
          duration,
          finish,
          s.loopStart,
        )
        if (voice.released) voice.release()
      })
      return (cancelled) => {
        // A short tap still gets its attack. A cancelled gesture never should.
        if (cancelled && !voice.release) return finish()
        voice.released = true
        voice.release?.()
      }
    }
    function playBuffer(buffer, speed, volume, duration, finish, loopStart) {
      const source = context.createBufferSource()
      source.buffer = buffer
      source.playbackRate.value = speed
      const env = context.createGain()
      const t = context.currentTime
      env.gain.setValueAtTime(volume, t)
      if (duration === Infinity) {
        source.loop = true
        source.loopStart = loopStart
        source.loopEnd = buffer.duration
      } else {
        env.gain.setTargetAtTime(0, t + duration, 0.23)
      }
      source.connect(env).connect(context.destination)
      source.onended = finish
      source.start(t)
      if (!source.loop) source.stop(t + duration + 1.5)
      return () => {
        const release = Math.max(context.currentTime, t + 0.07)
        const decay = source.loop ? 0.085 : 0.025
        env.gain.setTargetAtTime(0, release, decay)
        source.stop(release + decay * 7)
      }
    }
    function silence() {
      for (const v of voices) v.release?.()
      voices.clear()
    }
    return { play, hold: (pitch) => play(pitch, 0.7, Infinity), silence }
  })()

  // Each step of the sketch lasts half a second. Arrays are chords.
  const melody = [
    [48, 64],
    55,
    60,
    67,
    71,
    67,
    62,
    60,
    [45, 64],
    52,
    59,
    60,
    67,
    null,
    64,
    62,
    [41, 60],
    48,
    57,
    64,
    67,
    64,
    60,
    57,
    [43, 59],
    50,
    57,
    62,
    [48, 55, 60, 64],
    null,
    null,
    null,
  ]
  const keys = Array.from(keyboard.querySelectorAll('[data-note]')).sort(
    (a, b) => a.dataset.note - b.dataset.note,
  )
  const byLetter = new Map()
  const names = [
    'C',
    'C sharp',
    'D',
    'D sharp',
    'E',
    'F',
    'F sharp',
    'G',
    'G sharp',
    'A',
    'A sharp',
    'B',
  ]
  const middle = 12
  let current = keys[middle]
  keyboard.setAttribute('role', 'group')
  keyboard.setAttribute('aria-label', 'Two-octave piano')
  keyboard.setAttribute('aria-describedby', 'instructions')
  keys.forEach((key, n) => {
    const letter = key.textContent.trim().toLowerCase()
    byLetter.set(letter, key)
    key.setAttribute('role', 'button')
    key.setAttribute('tabindex', key === current ? '0' : '-1')
    key.setAttribute(
      'aria-label',
      names[n % 12] + (3 + Math.floor(n / 12)) + ', ' + letter.toUpperCase() + ' key',
    )
  })

  // All ripple positions use the same coordinates as the illustration.
  const still = matchMedia('(prefers-reduced-motion: reduce)')
  const echoLayer = document.querySelector('#echo')
  function echo(key) {
    if (still.matches || !echoLayer.animate) return
    const { e: x, f: y } = key.parentNode.transform.baseVal.getItem(0).matrix
    const sharp = key.classList.contains('sharp')
    const cx = x + (sharp ? 164 : 171)
    const cy = Math.max(337 + 18 * Math.cos(Number(key.dataset.note)), y + 205)
    const group = document.createElementNS(keyboard.namespaceURI, 'g')
    for (const [rx, ry] of [
      [76, 9],
      [51, 5.8],
    ]) {
      const ring = document.createElementNS(keyboard.namespaceURI, 'ellipse')
      ring.setAttribute('rx', rx)
      ring.setAttribute('ry', ry)
      group.append(ring)
    }
    echoLayer.append(group)
    const animation = group.animate(
      [
        { transform: 'translate(' + cx + 'px,' + cy + 'px) scale(.1)', opacity: 0 },
        { opacity: 0.85, offset: 0.12 },
        { transform: 'translate(' + cx + 'px,' + cy + 'px) scale(1.45)', opacity: 0 },
      ],
      { duration: 1400, easing: 'ease-out' },
    )
    animation.onfinish = () => group.remove()
  }
  function light(key) {
    key.classList.add('lit')
    echo(key)
  }
  function flash(key) {
    if (!key || key.releaseNote) return
    clearTimeout(key.flash)
    light(key)
    key.flash = setTimeout(() => key.classList.remove('lit'), 320)
  }

  let timer
  function stop() {
    clearTimeout(timer)
    timer = undefined
    phrase.classList.remove('playing')
    phrase.querySelector('span').textContent = 'Play a melody'
    releaseAll()
    piano.silence()
    for (const key of keys) {
      clearTimeout(key.flash)
      key.classList.remove('lit')
    }
  }
  function step(index) {
    if (index >= melody.length) return stop()
    const chord = melody[index]
    if (chord)
      for (const pitch of [chord].flat()) {
        piano.play(pitch, pitch < 57 ? 0.39 : 0.61, 1.55)
        flash(keys[pitch - 48])
      }
    timer = setTimeout(() => step(index + 1), 500)
  }
  phrase.onclick = () => {
    const playing = timer !== undefined
    stop()
    if (playing) return
    phrase.classList.add('playing')
    phrase.querySelector('span').textContent = 'Stop melody'
    step(0)
  }
  function showSound() {
    sound.setAttribute('aria-pressed', String(audible))
    sound.title = audible ? 'Mute piano' : 'Unmute piano'
  }
  sound.onclick = () => {
    stop()
    audible = !audible
    preference('nocturne-sound', audible)
    showSound()
  }
  showSound()
  guide.onclick = () => {
    help.hidden = !help.hidden
    guide.setAttribute('aria-expanded', String(!help.hidden))
    keyboard.classList.toggle('show-keys', !help.hidden)
  }
  // A physical key and a pointer can hold the same note at the same time.
  // Release its voice only when the last input lifts.
  const held = new Map()
  function release(input, cancelled = false) {
    const key = held.get(input)
    if (!key) return
    held.delete(input)
    if ([...held.values()].includes(key)) return
    key.releaseNote(cancelled)
    delete key.releaseNote
    key.classList.remove('lit')
  }
  function releaseAll() {
    for (const input of held.keys()) release(input, true)
  }
  function press(input, key) {
    if (held.get(input) === key) return
    release(input)
    if (!key) return
    if (timer !== undefined) stop()
    held.set(input, key)
    if (key.releaseNote) return
    clearTimeout(key.flash)
    key.releaseNote = piano.hold(48 + Number(key.dataset.note))
    light(key)
  }
  function touchKey(e) {
    const key = document.elementFromPoint(e.clientX, e.clientY)?.closest('[data-note]')
    press(e.pointerId, key)
  }
  keyboard.onpointerdown = (e) => {
    if (e.button !== 0 || !e.target.closest('[data-note]')) return
    // A mouse strike should not leave a focus ring when the player starts typing.
    e.preventDefault()
    keyboard.setPointerCapture(e.pointerId)
    touchKey(e)
  }
  keyboard.onpointermove = (e) => {
    if (!(e.buttons & 1)) return release(e.pointerId)
    if (keyboard.hasPointerCapture(e.pointerId)) touchKey(e)
  }
  for (const event of ['pointerup', 'pointercancel', 'lostpointercapture']) {
    keyboard.addEventListener(event, (e) => release(e.pointerId, event !== 'pointerup'))
  }
  keyboard.onclick = (e) => {
    // Assistive technology can activate a key without a corresponding keyup.
    const key = e.target.closest('[data-note]')
    if (e.detail !== 0 || !key || key.releaseNote) return
    if (timer !== undefined) stop()
    piano.play(48 + Number(key.dataset.note))
    flash(key)
  }

  document.addEventListener('keydown', (e) => {
    if (
      e.metaKey ||
      e.ctrlKey ||
      e.altKey ||
      e.isComposing ||
      e.target.isContentEditable ||
      e.target.closest('input, select, textarea, dialog, [role="textbox"]') ||
      document.querySelector('dialog[open], .nav-menu[open]')
    )
      return
    const id = e.code || e.key.toLowerCase()
    if (e.target === current) {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault()
        if (!e.repeat) press(id, current)
        return
      }
      const index = Number(current.dataset.note)
      const destination = { ArrowLeft: index - 1, ArrowRight: index + 1, Home: 0, End: keys.length - 1 }[
        e.key
      ]
      if (typeof destination === 'number') {
        e.preventDefault()
        current.setAttribute('tabindex', '-1')
        current = keys[Math.max(0, Math.min(destination, keys.length - 1))]
        current.setAttribute('tabindex', '0')
        current.focus()
        return
      }
    }
    if (e.repeat || !shortcuts.checked) return
    const key = byLetter.get(e.key.toLowerCase())
    if (key) press(id, key)
  })
  document.addEventListener('keyup', (e) => release(e.code || e.key.toLowerCase()))
  window.addEventListener('blur', stop)
  window.addEventListener('pagehide', stop)
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) stop()
  })
  document.querySelector('.nc-controls').hidden = false
})()
