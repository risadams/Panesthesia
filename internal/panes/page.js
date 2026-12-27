// Runs in every page a pane opens, and in its frames, in a world of its own: it shares the page's
// elements and events, and the page can see neither it nor `report`.
(() => {
  // While a page is tried without scripts, the browser's timers stand still here too. Its frames don't.
  let timeless = false
  function setTimeout(work, after = 0) {
    if (!timeless) return globalThis.setTimeout(work, after)
    const from = performance.now()
    const wait = () => (performance.now() - from < after ? requestAnimationFrame(wait) : work())
    requestAnimationFrame(wait)
  }

  // What is copied goes to the browser's own clipboard, which nothing else can read. This tells
  // the app what it was. Events the page made up are ignored, so a page can only copy when a
  // browser would let it.
  for (const kind of ['copy', 'cut']) {
    addEventListener(kind, (event) => {
      if (!event.isTrusted) return
      const text = event.defaultPrevented ? event.clipboardData.getData('text/plain') : String(getSelection())
      if (text) report(JSON.stringify({ copied: text }))
    })
  }

  // Finding the same element in another pane (docs/adr/0004-sync-by-element.md).
  //
  // An element is described by its look: its tag, the attributes that name it, and its text.
  // Often several look the same, as every "Buy" in a list does. So it is also described by where
  // it is: which of the lookalikes it is inside something that has no lookalike. The other pane
  // has to agree on how many there are. If it doesn't, there is no telling which is meant.
  //
  // Doing nothing is a small fault, and pressing the wrong thing is a large one. So every doubt
  // here ends in no match.

  const NAMING = ['id', 'name', 'type', 'role', 'aria-label', 'alt', 'title', 'placeholder', 'href', 'for']
  const ACTING = 'a[href], button, input, select, textarea, label, summary, option, [role], [tabindex], [onclick], [contenteditable]'

  // The parts of a page. What they hold often moves from one to another by width, so their text
  // says little, and a page seldom has two of a kind.
  const LANDMARKS = ['html', 'body', 'main', 'header', 'footer', 'nav', 'aside']

  const acting = (element) => element.closest(ACTING)

  function hash(text) {
    let sum = 0
    for (let i = 0; i < text.length; i++) sum = (Math.imul(sum, 31) + text.charCodeAt(i)) | 0
    return `${text.length}:${sum}`
  }

  // The looks worked out so far. Reading the text of every element is most of the work on a large
  // page, and the same ones are asked about again and again. The page can change between two
  // calls from the app, but not during one, so each call starts afresh.
  let known = [new Map(), new Map()]
  const afresh = (work) => (...given) => {
    known = [new Map(), new Map()]
    try {
      return work(...given)
    } finally {
      known = [new Map(), new Map()]
    }
  }

  /** What an element looks like. `loose` leaves out what differs between two loads of a page. */
  function look(element, loose = false) {
    const before = known[Number(loose)]
    let looks = before.get(element)
    if (looks === undefined) before.set(element, (looks = lookAt(element, loose)))
    return looks
  }

  function lookAt(element, loose) {
    const parts = [element.localName]
    for (const name of NAMING) {
      if (loose && name === 'id') continue
      const value = element.getAttribute(name)
      if (value) parts.push(`${name}=${value}`)
    }
    // What tells one radio button from the next.
    if (element.localName === 'input' && ['radio', 'checkbox', 'submit', 'button'].includes(element.type)) parts.push(`value=${element.value}`)
    // What has been typed isn't part of what it is. A label stands in for the text, as it does for
    // a screen reader.
    if (!element.isContentEditable && !element.hasAttribute('aria-label')) {
      let text = element.textContent.replace(/\s+/g, ' ').trim()
      if (loose) text = text.replace(/\d+/g, '0')
      if (text) parts.push(hash(text))
    }
    return parts.join('\n')
  }

  const alike = (element, tag, looks, loose) => [...element.querySelectorAll(CSS.escape(tag))].filter((other) => look(other, loose) === looks)

  /** Describes one element of a document or a shadow root. */
  function describeIn(root, element) {
    const tag = element.localName
    const looks = look(element)
    const looser = look(element, true)
    const places = []
    for (let around = element.parentElement; around && around !== document.body && places.length < 3; around = around.parentElement) {
      const own = look(around)
      if (own === around.localName || alike(root, around.localName, own).length !== 1) continue
      const all = alike(around, tag, looks)
      places.push({ tag: around.localName, looks: own, index: all.indexOf(element), count: all.length })
    }
    const all = alike(root, tag, looks)
    const link = element.closest('a[href]')
    return {
      tag, looks, places, looser,
      index: all.indexOf(element), count: all.length,
      loosely: alike(root, tag, looser, true).length,
      landmark: LANDMARKS.includes(tag) && root.querySelectorAll(tag).length === 1,
      goes: link && !link.getAttribute('href').startsWith('#') ? link.getAttribute('href') : '',
    }
  }

  const shown = (element) => element.checkVisibility({ visibilityProperty: true }) && element.getClientRects().length > 0

  function findIn(root, wanted) {
    const all = alike(root, wanted.tag, wanted.looks)
    const only = all.length === 1 && wanted.count === 1 ? all[0] : undefined
    let found
    for (const place of wanted.places) {
      const around = alike(root, place.tag, place.looks)
      if (around.length !== 1) continue
      const inside = alike(around[0], wanted.tag, wanted.looks)
      // It should be here. If it isn't, it has moved, and only one without lookalikes can be
      // recognised somewhere else.
      found = inside.length === place.count ? inside[place.index] : only
      if (!found) return undefined
      break
    }
    if (!found && all.length === wanted.count) found = all[wanted.index]
    if (!found && all.length === 0 && wanted.loosely === 1) {
      const loose = alike(root, wanted.tag, wanted.looser, true)
      if (loose.length === 1) found = loose[0]
    }
    if (!found && wanted.landmark) {
      const same = root.querySelectorAll(wanted.tag)
      if (same.length === 1) found = same[0]
    }
    // Pages often have a link twice, and show one or the other by width. Both go to one place.
    if (found && !shown(found) && wanted.goes) {
      const others = all.filter((other) => shown(other) && other.closest('a[href]')?.getAttribute('href') === wanted.goes)
      if (others.length === 1) found = others[0]
    }
    return found
  }

  /** The document in a frame, if this page may see into it. */
  function inside(frame) {
    try {
      return frame.contentDocument
    } catch {
      return null
    }
  }

  /** The element at a point, however deep, and the documents and shadow roots it is found through. */
  function through(x, y) {
    let root = document
    const roots = []
    for (;;) {
      const element = root.elementFromPoint(x, y)
      if (!element) return undefined
      const last = roots.at(-1)
      if (last?.element === element) return { roots, x, y }
      roots.push({ root, element })
      if (element.shadowRoot) {
        root = element.shadowRoot
      } else if (element.localName === 'iframe' || element.localName === 'frame') {
        const next = inside(element)
        if (!next) return undefined // Another site's. What is in it can't be known.
        const box = element.getBoundingClientRect()
        x -= box.left + element.clientLeft
        y -= box.top + element.clientTop
        root = next
      } else {
        return { roots, x, y }
      }
    }
  }

  // On a phone, a page with something too wide in it is larger than what is in sight, which moves
  // about over it. The page counts points from its own corner. The app, and the browser's input,
  // count them from the corner of what is in sight. They are the same in any other page.
  const sight = visualViewport

  /** Describes what is at a point, so that another pane can find its own. */
  function describe(x, y) {
    const hit = through(x + sight.offsetLeft, y + sight.offsetTop)
    return hit ? describeHit(hit) : null
  }

  function describeHit(hit) {
    const steps = hit.roots.map(({ root, element }) => describeIn(root, element))
    const { root, element } = hit.roots.at(-1)
    const box = element.getBoundingClientRect()
    const right = hit.x - box.left
    const below = hit.y - box.top
    const result = { steps, across: right / box.width, down: below / box.height, right, below }
    // An icon in a button may be drawn another way at another width. The button is what counts.
    const acts = acting(element)
    if (acts && acts !== element && root.contains(acts)) result.acts = describeIn(root, acts)
    return result
  }

  /** Finds the element described, and where its document's corner is in the page. */
  function locate(wanted, reach) {
    let root = document
    let left = 0
    let top = 0
    for (const [at, step] of wanted.steps.entries()) {
      const last = at === wanted.steps.length - 1
      let element = findIn(root, step)
      if (last && !(element && shown(element)) && wanted.acts) element = findIn(root, wanted.acts) ?? element
      if (!element) return { problem: 'missing' }
      if (!shown(element)) return { problem: 'hidden' }
      if (last) return { element, left, top }
      if (element.shadowRoot) {
        root = element.shadowRoot
      } else {
        const next = inside(element)
        if (!next) return { problem: 'missing' }
        if (reach) element.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'instant' })
        const box = element.getBoundingClientRect()
        left += box.left + element.clientLeft
        top += box.top + element.clientTop
        root = next
      }
    }
    return { problem: 'missing' }
  }

  // A browser takes a finger to mean the nearest thing that can be pressed, up to this far away.
  const NEAR = 11

  /** Whether a finger here would be taken to mean something else than the element. */
  function crowded(element, acts, x, y) {
    if (acts || !matchMedia('(pointer: coarse)').matches) return false
    const near = NEAR / sight.scale
    for (const far of [near / 2, near]) {
      for (let turn = 0; turn < 8; turn++) {
        const hit = through(x + far * Math.cos((turn * Math.PI) / 4), y + far * Math.sin((turn * Math.PI) / 4))
        if (hit && acting(hit.roots.at(-1).element)) return true
      }
    }
    return false
  }

  // What was last pressed here, for a pane that follows.
  let pressedOn

  /**
   * Finds what was described, and a point where `what` ("move", "press" or "release") would land
   * on it. Otherwise `problem` says why there is none: "missing", "hidden", "away" (out of sight)
   * "covered", or
   * "crowded" (too near something else for a finger). A press brings it into sight, and so does letting go of the same thing.
   */
  function find(wanted, what) {
    const { element, left, top, problem } = locate(wanted, what === 'press')
    if (what === 'press') pressedOn = element
    if (problem) return { problem }
    return land(element, left, top, wanted, what)
  }

  /** The same for an element that is found already. `left` and `top` are where its document's corner is. */
  function land(element, left, top, wanted, what) {
    const same = element === pressedOn
    const reach = what === 'press' || (what === 'release' && same)
    // The same place in it first, as for a slider. Then others, because a line of text that wraps
    // leaves some of its box empty.
    const points = [[wanted.across, wanted.down], [0.5, 0.5], [0.1, 0.5], [0.5, 0.1], [0.9, 0.9], [0.02, 0.1]]
    const acts = acting(element)
    // A landmark holds much that isn't it, so only its own bare ground will do.
    const bare = wanted.steps?.at(-1).landmark
    const aim = () => {
      let sighted = false
      let tight = false
      for (const box of [element.getBoundingClientRect(), ...element.getClientRects()]) {
        const spots = points.map(([across, down]) => [box.width * across, box.height * down])
        spots.splice(1, 0, [wanted.right, wanted.below])
        for (const [right, below] of spots) {
          if (right > box.width || below > box.height) continue
          const x = left + box.left + right
          const y = top + box.top + below
          const [across, down] = [x - sight.offsetLeft, y - sight.offsetTop]
          if (across < 0 || down < 0 || across >= sight.width || down >= sight.height) continue
          sighted = true
          const hit = through(x, y)?.roots.at(-1).element
          if (hit !== element && (bare || !hit || !element.contains(hit) || acting(hit) !== acts)) continue
          if (what !== 'press' || !crowded(element, acts, x, y)) return { x: across, y: down }
          tight = true
        }
      }
      return { problem: tight ? 'crowded' : sighted ? 'covered' : 'away' }
    }
    const pulled = drags(element)
    let answer = aim()
    if (answer.problem && reach) {
      element.scrollIntoView({ block: 'center', inline: 'nearest', behavior: 'instant' })
      answer = aim()
    }
    return { ...answer, same, drags: pulled }
  }

  /** Whether an element is there to be dragged. A page that wants a finger's drag has to say so. */
  function drags(element) {
    if (element.localName === 'input' && element.type === 'range') return true
    for (let around = element; around; around = around.parentElement) {
      if (!['auto', 'manipulation'].includes(getComputedStyle(around).touchAction)) return true
    }
    return false
  }

  // Every touch ends in one of two ways. The page hears that it was lifted, or that the browser
  // took it away, which it does once it is scrolling. This promises whether it scrolled.
  let taken = Promise.resolve(false)
  let end = () => {}
  const LATE = 100
  // What a finger was taken to mean, if that isn't what was under it. It is described before the
  // page hears of it and can change.
  let meant = null
  const mean = afresh((event) => {
    const { target, clientX: x, clientY: y } = event
    if (target.getRootNode() !== document || document.elementFromPoint(x, y) === target) return null
    const box = target.getBoundingClientRect()
    return describeHit({ roots: [{ root: document, element: target }], x: box.left + box.width / 2, y: box.top + box.height / 2 })
  })
  addEventListener(
    'pointerdown',
    (event) => {
      taken = new Promise((done) => (end = done))
      meant = event.isTrusted && event.pointerType === 'touch' && window === top ? mean(event) : null
    },
    { capture: true, passive: true },
  )
  addEventListener(
    'pointerup',
    () => {
      // A finger that was quicker than the page is lifted first, and scrolls a frame later.
      const ended = end
      const scrolls = () => ended(true)
      addEventListener('scroll', scrolls, { capture: true, passive: true })
      setTimeout(() => {
        removeEventListener('scroll', scrolls, { capture: true })
        ended(false)
      }, LATE)
    },
    { capture: true, passive: true },
  )
  addEventListener('pointercancel', () => end(true), { capture: true, passive: true })

  /** The element that has focus, however deep, and what it is found through. */
  function focused() {
    let root = document
    const roots = []
    for (;;) {
      const element = root.activeElement
      if (!element) return roots
      roots.push({ root, element })
      if (element.shadowRoot?.activeElement) {
        root = element.shadowRoot
      } else if (element.localName === 'iframe' || element.localName === 'frame') {
        root = inside(element)
        if (!root) return undefined
      } else {
        return roots
      }
    }
  }

  // Typing asks about the same element for every letter, so what it was is remembered: in the
  // pane that is typed in, and in those that follow.
  let typedIn
  let following

  /** Describes what has focus, or says "same" if that hasn't changed and `anew` isn't set. */
  function describeFocus(anew) {
    const roots = focused()
    const element = roots?.at(-1)?.element
    if (!element) return null
    if (element === typedIn && !anew) return 'same'
    typedIn = element
    return { steps: roots.map(({ root, element }) => describeIn(root, element)) }
  }

  /**
   * Gives focus to what was described, unless it has it. `same` says that it is what was described
   * the last time, which saves looking for it again if it is still here.
   */
  function focus(wanted, same) {
    if (!same || !following?.isConnected) {
      const { element, problem } = locate(wanted, false)
      following = element
      if (problem) return { problem }
    }
    if (!shown(following)) return { problem: 'hidden' }
    const has = () => focused()?.at(-1)?.element
    if (has() !== following) {
      // The body has focus when nothing else does.
      if (following.localName === 'body') has()?.blur()
      else following.focus()
    }
    return has() === following ? {} : { problem: 'missing' }
  }

  // Scrolling. The pane that is scrolled says what is at its near edge, and the others put the same
  // thing there. How far each one scrolls is its own affair.

  const AXES = [
    { from: 'top', size: 'height', length: 'clientHeight', whole: 'scrollHeight', at: 'scrollTop', border: 'clientTop', offset: 'offsetTop', page: 'pageTop' },
    { from: 'left', size: 'width', length: 'clientWidth', whole: 'scrollWidth', at: 'scrollLeft', border: 'clientLeft', offset: 'offsetLeft', page: 'pageLeft' },
  ]

  /** Where what a scroller shows begins, how much there is of it, and how far it is scrolled. */
  function view(scroller, axis) {
    const whole = scroller[axis.whole]
    if (scroller === document.scrollingElement) {
      const length = sight[axis.size]
      return { start: sight[axis.offset], length, most: whole - length, at: sight[axis.page] }
    }
    const length = scroller[axis.length]
    return { start: scroller.getBoundingClientRect()[axis.from] + scroller[axis.border], length, most: whole - length, at: scroller[axis.at] }
  }

  const position = (scroller) => AXES.map((axis) => view(scroller, axis).at)

  /** Whether an element stays where it is while the scroller scrolls, as a sticky header does. */
  function stays(element, scroller, known) {
    const passed = []
    let answer = false
    for (let around = element; around && around !== scroller; around = around.parentElement) {
      if (known.has(around)) {
        answer = known.get(around)
        break
      }
      passed.push(around)
      if (['fixed', 'sticky'].includes(getComputedStyle(around).position)) {
        answer = true
        break
      }
    }
    for (const one of passed) known.set(one, answer)
    return answer
  }

  /** Whether two elements are in the same row of like things, such as cards. */
  function inRow(one, other, axis) {
    if (!one || !other || one === other) return false
    let around = one
    while (around.parentElement && !around.parentElement.contains(other)) around = around.parentElement
    const [a, b] = [around, [...(around.parentElement?.children ?? [])].find((child) => child.contains(other))]
    if (!b || a === b || a.localName !== b.localName) return false
    const [first, second] = [a.getBoundingClientRect(), b.getBoundingClientRect()]
    const [cross] = AXES.filter((each) => each !== axis)
    return Math.abs(first[axis.from] - second[axis.from]) < 2 && Math.abs(first[cross.size] - second[cross.size]) < 2
  }

  /** Looks at what a scroller shows, so far in from its near edge. Null is what stays put. */
  function looker(scroller, axis) {
    const { start } = view(scroller, axis)
    const cross = view(scroller, AXES[axis === AXES[0] ? 1 : 0])
    const known = new Map()
    return (inward) =>
      [0.5, 0.2, 0.8].map((share) => {
        const along = start + inward
        const across = cross.start + cross.length * share
        const element = axis.from === 'top' ? document.elementFromPoint(across, along) : document.elementFromPoint(along, across)
        return element && scroller.contains(element) && !stays(element, scroller, known) ? element : null
      })
  }

  /** How much of a scroller's near edge is covered by what stays put, such as a sticky header. */
  function cover(look, length) {
    const open = (inward) => look(inward).some(Boolean)
    if (open(1)) return 0
    let inward = 1
    while (inward < length / 2 && !open(inward)) inward += 8
    if (inward >= length / 2) return 0
    while (open(inward - 1)) inward--
    return inward
  }

  /**
   * The elements nearest a scroller's near edge, or a header that covers it, and how far beyond
   * it each was met. What only surrounds others comes last, because its place says little.
   */
  function atEdge(scroller, axis) {
    const { length } = view(scroller, axis)
    const look = looker(scroller, axis)
    const covered = cover(look, length)
    const exact = []
    const around = []
    for (let beyond = 1; covered + beyond < length * 0.75 && exact.length < 3; beyond += beyond < 100 ? 8 : 24) {
      const [middle, first, last] = look(covered + beyond)
      // What is in the middle is the likeliest to be what the page is about. But a row that is
      // one below another at another width starts with its first.
      for (const element of inRow(middle, first, axis) ? [first, middle, last] : [middle, first, last]) {
        if (!element || element === scroller || [...exact, ...around].some((one) => one.element === element)) continue
        const large = element.childElementCount > 0 && element.getBoundingClientRect()[axis.size] > length / 2
        ;(large ? around : exact).push({ element, beyond })
      }
    }
    return { covered, met: [...exact, ...around].slice(0, 4) }
  }

  // Describing takes a while on a large page, and a scroll asks about the same few elements for
  // every picture.
  let described = new Map()
  let describedAt = 0
  function describeOnce(element) {
    if (performance.now() - describedAt > 2000) {
      described = new Map()
      describedAt = performance.now()
    }
    let description = described.get(element)
    if (!description) described.set(element, (description = describeIn(document, element)))
    return description
  }

  const numbers = new WeakMap()
  let count = 0
  function number(scroller) {
    if (scroller === document.scrollingElement) return 0
    if (!numbers.has(scroller)) numbers.set(scroller, ++count)
    return numbers.get(scroller)
  }

  /** Describes how far a scroller is scrolled, in terms of what it shows. */
  function place(scroller) {
    const axes = AXES.map((axis) => {
      const { start, most, at: signed } = view(scroller, axis)
      const at = Math.abs(signed)
      if (most < 1) return null
      const result = { share: at / most, end: at < 1 ? 'near' : at > most - 1 ? 'far' : '', anchors: [] }
      if (result.end) return result
      const { covered, met } = atEdge(scroller, axis)
      result.anchors = met.map(({ element, beyond }) => {
        const box = element.getBoundingClientRect()
        return { step: describeOnce(element), beyond, through: (start + covered + beyond - box[axis.from]) / box[axis.size] }
      })
      return result
    })
    return { scroller: scroller === document.scrollingElement ? null : { steps: [describeOnce(scroller)] }, number: number(scroller), axes }
  }

  // Where this pane was put, by scroller, so that following isn't taken for scrolling.
  const placed = new WeakMap()

  /** Scrolls to the place another pane described. */
  function scrollToPlace(wanted) {
    let scroller = document.scrollingElement
    if (wanted.scroller) {
      const { element, problem } = locate(wanted.scroller, false)
      if (problem) return { problem }
      scroller = element
    }
    aim(scroller, wanted)
    // A header may only have stuck, or come out, once the page had scrolled.
    const to = aim(scroller, wanted)
    placed.set(scroller, position(scroller))
    // On a phone, a page with something too wide in it is larger than what is in sight. A script
    // can't move that over the page, but the app can. It is told what should be in sight.
    const larger = innerHeight - sight.height > 1 && innerWidth - sight.width > 1
    if (scroller !== document.scrollingElement || !larger) return {}
    const [top, left] = AXES.map((axis) => {
      const { most, at } = view(scroller, axis)
      return Math.max(0, Math.min(most, to[axis.from] ?? at))
    })
    return { sight: { x: left, y: top, width: sight.width, height: sight.height } }
  }

  /** Says that what is in sight now is where the app put it. */
  function putHere() {
    placed.set(document.scrollingElement, position(document.scrollingElement))
    return true
  }

  function aim(scroller, wanted) {
    const to = {}
    for (const [i, axis] of AXES.entries()) {
      const goal = wanted.axes[i]
      const { start, most, at } = view(scroller, axis)
      if (!goal || most < 1) continue
      const direction = at < 0 || (axis.from === 'left' && getComputedStyle(scroller).direction === 'rtl') ? -1 : 1
      to[axis.from] = direction * goal.share * most
      if (goal.end) continue
      // A sticky header may be taller here, or not be here at all.
      const edge = start + cover(looker(scroller, axis), view(scroller, axis).length)
      for (const anchor of goal.anchors) {
        const element = findIn(document, anchor.step)
        if (!element || !shown(element) || !scroller.contains(element)) continue
        const box = element.getBoundingClientRect()
        to[axis.from] = at + box[axis.from] + box[axis.size] * anchor.through - edge - anchor.beyond
        break
      }
    }
    scroller.scrollTo({ ...to, behavior: 'instant' })
    return to
  }

  // For a picture of all of it a page goes to its top, and the browser gives it another size for a
  // moment. Its scripts aren't to know.
  let posing
  for (const kind of ['scroll', 'scrollend', 'resize']) {
    addEventListener(kind, (event) => posing && event.stopImmediatePropagation(), true)
  }
  const soon = (work, most) => Promise.race([work, new Promise((done) => setTimeout(done, most))])
  const drawn = () => soon(new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))), 300)

  /** Has the page be ready for a picture of all of it, or be as it was before. */
  async function pose(on) {
    if (!on) {
      if (!posing) return false // Another page has come.
      const { x, y, late } = posing
      for (const image of late) image.loading = 'lazy'
      scrollTo({ left: x, top: y, behavior: 'instant' })
      await drawn()
      posing = undefined
      return true
    }
    // These are only fetched once they come near, and nothing will.
    const late = [...document.querySelectorAll('img[loading="lazy" i]')].filter((image) => !image.complete)
    posing = { x: scrollX, y: scrollY, late }
    const loaded = late.map((image) => new Promise((done) => ['load', 'error'].forEach((kind) => image.addEventListener(kind, done, { once: true }))))
    for (const image of late) image.loading = 'eager'
    await soon(Promise.all(loaded), 5000)
    scrollTo({ left: 0, top: 0, behavior: 'instant' })
    await drawn()
    return true
  }

  if (window === top) {
    const scrolled = new Set()
    const tell = afresh(() => {
      for (const scroller of scrolled) {
        if (scroller.isConnected && String(position(scroller)) !== String(placed.get(scroller))) {
          placed.delete(scroller)
          report(JSON.stringify({ scrolled: place(scroller) }))
        }
      }
      scrolled.clear()
    })
    const note = ({ target }) => {
      if (posing) return
      if (scrolled.size === 0) requestAnimationFrame(tell)
      scrolled.add(target === document || target === sight ? document.scrollingElement : target)
    }
    addEventListener('scroll', note, { capture: true, passive: true })
    sight.addEventListener('scroll', note, { passive: true })
  }

  // What the browser opens outside the page is in no picture of it: the options of a drop-down, a
  // calendar, the colours, suggestions and tooltips. So the app is told what they hold, shows its
  // own, and says what was chosen.

  const OPENED = 'select:open, input:open'
  const MANY = 5000

  /** What an element is found through, from the page down. */
  function rootsOf(element) {
    const roots = []
    for (let at = element; at; ) {
      const root = at.getRootNode()
      roots.unshift({ root, element: at })
      at = root === document ? null : (root.host ?? root.defaultView?.frameElement)
    }
    return roots
  }

  /** Where an element is in the pane. */
  function boxOf(element) {
    const box = element.getBoundingClientRect()
    let [x, y] = [box.left - sight.offsetLeft, box.top - sight.offsetTop]
    for (const { element: around } of rootsOf(element).slice(0, -1)) {
      if (around.shadowRoot) continue
      const outer = around.getBoundingClientRect()
      x += outer.left + around.clientLeft
      y += outer.top + around.clientTop
    }
    return { x: x * sight.scale, y: y * sight.scale, width: box.width * sight.scale, height: box.height * sight.scale }
  }

  // Focus goes to and fro to close what is open, and the page isn't to know.
  let hushed = false
  for (const kind of ['focus', 'blur', 'focusin', 'focusout']) {
    addEventListener(kind, (event) => hushed && event.stopImmediatePropagation(), true)
  }

  // A phone's keyboard comes up for a field that takes text, once someone has pressed it.
  const WORDLESS = /^(checkbox|radio|button|submit|reset|image|hidden|file)$/
  const PICKED = /^(date|time|datetime-local|month|week|color|range)$/
  const takesText = (element) =>
    element.isContentEditable || element.localName === 'textarea' || (element.localName === 'input' && !WORDLESS.test(element.type) && !PICKED.test(element.type))
  const wantsKeyboard = (element) => element instanceof Element && takesText(element) && !element.readOnly && element.inputMode !== 'none'
  let typing = false
  function typed(event) {
    if (hushed || !event.isTrusted) return
    const element = event.composedPath()[0]
    if (event.type === 'focusin' && wantsKeyboard(element) && navigator.userActivation.isActive) {
      typing = true
      report(JSON.stringify({ typing }))
      return
    }
    // One field may be left for the next, and the keyboard stays for that.
    setTimeout(() => {
      if (!typing || wantsKeyboard(focused().at(-1)?.element)) return
      typing = false
      report(JSON.stringify({ typing }))
    }, 60)
  }
  addEventListener('focusin', typed, true)
  addEventListener('focusout', typed, true)

  /** Says whether the page wants to be made less high for a keyboard, rather than be covered. */
  function wantsRoom() {
    return /interactive-widget\s*=\s*resizes-content/.test(document.querySelector('meta[name=viewport]')?.content ?? '')
  }

  /** Brings the field that is typed in out from under the keyboard, as far as the page scrolls. */
  function uncover(covered) {
    const element = focused().at(-1)?.element
    if (!element) return false
    element.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'instant' })
    const under = element.getBoundingClientRect().bottom + 12 - (innerHeight - covered)
    if (under > 0) scrollBy({ top: under, behavior: 'instant' })
    return under > 0
  }

  function leave() {
    const element = focused().at(-1)?.element
    element?.blur()
    return Boolean(element)
  }

  function close(element) {
    const before = focused()?.at(-1)?.element
    hushed = true
    try {
      element.focus({ preventScroll: true })
      element.blur()
      before?.focus({ preventScroll: true })
    } finally {
      hushed = false
    }
  }

  // What the app was last asked to show something for.
  let asked

  function ask(element, kind, holds) {
    asked = element
    report(JSON.stringify({ asked: { kind, value: element.value, ...boxOf(element), ...holds } }))
  }

  // Nothing on a page closes a colour picker, so it stays open, unseen. It does no harm there.
  const stayed = new WeakSet()

  /** Tells the app of what has opened, and closes it. `pressed` is what that may be due to. */
  function lookForOpened(pressed) {
    const roots = new Set([document, ...(focused() ?? []).map(({ root }) => root)])
    for (const root of roots) {
      for (const element of root.querySelectorAll(OPENED)) {
        if (stayed.has(element) && element !== pressed) continue
        if (element.localName === 'select') {
          const options = [...element.options].slice(0, MANY).map((option) => ({
            label: option.label,
            group: option.parentElement.localName === 'optgroup' ? option.parentElement.label : '',
            disabled: option.disabled || (option.parentElement.localName === 'optgroup' && option.parentElement.disabled),
            hidden: option.hidden,
          }))
          // One that the page draws itself is in the picture already.
          if (getComputedStyle(element).appearance === 'base-select') continue
          ask(element, 'select', { options, selected: element.selectedIndex })
        } else {
          const { min, max, step } = element
          ask(element, element.type, { min, max, step })
        }
        if (element.type === 'color') stayed.add(element)
        else close(element)
      }
    }
    return true
  }

  /** Says which field the app was asked about, and for a drop-down what is chosen by its number. */
  function describeAsked(text) {
    if (!asked?.isConnected) return null
    const result = { steps: rootsOf(asked).map(({ root, element }) => describeIn(root, element)) }
    if (asked.localName === 'select') {
      const option = asked.options[Number(text)]
      result.option = { index: option?.index, value: option?.value, label: option?.label }
    }
    return result
  }

  function chosen(select, wanted) {
    const same = (...names) => (option) => names.every((name) => option[name] === wanted[name])
    const all = [...select.options]
    // Lists differ by width now and then. The words count for more than the place.
    for (const alike of [same('index', 'value', 'label'), same('value', 'label'), same('value'), same('label')]) {
      const found = all.filter(alike)
      if (found.length === 1) return found[0]
    }
    return undefined
  }

  /** Puts what was chosen in the field described, or in the one asked about if `own` is set. */
  function choose(wanted, text, own) {
    let element = asked
    if (!own) {
      const found = locate(wanted, false)
      if (found.problem) return { problem: found.problem }
      element = found.element
    }
    if (!element?.isConnected || element.disabled) return { problem: 'missing' }
    if (element.localName === 'select') {
      const option = wanted.option && chosen(element, wanted.option)
      if (!option || option.disabled) return { problem: 'missing' }
      if (option.selected) return {}
      element.selectedIndex = option.index
    } else {
      if (element.localName !== 'input') return { problem: 'missing' }
      if (element.value === text) return {}
      element.value = text
    }
    element.dispatchEvent(new Event('input', { bubbles: true, composed: true }))
    element.dispatchEvent(new Event('change', { bubbles: true }))
    return {}
  }

  // A page opens these as it deals with a press or a key, or a moment later.
  const lookSoon = (event) => {
    if (!event.isTrusted) return
    const [target] = event.composedPath()
    const look = (pressed) => {
      // Only the page itself can say where something is, and a frame has a page around it.
      if (window === top) lookForOpened(pressed)
      else if (document.querySelector(OPENED)) report(JSON.stringify({ opened: true }))
    }
    // With a mouse a calendar closes again at once, because the browser has no window to show it
    // in. So the first look comes as soon as the browser is done with the event.
    const next = new MessageChannel()
    next.port1.onmessage = () => {
      next.port1.close()
      look(event.type === 'click' ? target : undefined)
    }
    next.port2.postMessage(0)
    setTimeout(look)
    requestAnimationFrame(() => look())
  }
  for (const kind of ['mousedown', 'click', 'keydown']) addEventListener(kind, lookSoon, { capture: true, passive: true })

  /** Offers the suggestions of a field that go with what is typed in it, as a browser would. */
  function suggest(field) {
    const typed = field.value.trim().toLowerCase()
    const options = [...(field.list?.options ?? [])]
      .filter(({ value, label, disabled }) => value && !disabled && value !== field.value && (value.toLowerCase().includes(typed) || label.toLowerCase().includes(typed)))
      .slice(0, 100)
      .map(({ value, label }) => ({ label: value, group: label === value ? '' : label }))
    if (options.length > 0) ask(field, 'suggestions', { options, selected: -1 })
    else stopSuggesting()
    suggesting = options.length > 0
  }
  let suggesting = false
  function stopSuggesting() {
    if (suggesting) report(JSON.stringify({ asked: { kind: '' } }))
    suggesting = false
  }
  if (window === top) {
    const field = (event) => {
      const [target] = event.composedPath()
      return event.isTrusted && target.localName === 'input' && target.list && !target.readOnly ? target : null
    }
    for (const kind of ['input', 'click']) {
      addEventListener(kind, (event) => field(event) && suggest(field(event)), { capture: true, passive: true })
    }
    addEventListener('keydown', (event) => event.key === 'ArrowDown' && !suggesting && field(event) && suggest(field(event)), { capture: true, passive: true })
    addEventListener('focusout', stopSuggesting, { capture: true, passive: true })
  }

  // A page behind a name and a password is an error page without them. The browser asks for them
  // only if the app has it load the page again and says that it will answer.
  if (window === top && location.protocol === 'chrome-error:' && performance.getEntriesByType('navigation')[0]?.responseStatus === 401) {
    report(JSON.stringify({ refused: true }))
  }

  // Tooltips.
  let tip = ''
  addEventListener(
    'pointerover',
    (event) => {
      if (!event.isTrusted || event.pointerType === 'touch') return
      let text = ''
      for (const element of event.composedPath()) {
        const title = element.getAttribute?.('title') ?? (element.namespaceURI?.endsWith('/svg') ? element.querySelector(':scope > title')?.textContent : null)
        if (title === null || title === undefined) continue
        text = title.slice(0, 1000)
        break
      }
      if (text || tip) report(JSON.stringify({ tip: text, tipped: true }))
      tip = text
    },
    { capture: true, passive: true },
  )

  // What an agent is told of a page: its parts from top to bottom, with where they are. What has
  // been filled in stays out of it, and only whether anything has is said.
  const TELLING = /^(h[1-6]|img|video|audio|iframe|canvas|table|form|dialog)$/
  const SILENT = /^(script|style|template|noscript|link|meta|br)$/
  const STYLES = {
    display: 'block', position: 'static', 'box-sizing': '', width: '', height: '', 'min-width': 'auto', 'max-width': 'none', margin: '0px',
    padding: '0px', border: '', 'overflow-x': 'visible', 'overflow-y': 'visible', flex: '0 1 auto', 'flex-direction': 'row', 'flex-wrap': 'nowrap',
    'grid-template-columns': 'none', gap: 'normal', 'align-items': 'normal', 'justify-content': 'normal', color: '', 'background-color': 'rgba(0, 0, 0, 0)',
    'font-family': '', 'font-size': '', 'font-weight': '', 'line-height': '', 'text-align': 'start', 'white-space': 'normal', 'z-index': 'auto', opacity: '1', transform: 'none',
  }
  const plain = (text, most) => text.replace(/\s+/g, ' ').trim().slice(0, most)

  /** The words of an element, with a space where one line, block or cell ends and the next begins. */
  function wordsOf(element, most) {
    const walker = element.ownerDocument.createTreeWalker(element, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT)
    const runsOn = (part) => part !== element && /^(inline|contents)$/.test(getComputedStyle(part).display)
    let [words, last] = ['', element]
    while (words.length < most * 2 && walker.nextNode()) {
      const { currentNode } = walker
      if (currentNode.localName === 'br') words += ' '
      if (currentNode.nodeType !== Node.TEXT_NODE) continue
      const text = currentNode.data.replace(/\s+/g, ' ')
      let part = currentNode.parentElement
      while (text !== ' ' && runsOn(part)) part = part.parentElement
      if (text !== ' ' && part !== last) words += ' '
      if (text !== ' ') last = part
      words += text
    }
    return plain(words, most)
  }

  function read(selector, room) {
    const root = document.documentElement
    if (!root) return { problem: 'early' } // The page has only just begun.
    const scroller = document.scrollingElement ?? root
    let from = document.body ? [document.body] : []
    if (selector) {
      try {
        from = [...document.querySelectorAll(selector)]
      } catch {
        return { problem: 'selector' }
      }
    }
    const lines = []
    let left = 0
    let seen = 0
    const say = (depth, text) => {
      room -= text.length + depth + 1
      if (room > 0) lines.push(' '.repeat(depth) + text)
      else left++
    }

    const about = (element, box, over) => {
      let text = element.localName
      if (element.id) text += `#${plain(element.id, 60)}`
      for (const name of [...element.classList].slice(0, 3)) text += `.${plain(name, 60)}`
      const button = element.localName === 'input' && /^(submit|button|reset)$/.test(element.type)
      let words = button ? element.value : ''
      for (const node of element.localName === 'textarea' ? [] : element.childNodes) if (node.nodeType === Node.TEXT_NODE) words += node.data
      words = plain(words, 300)
      if (words) text += ` ${JSON.stringify(words)}`
      for (const name of ['type', 'role', 'aria-label', 'alt', 'placeholder', 'href']) {
        const value = element.getAttribute(name)
        if (value) text += ` ${name}=${JSON.stringify(plain(value, 200))}`
      }
      if (element.matches('input, textarea') && !button) text += element.type === 'checkbox' || element.type === 'radio' ? (element.checked ? ' checked' : ' unchecked') : element.value ? ' filled' : ' empty'
      if (element.matches(':disabled')) text += ' disabled'
      text += ` at ${Math.round(box.left + scrollX)},${Math.round(box.top + scrollY)} ${Math.round(box.width)}x${Math.round(box.height)}`
      if (over > 0) text += `, sticks out by ${over}`
      return { text, words }
    }

    // `reach` is how far its parent sticks out. Nothing in a part that hides or scrolls what
    // doesn't fit sticks out of the page.
    const walk = (element, depth, reach) => {
      if (SILENT.test(element.localName)) return
      if (++seen > MANY) return void left++
      const style = getComputedStyle(element)
      if (style.display === 'none') return
      const box = element.getBoundingClientRect()
      if (style.visibility === 'visible' && box.width > 0 && box.height > 0) {
        const over = Math.round(box.right + scrollX - root.clientWidth)
        const sticks = over > Math.max(1, reach)
        const { text, words } = about(element, box, sticks ? over : 0)
        if (words || sticks || element.matches(ACTING) || LANDMARKS.includes(element.localName) || TELLING.test(element.localName)) {
          say(depth, text)
          depth++
        }
        if (sticks) reach = over
      }
      if (element.localName === 'svg') return
      if (style.overflowX !== 'visible' && element !== document.body) reach = Infinity
      const inside = element.localName === 'slot' ? element.assignedElements() : []
      for (const child of inside.length > 0 ? inside : (element.shadowRoot ?? element).children) walk(child, depth, reach)
    }

    for (const element of from.slice(0, selector ? 10 : 1)) {
      if (!selector) {
        walk(element, 0, 0)
        continue
      }
      const style = getComputedStyle(element)
      const box = element.getBoundingClientRect()
      say(0, about(element, box, 0).text)
      if (style.display === 'none' || style.visibility !== 'visible') say(1, 'hidden')
      const told = Object.entries(STYLES).map(([name, usual]) => [name, usual, style.getPropertyValue(name)])
      say(1, told.filter(([, usual, value]) => value && value !== usual).map(([name, , value]) => `${name}: ${plain(value, 120)}`).join('; '))
      if (style.display !== 'none') for (const child of (element.shadowRoot ?? element).children) walk(child, 1, 0)
    }
    return {
      title: plain(document.title, 200), found: selector ? from.length : 0, lines, left,
      width: root.clientWidth, wide: scroller.scrollWidth, tall: scroller.scrollHeight, down: Math.round(scrollY),
    }
  }

  // How wide the page is, if it scrolls sideways, and the room it has.
  function sideways() {
    const root = document.documentElement
    const wide = (document.scrollingElement ?? root).scrollWidth
    // What the body says of this counts for the page, unless the page says something itself.
    const [said, body] = [root, document.body].map((element) => (element ? getComputedStyle(element).overflowX : 'visible'))
    const stays = /hidden|clip/.test(said === 'visible' ? body : said)
    return { room: root.clientWidth, wide: stays || wide <= root.clientWidth + 1 ? 0 : wide }
  }

  // Inspecting. One element is picked in every pane, and the window draws where it is and lists what
  // it looks like.

  const INSPECTED = [
    'display', 'position', 'top', 'right', 'bottom', 'left', 'z-index', 'box-sizing', 'width', 'height', 'min-width', 'max-width', 'min-height', 'max-height',
    'margin', 'padding', 'overflow', 'float', 'flex-direction', 'flex-wrap', 'flex', 'order', 'grid-template-columns', 'grid-template-rows', 'grid-column', 'grid-row',
    'gap', 'columns', 'justify-content', 'justify-items', 'justify-self', 'align-content', 'align-items', 'align-self',
    'font-family', 'font-size', 'font-weight', 'font-style', 'line-height', 'letter-spacing', 'text-align', 'text-transform', 'text-decoration-line', 'white-space',
    'color', 'background-color', 'background-image', 'border', 'border-radius', 'box-shadow', 'opacity', 'visibility', 'filter', 'transform', 'object-fit', 'aspect-ratio',
  ]
  const SIDES = ['top', 'right', 'bottom', 'left']

  /** An element's tag, with its id or its first classes. */
  function naming(element) {
    if (element.id) return `${element.localName}#${plain(element.id, 60)}`
    return element.localName + [...element.classList].slice(0, 3).map((name) => `.${plain(name, 60)}`).join('')
  }

  function sketch(element) {
    const style = getComputedStyle(element)
    const sides = (name) => SIDES.map((side) => parseFloat(style.getPropertyValue(name.replaceAll('*', side))) || 0)
    const styles = INSPECTED.map((name) => ({ name, value: plain(style.getPropertyValue(name), 300) })).filter(({ value }) => value)
    return { box: boxOf(element), margin: sides('margin-*'), border: sides('border-*-width'), padding: sides('padding-*'), styles, scale: sight.scale }
  }

  // The one that is picked, for as long as the page has it.
  let picked = null

  /** What is at a point, and how another pane finds the same. Picking it has it be remembered. */
  function pointAt(x, y, pick) {
    const hit = through(x + sight.offsetLeft, y + sight.offsetTop)
    if (!hit) return { problem: 'frame' }
    return told(hit, pick)
  }

  function told(hit, pick) {
    const { element } = hit.roots.at(-1)
    if (pick) picked = element
    const path = hit.roots.flatMap(({ element }) => {
      const above = []
      for (let at = element.parentElement; at; at = at.parentElement) above.unshift(naming(at))
      return [...above, naming(element)]
    })
    return { name: naming(element), path: path.slice(0, -1).slice(-4), wanted: describeHit(hit), shape: shown(element) ? sketch(element) : { problem: 'hidden' } }
  }

  /** Where all of the element that is picked is, if it shows. */
  const framed = () => (picked?.isConnected && shown(picked) ? { box: boxOf(picked) } : {})

  function bringIn(element) {
    const box = boxOf(element)
    const away = box.y + box.height <= 0 || box.x + box.width <= 0 || box.y >= sight.height * sight.scale || box.x >= sight.width * sight.scale
    if (away) element.scrollIntoView({ block: 'center', inline: 'nearest', behavior: 'instant' })
  }

  // The page's elements as a tree. Only what is open in it is told, and each has a number for as
  // long as the page is there.
  const ROWS = 3000
  const layerOf = new WeakMap()
  const numbered = new Map()
  const opened = new WeakSet()
  let latest = Math.floor(Math.random() * 1e9) * 1000 // So that one of another page's finds nothing.
  let followed = null

  function numberOf(element) {
    if (!layerOf.has(element)) {
      layerOf.set(element, ++latest)
      numbered.set(latest, new WeakRef(element))
    }
    return layerOf.get(element)
  }

  const kidsOf = (element) => {
    const within = element.localName === 'iframe' || element.localName === 'frame' ? inside(element)?.documentElement : null
    return [...(within ? [within] : []), ...(element.shadowRoot?.children ?? []), ...(element.localName === 'svg' ? [] : element.children)].filter(({ localName }) => localName !== 'head' && !SILENT.test(localName))
  }

  // Says that the tree is another, once, and is told to look again when the tree is.
  let watching = null
  function watch() {
    watching ??= new MutationObserver(() => {
      watching.disconnect()
      setTimeout(() => report(JSON.stringify({ grown: true })), 300)
    })
    watching.disconnect()
    return (root) => watching.observe(root, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ['id', 'class', 'style', 'hidden'] })
  }

  function layers(flip) {
    const flipped = numbered.get(flip)?.deref()
    if (flipped && !opened.delete(flipped)) opened.add(flipped)
    const root = document.documentElement
    if (picked?.isConnected && followed !== picked) {
      followed = picked
      for (const { element } of rootsOf(picked)) for (let at = element === picked ? element.parentElement : element; at; at = at.parentElement) opened.add(at)
    }
    if (!layerOf.has(root)) for (const element of [root, document.body]) if (element) opened.add(element)
    const observe = watch()
    observe(document)
    const rows = []
    let left = 0
    const walk = (element, depth) => {
      if (rows.length >= ROWS) return void left++
      const kids = kidsOf(element)
      const open = kids.length > 0 && opened.has(element)
      let text = ''
      if (element.localName !== 'textarea') for (const node of element.childNodes) if (node.nodeType === Node.TEXT_NODE && text.length < 200) text += node.data
      rows.push({
        id: numberOf(element), depth, tag: element.localName, name: naming(element).slice(element.localName.length), text: plain(text, 80),
        kids: kids.length > 0, open, picked: element === picked, hidden: !shown(element),
      })
      if (!open) return
      if (element.shadowRoot) observe(element.shadowRoot)
      else if (kids[0].ownerDocument !== element.ownerDocument) observe(kids[0].ownerDocument)
      for (const kid of kids) walk(kid, depth + 1)
    }
    walk(root, 0)
    return { rows, left }
  }

  /** An element of the tree, as pointAt has it for a place. */
  function pointLayer(id, pick) {
    const element = numbered.get(id)?.deref()
    if (!element?.isConnected) return { problem: 'missing' }
    if (pick && shown(element)) bringIn(element)
    const box = element.getBoundingClientRect()
    return told({ roots: rootsOf(element), x: box.left + box.width / 2, y: box.top + box.height / 2 }, pick)
  }

  /** An element that the page put in its console. It is given by itself, and only pointed at then. */
  let logged = null
  function hold(element) {
    logged = element
  }
  function pointLogged(pick) {
    const element = logged?.nodeType === Node.ELEMENT_NODE ? logged : logged?.parentElement
    logged = null
    if (!element?.isConnected) return { problem: 'missing' }
    if (pick && shown(element)) bringIn(element)
    const box = element.getBoundingClientRect()
    return told({ roots: rootsOf(element), x: box.left + box.width / 2, y: box.top + box.height / 2 }, pick)
  }

  /** What is picked, for a note about it or for an agent that asks. */
  function pickedNow() {
    if (!picked?.isConnected) return { problem: 'missing' }
    const box = picked.getBoundingClientRect()
    const { name, path, wanted } = told({ roots: rootsOf(picked), x: box.left + box.width / 2, y: box.top + box.height / 2 }, false)
    return { problem: '', name, path, words: wordsOf(picked, 80), page: location.pathname, wanted }
  }

  /** What a note is about, as pointAt has it for a place. */
  function pointNoted(site, path, wanted) {
    if (location.origin !== site || location.pathname !== path) return { problem: 'away' }
    const { element, problem } = locate(wanted, false)
    if (!element) return { problem }
    bringIn(element)
    const box = element.getBoundingClientRect()
    return told({ roots: rootsOf(element), x: box.left + box.width / 2, y: box.top + box.height / 2 }, true)
  }

  /** The element that another pane described. If it is picked, it is only looked for if it has gone. */
  function shapeOf(wanted, pick, anew) {
    let element = pick && !anew && picked?.isConnected ? picked : null
    if (!element) {
      const found = locate(wanted, false)
      if (pick) picked = found.element ?? null
      if (found.problem) return { problem: found.problem }
      element = found.element
      if (pick && anew && shown(element)) bringIn(element)
    }
    return shown(element) ? sketch(element) : { problem: 'hidden' }
  }

  // What was changed in the site's CSS is put back once a page has it.
  if (window === top) for (const [at, kind] of [[document, 'DOMContentLoaded'], [window, 'load']]) at.addEventListener(kind, () => report(JSON.stringify({ styled: true })), { once: true })

  // What the site keeps. A page that may not keep anything throws when it is asked.
  /** The whole page as it is now, in HTML. */
  function markup() {
    const { doctype, documentElement } = document
    return `${doctype ? `${new XMLSerializer().serializeToString(doctype)}\n` : ''}${documentElement?.outerHTML ?? ''}`
  }

  function shelfOf(kind) {
    try {
      return kind === 'local' ? localStorage : sessionStorage
    } catch {
      return null
    }
  }

  function stored(most, room) {
    const items = []
    let left = 0
    for (const kind of ['local', 'session']) {
      const shelf = shelfOf(kind)
      for (let i = 0; i < (shelf?.length ?? 0); i++) {
        if (items.length >= most) {
          left++
          continue
        }
        const name = shelf.key(i)
        const value = shelf.getItem(name) ?? ''
        items.push({ kind, name, value: value.slice(0, room), size: value.length, flags: [] })
      }
    }
    return { items, left }
  }

  const storedValue = (kind, name) => shelfOf(kind)?.getItem(name) ?? null

  function store(kind, name, value) {
    try {
      shelfOf(kind).setItem(name, value)
      return true
    } catch {
      return false // There is no room left, or the page may keep nothing.
    }
  }

  /** Takes away one thing, or all of a kind. */
  function unstore(kind, name) {
    if (name === null) shelfOf(kind)?.clear()
    else shelfOf(kind)?.removeItem(name)
    return true
  }

  // How long the page took to show what each press or key did. The browser only keeps the slow ones, so
  // the rest are listened to from the start.
  const answers = new Map()
  const answering = (list) => {
    for (const { interactionId, duration } of list.getEntries()) if (interactionId) answers.set(interactionId, Math.max(duration, answers.get(interactionId) ?? 0))
  }
  if (window === top) {
    const observer = new PerformanceObserver(answering)
    observer.observe({ type: 'event', durationThreshold: 16, buffered: true })
    observer.observe({ type: 'first-input', buffered: true })
  }

  const partOf = (node, by) => {
    const element = node?.nodeType === Node.ELEMENT_NODE ? node : node?.parentElement
    return element?.isConnected ? { layer: numberOf(element), name: naming(element), by } : { layer: 0, name: '', by }
  }

  // How fast the page was. The browser keeps the first of these, and tells the rest to whoever
  // asks, a moment later.
  async function speed() {
    const [page] = performance.getEntriesByType('navigation')
    const seen = { 'largest-contentful-paint': [], 'layout-shift': [] }
    const observers = Object.keys(seen).map((type) => {
      const observer = new PerformanceObserver((list) => seen[type].push(...list.getEntries()))
      observer.observe({ type, buffered: true })
      return observer
    })
    await new Promise((done) => setTimeout(done, 50))
    for (const observer of observers) observer.disconnect()
    // What moves within a second of the last counts as one, for five at most, and the worst counts.
    let [jumps, sum, began, last] = [0, 0, 0, -Infinity]
    const moved = new Map()
    for (const { startTime, value, hadRecentInput, sources } of seen['layout-shift']) {
      if (hadRecentInput) continue
      for (const { node } of sources) {
        const { layer } = partOf(node)
        if (layer) moved.set(node, value + (moved.get(node) ?? 0))
      }
      if (startTime - last > 1000 || startTime - began > 5000) [sum, began] = [0, startTime]
      last = startTime
      sum += value
      jumps = Math.max(jumps, sum)
    }
    const largest = seen['largest-contentful-paint'].at(-1)
    // Of very many, one in fifty may be slow.
    const slow = [...answers.values()].sort((one, other) => other - one)
    return {
      press: slow[Math.floor(slow.length / 50)] ?? 0,
      big: partOf(largest?.element, 0),
      jumped: [...moved].map(([node, by]) => partOf(node, by)).sort((one, other) => other.by - one.by).slice(0, 5),
      answer: page?.responseStart ?? 0, loaded: page?.loadEventEnd ?? 0, jumps,
      first: performance.getEntriesByName('first-contentful-paint')[0]?.startTime ?? 0,
      largest: largest?.startTime ?? 0,
    }
  }

  // Brings the first element that a selector finds into sight.
  /** Whether something shows that an agent waits for: what a selector finds, some words, or those in it. */
  function shows(selector, text) {
    let all = [document.body].filter(Boolean)
    if (selector) {
      try {
        all = [...document.querySelectorAll(selector)]
      } catch {
        return { problem: 'selector' }
      }
    }
    const words = text.replace(/\s+/g, ' ').trim()
    // innerText has only the words that show, as they are written on the page.
    return { problem: '', shows: all.some((element) => (!selector || shown(element)) && (!words || (element.innerText ?? element.textContent).replace(/\s+/g, ' ').includes(words))) }
  }

  function bring(selector) {
    let element
    try {
      element = document.querySelector(selector)
    } catch {
      return { problem: 'selector' }
    }
    if (!element || !shown(element)) return { problem: 'missing' }
    element.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'instant' })
    const box = element.getBoundingClientRect()
    if (box.height > innerHeight || box.top < 0) element.scrollIntoView({ block: 'start', inline: 'nearest', behavior: 'instant' })
    return {}
  }

  // Says how far the page is scrolled, for the panes that follow. It says so by itself when it scrolls,
  // but one that is there already doesn't, and the others may be elsewhere.
  function tellPlace() {
    placed.delete(document.scrollingElement)
    report(JSON.stringify({ scrolled: place(document.scrollingElement) }))
    return true
  }

  // What an agent presses and types in.

  /**
   * Finds the first thing that shows and that a selector finds, and gets it ready to be pressed, or typed
   * in, which is what `how` says. It has to be on the site that the user allowed.
   */
  function handle(site, selector, how, text) {
    if (location.origin !== site) return { problem: 'elsewhere' }
    let element
    try {
      element = [...document.querySelectorAll(selector)].find(shown)
    } catch {
      return { problem: 'selector' }
    }
    if (!element) return { problem: 'missing' }
    const { localName, type } = element
    const secret = localName === 'input' && type === 'password'
    const named = element.id ? `#${element.id}` : element.classList[0] ? `.${element.classList[0]}` : ''
    const words = element.getAttribute('aria-label') || element.labels?.[0]?.textContent || (localName === 'input' ? (/^(submit|button|reset)$/.test(type) ? element.value : element.name) : localName === 'select' ? element.name : element.textContent)
    const about = { name: localName + plain(named, 60), words: plain(words ?? '', 80), kind: secret ? 'secret' : 'text' }
    if (element.matches(':disabled')) return { ...about, problem: 'disabled' }
    if (localName === 'input' && type === 'file') return { ...about, problem: 'files' }
    const picks = localName === 'select' || (localName === 'input' && PICKED.test(type))
    if (how === 'press') {
      if (picks && type !== 'range') return { ...about, problem: 'choose' }
      const box = element.getBoundingClientRect()
      pressedOn = element
      return { ...about, ...land(element, 0, 0, { across: 0.5, down: 0.5, right: box.width / 2, below: box.height / 2 }, 'press') }
    }
    if (picks) {
      about.kind = 'chosen'
      let option = text
      if (localName === 'select') {
        const all = [...element.options]
        const wanted = text.trim().toLowerCase()
        const found = all.find((one) => one.label.trim() === text.trim()) ?? all.find((one) => one.value === text) ?? all.find((one) => one.label.trim().toLowerCase() === wanted)
        if (!found || found.disabled) return { ...about, problem: 'option' }
        option = String(found.index)
      } else {
        const trial = element.cloneNode()
        trial.value = text
        if (trial.value !== text.toLowerCase() && trial.value !== text) return { ...about, problem: 'value' }
        option = trial.value
      }
      asked = element
      return { ...about, option }
    }
    const typed = element.isContentEditable || localName === 'textarea' || (localName === 'input' && !WORDLESS.test(type))
    if (!typed || element.readOnly) return { ...about, problem: 'typing' }
    element.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'instant' })
    element.focus()
    const has = focused()?.at(-1)?.element
    return has === element || (element.isContentEditable && has?.contains(element)) ? about : { ...about, problem: 'typing' }
  }

  /** Scrolls the page by what fits, or to one of its ends. */
  function wind(where) {
    const { scrollTop, scrollHeight, clientHeight } = document.scrollingElement ?? document.documentElement
    const some = Math.round(clientHeight * 0.9)
    const top = { top: 0, up: scrollTop - some, down: scrollTop + some, bottom: scrollHeight }[where]
    ;(document.scrollingElement ?? document.documentElement).scrollTo({ top, behavior: 'instant' })
    return {}
  }

  /** Has a page be laid out the other way, from its first moment and whatever it says. Its frames aren't. */
  function turn(way) {
    if (top !== window) return
    let left = 50 // A page that puts it back each time would go on forever.
    const set = () => {
      if (document.documentElement && document.documentElement.dir !== way && left-- > 0) document.documentElement.dir = way
    }
    new MutationObserver(set).observe(document, { childList: true, subtree: true, attributeFilter: ['dir'] })
    set()
  }

  // The CSS that is being tried. It comes after the page's own, and belongs to one site.
  let sheets = []
  function dress(wanted) {
    const own = wanted.filter(({ site }) => site === location.origin)
    const made = own.map(({ css }) => {
      const sheet = new CSSStyleSheet()
      sheet.replaceSync(css)
      return sheet
    })
    const others = [...document.adoptedStyleSheets].filter((sheet) => !sheets.includes(sheet))
    document.adoptedStyleSheets = [...others, ...made]
    sheets = made
    return own.map(({ id }, at) => ({ id, rules: rulesOf(made[at], true) }))
  }

  // The user's own rules, and the words that were changed. The rules come before what is being tried.
  let ownSheet = null
  const reworded = new Map()
  let wordings = []

  function tryRule(selector, lines) {
    const sheet = new CSSStyleSheet()
    sheet.replaceSync(`${selector} {}`)
    return {
      selector: !/[{}]/.test(selector) && sheet.cssRules.length === 1 && sheet.cssRules[0] instanceof CSSStyleRule,
      bad: lines.findIndex(({ name, value }) => !CSS.supports(name, value.replace(/\s*!\s*important$/i, ''))),
    }
  }

  function adorn(rules, words) {
    const here = ({ site }) => site === location.origin
    const own = rules.filter(here)
    const others = [...document.adoptedStyleSheets].filter((sheet) => sheet !== ownSheet)
    ownSheet = null
    if (own.length > 0) {
      ownSheet = new CSSStyleSheet()
      ownSheet.replaceSync(own.map(({ id, css }) => `panesthesia-own-${id} {}\n${css}`).join('\n'))
    }
    const tried = others.filter((sheet) => sheets.includes(sheet))
    document.adoptedStyleSheets = [...others.filter((sheet) => !tried.includes(sheet)), ...(ownSheet ? [ownSheet] : []), ...tried]

    wordings = words.filter((one) => here(one) && one.path === location.pathname)
    for (const [id, one] of reworded) {
      if (wordings.some((other) => other.id === id)) continue
      if (one.node.isConnected && one.node.data.trim() === one.now) say(one.node, one.was)
      reworded.delete(id)
    }
    const done = reword()
    has = done.join()
    // A page can write its words late, or again.
    rewording.disconnect()
    if (wordings.length > 0) rewording.observe(document, { subtree: true, childList: true, characterData: true })
    return [...own.map(({ id }) => id), ...done]
  }

  let again
  let has = ''
  const rewording = new MutationObserver(() => {
    again ??= setTimeout(() => {
      again = undefined
      const worded = afresh(reword)()
      if (worded.join() !== has) report(JSON.stringify({ worded }))
      has = worded.join()
    }, 200)
  })

  function say(node, text) {
    const had = node.data.trim()
    node.data = had ? node.data.replace(had, () => text) : node.data + text
    known = [new Map(), new Map()] // It looks different from here on.
  }

  /** The only words that are right in an element, if there is one such text. */
  function wordsIn(element) {
    const all = [...element.childNodes].filter((node) => node.nodeType === Node.TEXT_NODE && node.data.trim())
    return all.length === 1 && !SILENT.test(element.localName) && element.localName !== 'textarea' ? all[0] : null
  }

  /** Puts in the words that were changed, and says which of them the page has. */
  function reword() {
    const done = []
    for (const { id, wanted, from, to } of wordings) {
      const before = reworded.get(id)
      let node = before?.node.isConnected ? before.node : null
      if (!node) {
        let element = null
        let root = document
        for (const step of wanted?.steps ?? []) {
          element = root ? findIn(root, step) : null
          root = element && (element.shadowRoot ?? (/^i?frame$/.test(element.localName) ? inside(element) : null))
        }
        node = element && wordsIn(element)
        if (!node) continue
      }
      const now = node.data.trim()
      if (now !== to) {
        if (now !== from && now !== before?.now) continue // The page has said something else since.
        say(node, to)
      }
      reworded.set(id, { node, was: from, now: to })
      done.push(id)
    }
    return done
  }

  function wordsOfPicked() {
    const node = picked?.isConnected ? wordsIn(picked) : null
    if (!node) return { problem: 'words' }
    const box = picked.getBoundingClientRect()
    const id = [...reworded].find(([, one]) => one.node === node)?.[0] ?? 0
    return { problem: '', id, text: node.data.trim(), name: naming(picked), path: location.pathname, wanted: describeHit({ roots: rootsOf(picked), x: box.left + box.width / 2, y: box.top + box.height / 2 }) }
  }

  // What a page is tried with that it wasn't made with: other words, wider spacing, or without its
  // stylesheets. All of it is gone once the page is loaded again, and the spacing before that.
  const SPACING = '* { line-height: 1.5 !important; letter-spacing: 0.12em !important; word-spacing: 0.16em !important } p { margin-block-end: 2em !important }'
  const LONGEST = 30
  let spaced = null

  /** Each word a third longer, by its own last letters. */
  const longer = (text) => text.replace(/\p{L}{2,}/gu, (word) => word + [...word].slice(-Math.ceil([...word].length / 3)).join(''))
  /** Words run together, for as long as a long word is. */
  const joined = (text) => text.replace(/\S+(?:\s+\S+)+/g, (words) => {
    const made = ['']
    for (const word of words.split(/\s+/)) {
      if (made.at(-1) && made.at(-1).length + word.length > LONGEST) made.push('')
      made[made.length - 1] += word
    }
    return made.join(' ')
  })

  /** Has every text of the page be another, and whatever text comes later. */
  function stretch(change) {
    const ours = new WeakMap()
    // A page that puts its own back each time would go on forever.
    const tries = new Map()
    const put = (node) => {
      const parent = node.parentElement
      if (ours.get(node) === node.data || !node.data.trim() || (parent && (/^(script|style|textarea|title)$/.test(parent.localName) || parent.isContentEditable))) return
      if (tries.size === 0) setTimeout(() => tries.clear(), 1000)
      tries.set(node, (tries.get(node) ?? 0) + 1)
      if (tries.get(node) > 5) return
      ours.set(node, change(node.data))
      node.data = ours.get(node)
    }
    const seen = new WeakSet()
    const reach = (root) => {
      const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT)
      for (let node = root; node; node = walker.nextNode()) {
        if (node.nodeType === Node.TEXT_NODE) put(node)
        else if (node.shadowRoot) listen(node.shadowRoot)
      }
    }
    const observer = new MutationObserver((all) => {
      for (const { type, target, addedNodes } of all) type === 'characterData' ? put(target) : addedNodes.forEach(reach)
    })
    const listen = (root) => {
      if (!seen.has(root)) observer.observe(root, { childList: true, characterData: true, subtree: true })
      seen.add(root)
      reach(root)
    }
    listen(document.documentElement)
  }

  /** Tries the page with some of these, as Go names them (strain.go). It is called as a page begins, and for the spacing at any time. */
  function strain(kinds) {
    const has = (kind) => kinds.includes(kind)
    if (has('spacing') !== (spaced !== null)) {
      const others = [...document.adoptedStyleSheets].filter((sheet) => sheet !== spaced)
      spaced = has('spacing') ? new CSSStyleSheet() : null
      spaced?.replaceSync(SPACING)
      document.adoptedStyleSheets = spaced ? [...others, spaced] : others
    }
    if (document.readyState !== 'loading') return true
    timeless = has('scripts')
    if (has('styles')) {
      const off = () => {
        for (const sheet of [...document.styleSheets, ...document.adoptedStyleSheets]) if (sheet !== spaced && !sheets.includes(sheet) && !sheet.disabled) sheet.disabled = true
      }
      new MutationObserver(off).observe(document, { childList: true, subtree: true })
      addEventListener('load', off, true)
    }
    if (has('longer') || has('long')) {
      const change = (text) => (has('long') ? joined(has('longer') ? longer(text) : text) : longer(text))
      // Many pages compare what they were sent with what their scripts make, and start over if it isn't the same.
      addEventListener('load', () => stretch(change), { once: true })
    }
    return true
  }

  let restyled = 0

  /**
   * Loads the site's own stylesheets again, and leaves the page as it is. Says no if some of its CSS
   * comes in a way that this wouldn't reach, and then the whole page has to be loaded.
   */
  async function restyle() {
    const own = [...document.querySelectorAll('link[rel~="stylesheet" i][href]')].filter((link) => !link.disabled && URL.canParse(link.href) && new URL(link.href).hostname === location.hostname)
    if (own.length === 0) return false
    const imports = (sheet) => {
      try {
        return [...sheet.cssRules].some((rule) => rule instanceof CSSImportRule)
      } catch {
        return false // It is another site's.
      }
    }
    if ([...document.styleSheets].some(imports)) return false
    const apart = (element) => element.shadowRoot?.querySelector('link') || (/^i?frame$/.test(element.localName) && inside(element)) || kidsOf(element).some(apart)
    if (apart(document.documentElement)) return false
    // First the browser gets the new ones, and then the old ones go, or the page would be bare for a moment.
    try {
      const got = await Promise.all(own.map((link) => fetch(link.href, { cache: 'reload' })))
      if (got.some(({ ok }) => !ok)) return false
      await Promise.all(got.map((answer) => answer.arrayBuffer()))
    } catch {
      return false
    }
    const swapped = own.map((link) => {
      const next = link.cloneNode()
      // The browser's inspector keeps the text of a stylesheet that was changed by its address, and would
      // take the old one for the new. What follows a # makes it another, and no server is told of it.
      const address = new URL(link.href)
      address.hash = `again-${++restyled}`
      next.href = address.href
      const loaded = new Promise((done) => ['load', 'error'].forEach((kind) => next.addEventListener(kind, () => done(kind === 'load'), { once: true })))
      link.after(next)
      return loaded.then((well) => {
        ;(well ? link : next).remove()
        return well
      })
    })
    return (await soon(Promise.all(swapped), 3000))?.every(Boolean) ?? false
  }

  function rulesOf(from, applies) {
    const all = []
    for (const rule of from.cssRules) {
      if (rule instanceof CSSStyleRule) {
        let count = 0
        try {
          count = document.querySelectorAll(rule.selectorText.replace(/::[\w-]+(\([^)]*\))?/g, '')).length
        } catch {
          // Its count stays at none.
        }
        all.push({ selector: rule.selectorText.slice(0, 200), count, applies })
      } else if (rule instanceof CSSMediaRule) all.push(...rulesOf(rule, applies && matchMedia(rule.conditionText).matches))
      else if (rule.cssRules) all.push(...rulesOf(rule, applies))
    }
    return all.slice(0, 50)
  }


  // A page that is still loading may have it in a moment.
  const patiently = (work) => (...given) => {
    const answer = work(...given)
    if (answer.problem) answer.loading = document.readyState !== 'complete'
    return answer
  }

  // Checking: what a page gets wrong, as far as that can be told. What can't be is counted, and not
  // guessed at.
  const CHECKED = 20000
  const EACH = 100 // How many are told of each kind.
  const TARGETS = 'a[href], button, input:not([type="hidden" i]), select, textarea, summary, [onclick], ' +
    ['button', 'link', 'checkbox', 'radio', 'switch', 'tab', 'menuitem', 'option'].map((role) => `[role="${role}"]`).join(', ')

  const inks = new Map()
  let pot = null
  /** A colour as red, green and blue up to 255, each as much as it covers, and how much it covers. */
  function ink(text) {
    let found = inks.get(text)
    if (found) return found
    const plainly = /^rgba?\((\d+), (\d+), (\d+)(?:, ([\d.]+))?\)$/.exec(text)
    if (plainly) {
      const alpha = Number(plainly[4] ?? 1)
      found = [...plainly.slice(1, 4).map((part) => part * alpha), alpha]
    } else {
      pot ??= new OffscreenCanvas(1, 1).getContext('2d', { willReadFrequently: true })
      pot.clearRect(0, 0, 1, 1)
      pot.fillStyle = 'transparent'
      pot.fillStyle = text
      pot.fillRect(0, 0, 1, 1)
      const [red, green, blue, alpha] = pot.getImageData(0, 0, 1, 1).data
      found = [...[red, green, blue].map((part) => (part * alpha) / 255), alpha / 255]
    }
    if (inks.size > 5000) inks.clear()
    inks.set(text, found)
    return found
  }
  const over = (upper, lower) => upper.map((part, i) => part + lower[i] * (1 - upper[3]))
  const light = (colour) => {
    const [red, green, blue] = colour.map((part) => (part / 255 <= 0.04045 ? part / 255 / 12.92 : ((part / 255 + 0.055) / 1.055) ** 2.4))
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue
  }
  const above = (element) => element.assignedSlot ?? element.parentElement ?? element.getRootNode().host ?? element.ownerDocument.defaultView?.frameElement ?? null
  const holds = (box, x, y) => x >= box.left && x <= box.right && y >= box.top && y <= box.bottom
  const wordy = (text) => /[\p{L}\p{N}]/u.test(text)

  /** What the browser paints where the page paints nothing. */
  function blank() {
    const said = getComputedStyle(document.documentElement).colorScheme
    const scheme = said && said !== 'normal' ? said : (document.querySelector('meta[name="color-scheme" i]')?.content ?? '')
    return /dark/.test(scheme) && (!/light/.test(scheme) || matchMedia('(prefers-color-scheme: dark)').matches) ? [18, 18, 18, 1] : [255, 255, 255, 1]
  }

  /** What a control or a field is called, as a screen reader would say it. */
  function called(element) {
    const from = (ids) => (ids ?? '').split(/\s+/).map((id) => (id && element.getRootNode().getElementById?.(id)?.textContent) || '').join(' ')
    const within = [...element.querySelectorAll('img[alt], [aria-label], svg title')].map((one) => one.getAttribute('aria-label') ?? one.getAttribute('alt') ?? one.textContent).join(' ')
    // What a slot holds comes from somewhere else, and is taken to have words.
    const own = element.querySelector('slot') ? 'slot' : /^(input|select|textarea)$/.test(element.localName) ? '' : `${element.textContent} ${within}`
    const pressed = element.localName !== 'input' ? '' : { submit: element.value || 'submit', reset: element.value || 'reset', button: element.value, image: element.alt }[element.type]
    const labels = [...(element.labels ?? [])].map((label) => label.textContent).join(' ')
    return [from(element.getAttribute('aria-labelledby')), element.getAttribute('aria-label'), labels, own, pressed, element.title, element.placeholder].some((text) => text?.trim())
  }

  // What ARIA has, by https://www.w3.org/TR/wai-aria-1.2/, with what 1.3 adds and browsers know.
  const ROLES = new Set(('alert alertdialog application article banner blockquote button caption cell checkbox code columnheader combobox comment complementary contentinfo ' +
    'definition deletion dialog directory document emphasis feed figure form generic grid gridcell group heading image img insertion link list listbox listitem log main mark marquee math menu menubar ' +
    'menuitem menuitemcheckbox menuitemradio meter navigation none note option paragraph presentation progressbar radio radiogroup region row rowgroup rowheader scrollbar search searchbox ' +
    'separator slider spinbutton status strong subscript suggestion superscript switch tab table tablist tabpanel term textbox time timer toolbar tooltip tree treegrid treeitem').split(' '))
  const EVERYWHERE = new Set(('atomic braillelabel brailleroledescription busy controls current describedby description details disabled dropeffect errormessage flowto grabbed haspopup hidden ' +
    'invalid keyshortcuts label labelledby live owns relevant roledescription').split(' '))
  const CELLS = 'cell columnheader gridcell rowheader'
  const RANGES = 'meter progressbar scrollbar separator slider spinbutton'
  const LISTED = 'article comment listitem menuitem menuitemcheckbox menuitemradio option radio row tab treeitem'
  // The roles that each of the rest is for.
  const FITS = Object.fromEntries(Object.entries({
    activedescendant: 'application combobox grid group listbox menu menubar radiogroup row searchbox spinbutton tablist textbox toolbar tree treegrid',
    autocomplete: 'combobox searchbox textbox',
    checked: 'checkbox menuitemcheckbox menuitemradio option radio switch treeitem',
    colcount: 'grid table treegrid', rowcount: 'grid table treegrid',
    colindex: `${CELLS} row`, colindextext: CELLS, colspan: CELLS, rowindex: `${CELLS} row`, rowindextext: `${CELLS} row`, rowspan: CELLS,
    expanded: 'application button checkbox columnheader combobox gridcell link listbox menuitem menuitemcheckbox menuitemradio row rowheader switch tab treeitem',
    level: 'comment heading listitem row treeitem',
    modal: 'alertdialog dialog',
    multiline: 'searchbox textbox',
    multiselectable: 'grid listbox tablist tree treegrid',
    orientation: 'combobox listbox menu menubar radiogroup scrollbar separator slider tablist toolbar tree treegrid',
    placeholder: 'combobox searchbox textbox',
    posinset: LISTED, setsize: LISTED,
    pressed: 'button',
    readonly: 'checkbox columnheader combobox grid gridcell listbox menuitemcheckbox menuitemradio radiogroup rowheader searchbox slider spinbutton switch textbox treegrid',
    required: 'checkbox columnheader combobox gridcell listbox radiogroup rowheader searchbox spinbutton switch textbox tree treegrid',
    selected: 'columnheader gridcell option row rowheader tab treeitem',
    sort: 'columnheader rowheader',
    valuemax: RANGES, valuemin: RANGES, valuenow: RANGES, valuetext: RANGES,
  }).map(([name, roles]) => [name, new Set(roles.split(' '))]))
  // What a role says nothing without, unless the element has it by itself.
  const NEEDS = { checkbox: 'checked', menuitemcheckbox: 'checked', menuitemradio: 'checked', radio: 'checked', switch: 'checked', combobox: 'expanded', heading: 'level', meter: 'valuenow', scrollbar: 'valuenow', slider: 'valuenow' }
  // The roles that elements have by themselves, or may have. Of those that aren't here nothing is said.
  const OWN = Object.fromEntries(Object.entries({
    article: 'article', aside: 'complementary', button: 'button', datalist: 'listbox', details: 'group', dialog: 'dialog', div: 'generic', fieldset: 'group', footer: 'contentinfo', form: 'form',
    h1: 'heading', h2: 'heading', h3: 'heading', h4: 'heading', h5: 'heading', h6: 'heading', header: 'banner', hr: 'separator', i: 'generic', b: 'generic', li: 'listitem', main: 'main', menu: 'list',
    meter: 'meter', nav: 'navigation', ol: 'list', optgroup: 'group', option: 'option', output: 'status', p: 'paragraph', progress: 'progressbar', section: 'region', select: 'combobox listbox', span: 'generic',
    summary: 'button', table: 'table', tbody: 'rowgroup', td: 'cell gridcell', textarea: 'textbox', tfoot: 'rowgroup', th: 'cell columnheader gridcell rowheader', thead: 'rowgroup', tr: 'row', ul: 'list',
  }).map(([name, roles]) => [name, roles.split(' ')]))
  const TYPES = { button: 'button', checkbox: 'checkbox switch', email: 'textbox combobox', image: 'button', number: 'spinbutton', radio: 'radio', range: 'slider', reset: 'button', search: 'searchbox combobox', submit: 'button', tel: 'textbox combobox', text: 'textbox combobox', url: 'textbox combobox' }

  /** The first role that an element says it has and that exists, or else those it may have by itself. Undefined if that can't be told. */
  function rolesOf(element) {
    const said = element.getAttribute('role')?.toLowerCase().split(/\s+/).find(isRole)
    if (said) return [said]
    if (element.localName === 'a' || element.localName === 'area') return element.hasAttribute('href') ? ['link'] : ['generic']
    if (element.localName === 'input') return TYPES[element.type]?.split(' ')
    return OWN[element.localName]
  }
  const isRole = (name) => ROLES.has(name) || /^(doc|graphics)-[a-z]+$/.test(name)

  // What names another element by its id. Some may well name one that is only made once it is wanted.
  const LEADS = { 'aria-labelledby': true, 'aria-describedby': true, 'aria-details': true, for: true, headers: true, popovertarget: true, 'aria-controls': false, 'aria-owns': false, 'aria-activedescendant': false, 'aria-errormessage': false, 'aria-flowto': false, list: true }

  /** What is wrong with an element's role and its ARIA, one at a time: the kind of fault, what it is about, and whether it is wrong for sure. */
  function* misused(element) {
    if (!element.hasAttributes()) return
    const names = element.getAttributeNames()
    const role = element.getAttribute('role')?.trim().toLowerCase()
    if (role && !role.split(/\s+/).some(isRole)) yield ['role', plain(role, 60), true]
    const roles = rolesOf(element)
    for (const name of names) {
      const value = element.getAttribute(name).trim()
      if (name.startsWith('aria-')) {
        const short = name.slice(5)
        if (!EVERYWHERE.has(short) && !FITS[short]) yield ['aria', plain(name, 60), true]
        else if (FITS[short] && value && roles && !roles.some((one) => FITS[short].has(one))) yield ['unfit', `${name} ${roles[0]}`, true]
        // Nothing without a role can be named, and most screen readers then say nothing of it.
        else if (/^(label|labelledby)$/.test(short) && value && roles?.[0] === 'generic' && !element.hasAttribute('contenteditable')) yield ['unfit', `${name} generic`, false]
      }
      if (LEADS[name] === undefined || !value || (name === 'for' && !/^(label|output)$/.test(element.localName)) || (name === 'headers' && !/^t[dh]$/.test(element.localName)) || (name === 'list' && element.localName !== 'input')) continue
      // What is closed is often only made once it opens.
      if (!LEADS[name] && (element.getAttribute('aria-expanded') === 'false' || element.getAttribute('aria-selected') === 'false')) continue
      const lost = value.split(/\s+/).find((id) => !element.getRootNode().getElementById?.(id))
      if (lost !== undefined) yield ['lost', `${name} ${plain(lost, 60)}`, LEADS[name]]
    }
    const needs = NEEDS[role?.split(/\s+/).find(isRole)]
    const has = needs && (element.hasAttribute(`aria-${needs}`) || /^(input|select|h[1-6]|meter|progress)$/.test(element.localName))
    if (needs && !has) yield ['needs', `aria-${needs} ${role.split(/\s+/).find(isRole)}`, true]
  }

  /** Between how light a colour looks and what the screen is told, both ways (https://bottosson.github.io/posts/oklab/). */
  const straight = (part) => (part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4)
  const bent = (part) => (part <= 0.0031308 ? part * 12.92 : 1.055 * part ** (1 / 2.4) - 0.055)
  function lab([r, g, b]) {
    const [red, green, blue] = [r, g, b].map((part) => straight(part / 255))
    const [l, m, s] = [0.4122214708 * red + 0.5363325363 * green + 0.0514459929 * blue, 0.2119034982 * red + 0.6806995451 * green + 0.1073969566 * blue, 0.0883024619 * red + 0.2817188376 * green + 0.6299787005 * blue].map(Math.cbrt)
    return [0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s, 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s, 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s]
  }
  function unlab([light, a, b]) {
    const [l, m, s] = [light + 0.3963377774 * a + 0.2158037573 * b, light - 0.1055613458 * a - 0.0638541728 * b, light - 0.0894841775 * a - 1.291485548 * b].map((part) => part ** 3)
    return [4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s, -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s, -0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * s]
      .map((part) => Math.round(255 * Math.min(1, Math.max(0, bent(Math.max(0, part))))))
  }

  const nearest = new Map()
  /** The colour most like one that stands out enough from what is behind it, or '' if none does. */
  function passing(words, ground, needs) {
    const key = `${words} ${ground} ${needs}`
    if (nearest.has(key)) return nearest.get(key)
    const behind = light(ground)
    const [from, a, b] = lab(words)
    let found = ''
    for (let step = 0.001; step <= 1 && !found; step += 0.001) {
      for (const to of [from - step, from + step]) {
        if (to < 0 || to > 1) continue
        const colour = unlab([to, a, b])
        const own = light(colour)
        if ((Math.max(own, behind) + 0.05) / (Math.min(own, behind) + 0.05) < needs) continue
        found = `#${colour.map((part) => part.toString(16).padStart(2, '0')).join('')}`
        break
      }
    }
    if (nearest.size > 500) nearest.clear()
    nearest.set(key, found)
    return found
  }

  function check(touch, strict, each = EACH) {
    const findings = []
    const headings = []
    const counts = {}
    let [seen, left, unsure, apart] = [0, 0, 0, 0]
    const find = (kind, element, a = 0, b = 0, bad = true, what = '') => {
      counts[kind] = (counts[kind] ?? 0) + 1
      if (counts[kind] > each) return void left++
      // What is typed in a field isn't told, and the text of a large part says nothing.
      const text = /^(input|textarea|select)$/.test(element.localName) || element.querySelector('script, style') ? '' : wordsOf(element, 80)
      findings.push({ kind, layer: numberOf(element), name: naming(element), text, a, b, bad, what })
    }

    const looks = new Map()
    const looksOf = (element) => {
      let found = looks.get(element)
      if (!found) {
        const style = getComputedStyle(element)
        found = {
          style, ground: ink(style.backgroundColor), picture: style.backgroundImage !== 'none', opacity: Number(style.opacity), box: element.getBoundingClientRect(),
          odd: style.filter !== 'none' || style.backdropFilter !== 'none' || style.mixBlendMode !== 'normal' || style.maskImage !== 'none' || style.backgroundClip === 'text',
          // How words are kept for screen readers alone.
          cut: style.clip !== 'auto' || /inset\((50|100)%/.test(style.clipPath),
        }
        looks.set(element, found)
      }
      return found
    }
    const unseen = (element) => {
      for (let at = element; at; at = above(at)) {
        const { cut, opacity, box, style } = looksOf(at)
        if (cut || opacity === 0 || (style.overflowX !== 'visible' && (box.width <= 1 || box.height <= 1))) return true
      }
      return false
    }
    const unheard = (element) => element.closest('[aria-hidden="true" i], [role="none" i], [role="presentation" i]') !== null
    const off = (element) => element.closest(':disabled, [aria-disabled="true" i], [inert]') !== null

    const texts = []
    // By where they are down the page, because most texts have most of them somewhere else.
    const painted = new Map()
    const ROW = 200
    const paint = (element, { box, style }) => {
      if (/fixed|sticky/.test(style.position)) return
      for (let row = Math.floor(box.top / ROW); row <= Math.min(box.bottom, box.top + 100_000) / ROW; row++) {
        if (!painted.has(row)) painted.set(row, [])
        painted.get(row).push({ element, box })
      }
    }
    const room = sideways()
    let before = 0
    const mains = []

    const outside = (box) => room.wide > 0 && box.width > 0 && box.right + scrollX > room.room + 1
    const walk = (element, held, top) => {
      if (++seen > CHECKED) return
      const root = element === document.documentElement || element === document.body
      const { style, ground, picture, box } = looksOf(element)
      if (style.display === 'none') return
      const seenHere = shown(element)
      let around = held

      const nodes = element.localName === 'textarea' ? [] : [...element.childNodes].filter((node) => node.nodeType === Node.TEXT_NODE && wordy(node.data))
      let words = null
      if (nodes.length > 0) {
        const range = element.ownerDocument.createRange()
        range.setStartBefore(nodes[0])
        range.setEndAfter(nodes.at(-1))
        words = [...range.getClientRects()].filter(({ width, height }) => width > 1 && height > 1)
      }

      // What makes the page scroll sideways is the outermost that sticks out, or the words in it.
      if (top && !held && style.position !== 'fixed' && !root) {
        if (outside(box)) {
          find('wide', element, Math.round(box.width), room.room)
          around = true
        } else if (style.overflowX === 'visible' && words?.some(outside)) find('wide', element, Math.round(Math.max(...words.map(({ width }) => width))), room.room)
      }
      if (!root && style.overflowX !== 'visible') around = true

      if (!element.closest('[aria-hidden="true" i]')) {
        for (const [kind, what, bad] of misused(element)) find(kind, element, 0, 0, bad, what)
        if (seenHere && top && (element.role ? element.role === 'main' : element.localName === 'main')) mains.push(element)
      }

      if (seenHere) {
        if (!root && (picture || ground[3] > 0 || /^(img|video|canvas|iframe|object|embed)$/.test(element.localName))) paint(element, looksOf(element))
        if (words?.length > 0) texts.push({ element, at: words[0], style })
        const level = /^h[1-6]$/.test(element.localName) && !element.role ? Number(element.localName[1]) : element.role === 'heading' ? Number(element.ariaLevel) || 2 : 0
        if (level && !unheard(element)) {
          const text = wordsOf(element, 200) || plain([...element.querySelectorAll('img[alt]')].map(({ alt }) => alt).join(' '), 200)
          if (!text) find('empty', element, level)
          else {
            const skips = level > before + 1
            if (skips) find('heading', element, level, before, before > 0)
            if (headings.length < 200) headings.push({ layer: numberOf(element), level, text, skips })
            before = level
          }
        }
        if (element.localName === 'img' && !element.hasAttribute('alt') && !unheard(element) && !element.ariaLabel && !element.title && !element.hasAttribute('aria-labelledby')) find('picture', element)
        if (element.matches(TARGETS)) {
          const label = element.closest('label')
          if (!unheard(element) && !off(element) && !(label && label !== element && wordy(label.textContent)) && !called(element)) find(/^(input|select|textarea)$/.test(element.localName) && !/^(button|submit|reset|image)$/.test(element.type) ? 'field' : 'nameless', element)
          if (touch && !off(element) && !above(element)?.closest(TARGETS) && !unseen(element)) {
            // A link in a line of text is as tall as the line, and is let be.
            const inLine = style.display === 'inline' && [...(element.parentElement?.childNodes ?? [])].some((node) => node.nodeType === Node.TEXT_NODE && wordy(node.data))
            const boxes = [box, ...[...(element.labels ?? [])].filter(() => /^(checkbox|radio)$/.test(element.type)).map((one) => one.getBoundingClientRect())]
            const scale = Math.min(1, sight.scale)
            const [width, height] = [['left', 'right'], ['top', 'bottom']].map(([from, to]) => Math.round((Math.max(...boxes.map((one) => one[to])) - Math.min(...boxes.map((one) => one[from]))) * scale))
            if (!inLine && width > 1 && height > 1 && Math.min(width, height) < 44) find('small', element, width, height, Math.min(width, height) < 24)
          }
        }
        if (element.tabIndex > 0) find('order', element, element.tabIndex)
      }
      if (/^i?frame$/.test(element.localName) && seenHere && !inside(element)) apart++
      for (const kid of kidsOf(element)) walk(kid, around, top && kid.ownerDocument === document)
    }
    walk(document.documentElement, false, true)

    if (!document.documentElement.lang.trim()) find('lang', document.documentElement)
    if (mains.length !== 1) find('main', mains[1] ?? document.documentElement, mains.length, 0, mains.length > 1)

    const canvas = blank()
    for (const { element, at, style } of texts) {
      if (off(element) || unseen(element)) continue
      // Where the words are, and then where they'd be seen, for each box around them that they are
      // scrolled out of or cut off by. What is outside such a box is beside them only there.
      const places = [{ x: at.left + at.width / 2, y: at.top + at.height / 2, past: null }]
      if (at.right + scrollX < 0 || at.bottom + scrollY < 0) continue
      let words = ink(style.webkitTextFillColor)
      if (words[3] === 0) continue
      let ground = [0, 0, 0, 0]
      let whole = null // The first around it with nothing to be seen through it.
      let sure = true
      let clear = words[3] === 1 // Whether its colour is all there is to it.
      let loose = '' // How what is placed is let out of the boxes around it, until the one it is placed in.
      for (let one = element; one && sure; one = above(one)) {
        const here = looksOf(one)
        if (here.odd) sure = false
        // One that is placed somewhere else isn't behind it. The page's own goes everywhere.
        const root = one === one.ownerDocument.body || one === one.ownerDocument.documentElement
        const { position, overflowX, transform } = here.style
        if (transform !== 'none' || (loose === 'absolute' && position !== 'static')) loose = ''
        let { x, y } = places.at(-1)
        if (!loose && !root && one.ownerDocument === element.ownerDocument && overflowX !== 'visible' && !holds(here.box, x, y)) {
          const within = (from, to, where) => Math.min(Math.max(where, from + 1), to - 1)
          ;[x, y] = [within(here.box.left, here.box.right, x), within(here.box.top, here.box.bottom, y)]
          places.push({ x, y, past: one })
        }
        if (/absolute|fixed/.test(position)) loose = position
        if (!whole && (root || one.ownerDocument !== element.ownerDocument || holds(here.box, x, y))) {
          if (here.picture) sure = false
          ground = over(ground, here.ground)
          words = over(words, here.ground)
          if (ground[3] > 0.999) whole = one
        }
        if (here.opacity < 1) clear = false
        if (here.opacity < 1) [words, ground] = [words, ground].map((colour) => colour.map((part) => part * here.opacity))
      }
      // Something that isn't around it may lie behind it all the same.
      sure &&= !places.some(({ x, y, past }, i) => painted.get(Math.floor(y / ROW))?.some(({ element: one, box }) =>
        holds(box, x, y) && !past?.contains(one) && (places[i + 1]?.past.contains(one) ?? true) && one.ownerDocument === element.ownerDocument && !one.contains(element) && !element.contains(one) && (!whole || whole.contains(one))))
      if (!sure) {
        unsure++
        continue
      }
      const [one, other] = [light(over(words, canvas)), light(over(ground, canvas))].sort((a, b) => b - a)
      const ratio = Math.floor(((one + 0.05) / (other + 0.05)) * 10 + 1e-6) / 10
      const size = parseFloat(style.fontSize)
      const large = size >= 24 || (size >= 18.66 && Number(style.fontWeight) >= 700)
      const needs = strict ? (large ? 4.5 : 7) : large ? 3 : 4.5
      if ((one + 0.05) / (other + 0.05) < needs - 0.005) find('faint', element, ratio, needs, true, clear ? passing(over(words, canvas), over(ground, canvas), needs) : '')
    }

    // Says so once it is another page.
    watch()(document)
    return { findings, headings, unsure, apart, left: left + Math.max(0, seen - CHECKED) }
  }

  // What lies over what. An element is drawn with the nearest thing around it that is placed or is a sheet
  // of its own (CSS calls that a stacking context). Sheets are drawn by their z-index, and then in the
  // order of the page, and nothing gets out of the one that it is in.
  const PARTED = Object.entries({ opacity: '1', 'mix-blend-mode': 'normal', filter: 'none', 'backdrop-filter': 'none', 'clip-path': 'none', 'mask-image': 'none', isolation: 'auto', 'view-transition-name': 'none' })
  const MOVED = Object.entries({ transform: 'none', translate: 'none', rotate: 'none', scale: 'none', perspective: 'none', 'offset-path': 'none', 'transform-style': 'flat' })
  const PICTURES = /^(img|video|canvas|iframe|object|embed|svg)$/

  /** Whether a z-index does anything for an element. */
  function heeds(element, style) {
    if (style.position !== 'static') return true
    let around = above(element)
    while (around && getComputedStyle(around).display === 'contents') around = above(around)
    return around !== null && around.ownerDocument === element.ownerDocument && /flex|grid/.test(getComputedStyle(around).display)
  }

  /** Why an element is a sheet of its own: the CSS that makes it one, "page" or "top". Empty if it isn't. */
  function sheeted(element, style) {
    if (element === element.ownerDocument.documentElement) return 'page'
    if (element.matches(':modal, :popover-open, :fullscreen')) return 'top'
    if (/fixed|sticky/.test(style.position)) return 'position'
    if (style.zIndex !== 'auto' && heeds(element, style)) return 'z-index'
    const inLine = style.display === 'inline' && !PICTURES.test(element.localName)
    const those = inLine ? PARTED : [...PARTED, ...MOVED]
    const found = those.find(([name, usual]) => (style.getPropertyValue(name) || usual) !== usual)
    if (found) return found[0]
    const soon = style.willChange.split(/,\s*/)
    if (soon.some((one) => one === 'position' || one === 'z-index' || those.some(([name]) => name === one))) return 'will-change'
    return !inLine && (/layout|paint|strict|content/.test(style.contain) || /auto|hidden/.test(style.contentVisibility)) ? 'contain' : ''
  }

  const meet = (one, other) => {
    if (!one || !other) return one ?? other
    const [x, y] = [Math.max(one.x, other.x), Math.max(one.y, other.y)]
    return { x, y, width: Math.max(0, Math.min(one.x + one.width, other.x + other.width) - x), height: Math.max(0, Math.min(one.y + one.height, other.y + other.height) - y) }
  }

  /** The element that a part of the pane is about: the smallest there that holds most of it. */
  function holding(part) {
    const [x, y] = [part.x + part.width / 2, part.y + part.height / 2]
    const all = document.elementsFromPoint(x / sight.scale + sight.offsetLeft, y / sight.scale + sight.offsetTop)
    const share = (element) => {
      const both = meet(boxOf(element), part)
      return (both.width * both.height) / (part.width * part.height)
    }
    const element = all.find((one) => share(one) > 0.8) ?? all.at(-1)
    return element ? { layer: numberOf(element), name: naming(element), text: wordsOf(element, 60) } : {}
  }

  /** Every element with what decides which lies over which. */
  function painting() {
    const all = new Map()
    // What is placed is let out of the boxes around it, until the one that it is placed in.
    const walk = (element, cut, cutPlaced, floats) => {
      if (all.size >= CHECKED) return
      const style = getComputedStyle(element)
      if (style.display === 'none') return
      const why = sheeted(element, style)
      const placed = style.position !== 'static'
      const own = style.position === 'fixed' || why === 'top' ? null : style.position === 'absolute' ? cutPlaced : cut
      const seen = meet(boxOf(element), own)
      const z = why === 'top' ? Infinity : why && heeds(element, style) ? Number(style.zIndex) || 0 : 0
      const lifted = why !== '' || placed
      floats = !lifted && (floats || style.float !== 'none')
      all.set(element, { at: all.size, why, z, lifted, floats, seen, style })
      const root = element === element.ownerDocument.documentElement || element === element.ownerDocument.body
      const within = /^i?frame$/.test(element.localName) || (!root && style.overflowX !== 'visible') ? seen : own
      for (const kid of kidsOf(element)) walk(kid, within, placed || why === 'transform' ? within : cutPlaced, floats)
    }
    walk(document.documentElement, null, null, false)

    /** The sheet that one is on. */
    const sheetAround = (element) => {
      if (all.get(element)?.why === 'top') return document.documentElement
      let at = above(element)
      while (at && !all.get(at)?.why) at = above(at)
      return at
    }
    const chains = new Map()
    const chainOf = (element) => {
      let at = element
      while (!all.get(at).lifted) at = above(at)
      if (!chains.has(at)) {
        const chain = []
        for (let one = at; one; one = sheetAround(one)) chain.unshift(one)
        chains.set(at, chain)
      }
      return chains.get(at)
    }
    /** Whether one is drawn after another, and what it is drawn with that the other isn't. */
    const over = (one, other) => {
      const [a, b] = [chainOf(one), chainOf(other)]
      let i = 0
      while (a[i] && a[i] === b[i]) i++
      const [p, q] = [all.get(a[i]), all.get(b[i])]
      const shared = a[i - 1]
      const later = (x, y) => (x.z === y.z ? x.at > y.at : x.z > y.z)
      if (p && q) return later(p, q) && a[i]
      if (p) return (other === shared || p.z >= 0) && a[i]
      if (q) return one !== shared && q.z < 0 && one
      if (one === shared || other === shared) return other === shared && one
      const [x, y] = [all.get(one), all.get(other)]
      return (x.floats === y.floats ? x.at > y.at : x.floats) && one
    }
    return { all, sheetAround, over }
  }

  /** Whether there is anything of its own to be seen of an element. */
  function draws(element, style) {
    if (!element.checkVisibility({ visibilityProperty: true, opacityProperty: true })) return false
    if (PICTURES.test(element.localName) || /^(input|textarea|select|progress|meter)$/.test(element.localName)) return true
    if (ink(style.backgroundColor)[3] > 0 || style.backgroundImage !== 'none' || style.boxShadow !== 'none') return true
    if (SIDES.some((side) => parseFloat(style.getPropertyValue(`border-${side}-width`)) > 0 && ink(style.getPropertyValue(`border-${side}-color`))[3] > 0)) return true
    return [...element.childNodes].some((node) => node.nodeType === Node.TEXT_NODE && node.data.trim())
  }

  const plateOf = (element, { why, seen, style }) => ({ layer: numberOf(element), name: naming(element), text: wordsOf(element, 60), why, z: style.zIndex === 'auto' ? '' : style.zIndex, box: seen })
  const large = (box) => box !== null && box.width > 1 && box.height > 1

  /** The page's sheets that are in sight, the lowest first, each with the parts of it that something is drawn in. */
  function stack(most) {
    const PARTS = 60
    const { all, sheetAround, over } = painting()
    const pane = { x: 0, y: 0, width: sight.width * sight.scale, height: sight.height * sight.scale }
    const plates = new Map()
    for (const [element, one] of all) {
      const seen = one.why === 'page' && element.ownerDocument === document ? pane : meet(one.seen, pane)
      if (!large(seen)) continue
      if (one.why && shown(element)) plates.set(element, { ...plateOf(element, one), box: seen, parts: one.why === 'page' ? [seen] : [], clear: false })
      const plate = plates.get(one.why ? element : sheetAround(element))
      if (!plate || plate.parts.length >= PARTS || !draws(element, one.style)) continue
      const held = plate.parts.some((part) => seen.x >= part.x && seen.y >= part.y && seen.x + seen.width <= part.x + part.width && seen.y + seen.height <= part.y + part.height)
      if (!held) plate.parts.push(seen)
    }
    const order = [...plates.keys()].sort((one, other) => (over(one, other) ? 1 : -1))
    watch()(document)
    return { plates: order.slice(-most).map((element) => ({ ...plates.get(element), within: numberOf(sheetAround(element) ?? element) })), left: Math.max(0, order.length - most) }
  }

  /** Which sheet the picked element is on, and what lies over it. */
  function overPicked() {
    const MOST = 20
    if (!picked?.isConnected) return { problem: 'missing' }
    if (!shown(picked)) return { problem: 'hidden' }
    const { all, sheetAround, over } = painting()
    const own = all.get(picked)
    if (!own) return { problem: 'busy' }
    const sheets = []
    for (let at = own.why ? picked : sheetAround(picked); at; at = sheetAround(at)) sheets.unshift({ ...plateOf(at, all.get(at)), share: 0, clear: false })
    const inIt = (element) => {
      for (let at = element; at; at = above(at)) if (at === picked) return true
      return false
    }
    const heads = new Map()
    for (const [element, one] of all) {
      const both = large(one.seen) && large(own.seen) ? meet(one.seen, own.seen) : null
      if (!large(both) || inIt(element) || !shown(element)) continue
      const head = over(element, picked)
      if (!head) continue
      // The boxes of words in a line reach over others that aren't behind them.
      if (head === element && !one.lifted && /^inline/.test(one.style.display)) continue
      const [drawn, taken] = [draws(element, one.style), one.style.pointerEvents !== 'none']
      if (!drawn && !taken) continue
      const share = (both.width * both.height) / (own.seen.width * own.seen.height)
      const before = heads.get(head)
      heads.set(head, { share: Math.max(share, before?.share ?? 0), clear: !drawn && (before?.clear ?? true) })
    }
    const order = [...heads.keys()].sort((one, other) => (over(one, other) ? -1 : 1))
    return { sheets, own: own.why !== '', over: order.slice(0, MOST).map((element) => ({ ...plateOf(element, all.get(element)), ...heads.get(element) })), left: Math.max(0, order.length - MOST) }
  }

  // What is marked on the page, for the window to draw over it. Finding it takes a while, and where it
  // is doesn't, so that is asked for again whenever the page moves.
  let marked = null

  function gather(kinds, touch, strict) {
    const all = []
    const walked = []
    if (['faint', 'small', 'headings'].some((kind) => kinds.includes(kind))) {
      const { findings, headings } = check(touch, strict, 1000)
      const at = (layer) => numbered.get(layer)?.deref()
      for (const { kind, layer, a, b, bad } of findings) {
        if (kinds.includes(kind) && (kind === 'faint' || kind === 'small')) all.push({ kind, element: at(layer), label: kind === 'faint' ? `${a}:1` : `${a} × ${b}`, bad })
      }
      if (kinds.includes('headings')) for (const { layer, level, skips } of headings) all.push({ kind: 'headings', element: at(layer), label: `h${level}`, bad: skips })
    } else watch()(document)
    if (['boxes', 'order', 'stacked'].some((kind) => kinds.includes(kind))) {
      const walk = (element) => {
        if (walked.length >= CHECKED) return
        walked.push(element)
        for (const kid of kidsOf(element)) walk(kid)
      }
      walk(document.documentElement)
    }
    if (kinds.includes('order')) {
      const stops = walked.filter((element) => element.tabIndex >= 0 && !/^i?frame$/.test(element.localName) && shown(element) && !element.closest(':disabled, [inert]'))
      const first = stops.filter(({ tabIndex }) => tabIndex > 0).sort((one, other) => one.tabIndex - other.tabIndex)
      for (const [i, element] of [...first, ...stops.filter(({ tabIndex }) => tabIndex === 0)].entries()) all.push({ kind: 'order', element, label: String(i + 1), bad: element.tabIndex > 0 })
    }
    if (kinds.includes('stacked')) {
      for (const element of walked) {
        const style = getComputedStyle(element)
        const why = sheeted(element, style)
        const z = style.zIndex === 'auto' ? '' : style.zIndex
        if ((!z && !why) || why === 'page') continue
        const idle = z !== '' && !heeds(element, style)
        all.push({ kind: 'stacked', element, label: idle ? `${z} does nothing` : z || (why === 'position' ? style.position : why), bad: idle })
      }
    }
    return { kinds: String(kinds), touch, strict, all: all.filter(({ element }) => element), boxes: kinds.includes('boxes') ? walked : [] }
  }

  /** Everything marked that is in sight. */
  function marks(kinds, touch, strict, anew) {
    const MOST = 2000
    if (anew || marked?.kinds !== String(kinds) || marked.touch !== touch || marked.strict !== strict) marked = kinds.length > 0 ? gather(kinds, touch, strict) : null
    const inSight = (element) => {
      if (!element.isConnected) return null
      const box = boxOf(element)
      return box.width > 0 && box.height > 0 && box.x < sight.width * sight.scale && box.y < sight.height * sight.scale && box.x + box.width > 0 && box.y + box.height > 0 ? box : null
    }
    const found = { boxes: [], marks: [] }
    for (const element of marked?.boxes ?? []) {
      const box = found.boxes.length < MOST && inSight(element)
      if (box) found.boxes.push(box)
    }
    for (const { kind, element, label, bad } of marked?.all ?? []) {
      const box = found.marks.length < MOST && inSight(element)
      if (box) found.marks.push({ kind, label, bad, box })
    }
    return found
  }

  /** Where the pane has come to, what the server answered, and whether it is a page at all. */
  function arrived() {
    const [way] = performance.getEntriesByType('navigation')
    return { address: location.href, status: way?.responseStatus ?? 0, page: /html/.test(document.contentType) }
  }

  /** Where the page's links go, each place once, and those that lead to no part of this page. */
  function links() {
    const MOST = 300
    const all = new Map()
    let left = 0
    const walk = (element) => {
      const href = /^(a|area)$/.test(element.localName) ? element.getAttribute('href')?.trim() : ''
      if (href) {
        let to
        try {
          to = new URL(href, element.baseURI)
        } catch {
          to = null // It isn't an address at all.
        }
        if (to === null || /^https?:$/.test(to.protocol)) {
          const own = element.ownerDocument
          const part = to?.hash ?? ''
          if (to) to.hash = ''
          const here = to && to.href === own.URL.replace(/#.*$/, '')
          // Pages that find their way by what follows the # have no part of that name.
          const name = part.slice(1)
          let plainly = name
          try {
            plainly = decodeURIComponent(name)
          } catch {
            // Then it is only looked for as it is.
          }
          const leads = !here || !name || name === 'top' || /^[!/]/.test(name) || own.getElementById(name) || own.getElementById(plainly) || own.getElementsByName(plainly).length > 0
          if (!here || !leads) {
            const address = to ? to.href + (here ? part : '') : href.slice(0, 500)
            if (all.has(address)) {
              if (all.get(address).layers.length < EACH) all.get(address).layers.push(numberOf(element))
            } else if (all.size >= MOST) left++
            else all.set(address, { address, problem: to === null ? 'address' : here ? 'part' : '', layers: [numberOf(element)], name: naming(element), text: wordsOf(element, 80) })
          }
        }
      }
      for (const kid of kidsOf(element)) walk(kid)
    }
    walk(document.documentElement)
    return { links: [...all.values()], left }
  }

  /** What a microdata element says, as HTML has it. */
  function saidBy(element) {
    if (element.matches('[itemscope]')) return itemOf(element)
    const [attribute, whole] = { META: ['content'], TIME: ['datetime'], DATA: ['value'], METER: ['value'], A: ['href', true], AREA: ['href', true], LINK: ['href', true], OBJECT: ['data', true], IMG: ['src', true], AUDIO: ['src', true], VIDEO: ['src', true], SOURCE: ['src', true], EMBED: ['src', true], IFRAME: ['src', true], TRACK: ['src', true] }[element.tagName] ?? []
    const value = attribute && element.getAttribute(attribute)
    if (value == null) return element.textContent.trim().slice(0, 500)
    return whole && URL.canParse(value, document.baseURI) ? new URL(value, document.baseURI).href : value
  }

  /** An item of microdata, written as JSON-LD would have it. One that holds itself ends there. */
  function itemOf(item, holders = []) {
    const made = { '@type': (item.getAttribute('itemtype') ?? '').trim().split(/\s+/).map((type) => type.split(/[/#]/).at(-1)).join(' ') }
    if (holders.includes(item) || holders.length > 8) return made
    const walk = (element) => {
      for (const name of (element.getAttribute('itemprop') ?? '').split(/\s+/).filter(Boolean)) {
        const value = element.matches('[itemscope]') ? itemOf(element, [...holders, item]) : saidBy(element)
        made[name] = name in made ? [made[name], value].flat() : value
      }
      if (!element.matches('[itemscope]')) for (const kid of element.children) walk(kid)
    }
    for (const kid of item.children) walk(kid)
    for (const id of (item.getAttribute('itemref') ?? '').split(/\s+/).filter(Boolean)) {
      const other = document.getElementById(id)
      if (other) walk(other)
    }
    return made
  }

  /** The structured data on the page, as it is written. */
  function structured() {
    const [MOST, LONGEST] = [50, 200_000]
    const scripts = [...document.scripts].filter(({ type }) => type.trim().toLowerCase().split(';')[0] === 'application/ld+json')
    const items = [...document.querySelectorAll('[itemscope]:not([itemprop])')]
    const all = [...scripts.map((script) => ({ from: 'JSON-LD', text: script.text })), ...items.slice(0, MOST).map((item) => ({ from: 'Microdata', text: JSON.stringify(itemOf(item)) }))]
    return all.slice(0, MOST).map(({ from, text }) => ({ from, text: text.slice(0, LONGEST), cut: text.length > LONGEST }))
  }

  /** The icon that the page has for a phone from Apple: the largest, or the last of those that don't say. */
  function touchIcon() {
    const side = (link) => parseInt(link.sizes.value, 10) || 0
    const [icon] = [...document.querySelectorAll('link[rel~="apple-touch-icon" i], link[rel~="apple-touch-icon-precomposed" i]')].reverse().sort((a, b) => side(b) - side(a))
    return { address: icon?.href.slice(0, 2000) ?? '', sizes: icon?.sizes.value ?? '' }
  }

  /** What the page says about itself to whoever shows a link to it. */
  function head() {
    const LONGEST = 2000
    const metas = new Map()
    for (const meta of document.querySelectorAll('meta[content]')) {
      // Both ways of naming one are in use for all of them.
      const name = (meta.getAttribute('property') || meta.getAttribute('name') || '').trim().toLowerCase()
      if (/^(description|robots|theme-color|og:(title|description|image|image:alt|url|site_name|type)|twitter:(card|title|description|image|image:alt))$/.test(name) && !metas.has(name)) metas.set(name, meta.content.trim().slice(0, LONGEST))
    }
    let picture = ''
    try {
      const wanted = metas.get('og:image') || metas.get('twitter:image')
      if (wanted) picture = new URL(wanted, document.baseURI).href
    } catch {
      // It isn't an address.
    }
    return {
      address: location.href,
      title: document.title.trim().slice(0, LONGEST),
      lang: document.documentElement.lang.trim().slice(0, 100),
      canonical: document.querySelector('link[rel~="canonical" i]')?.getAttribute('href')?.trim().slice(0, LONGEST) ?? '',
      metas: [...metas].map(([name, content]) => ({ name, content })),
      picture,
      rest: hash(JSON.stringify([structured(), document.querySelector('link[rel~="manifest" i]')?.href, touchIcon()])),
    }
  }

  // A page only hears of a drop where it said, while something was dragged over it, that it takes one.
  let landed = false
  addEventListener('drop', (event) => (landed ||= event.isTrusted), true)

  /** Whether something was dropped since this was last asked. What a frame is given, only the frame knows. */
  function hasLanded(x, y) {
    const did = landed || document.elementFromPoint(x + sight.offsetLeft, y + sight.offsetTop)?.localName === 'iframe'
    landed = false
    return did
  }

  // Filling a form in, to try it with. None of it is anyone's: example.com, the numbers with 555-01 in
  // them and the card number are set aside for this.
  const FIELDS = 'input, select, textarea'
  const PRESSED = /^(submit|button|reset|image|hidden)$/
  const TICKED = /^(checkbox|radio)$/

  /** Whether someone could fill a field in. One that only a robot would find is left alone. */
  function fillable(field) {
    if (field.matches(':disabled') || field.readOnly || PRESSED.test(field.type)) return false
    if (field.tabIndex < 0 && field.closest('[aria-hidden="true"]')) return false
    // Many pages hide the box itself, and draw their own beside its label.
    if (TICKED.test(field.type)) return shown(field) || [...(field.labels ?? [])].some(shown)
    const box = field.getBoundingClientRect()
    const view = field.ownerDocument.defaultView
    return shown(field) && field.checkVisibility({ opacityProperty: field.localName !== 'select' && field.type !== 'file' }) &&
      box.width > 2 && box.height > 2 && box.right + view.scrollX > 0 && box.bottom + view.scrollY > 0
  }

  /** The form that a field belongs to, out through the components that it is in. */
  function formOf(field) {
    for (let at = field; at; at = at.getRootNode().host) {
      const form = at.form ?? at.closest('form')
      if (form) return form
    }
    return null
  }

  /** The page's forms with the fields in them that can be filled in. Those in no form are together, under null. */
  function forms() {
    const all = new Map()
    let seen = 0
    const walk = (element) => {
      if (++seen > CHECKED) return
      if (element.matches(FIELDS) && fillable(element)) {
        const form = formOf(element)
        all.set(form, [...(all.get(form) ?? []), element])
      }
      for (const kid of kidsOf(element)) walk(kid)
    }
    walk(document.documentElement)
    return all
  }

  /** What a field is called, for people. */
  const titleOf = (field) => plain(field.labels?.[0]?.textContent || field.getAttribute('aria-label') || field.placeholder || field.name || field.id || field.type, 60)

  // What a field of text is for, by its names. The first that fits counts. Each has what is right, the
  // likeliest first, then something long or odd that is right too, and something wrong.
  const PHONES = ['+1 202 555 0143', '202-555-0143', '(202) 555-0143', '2025550143', '+12025550143', '555-0143']
  const MEANT = [
    [/e-?mail/, ['ada.sample@example.com'], 'a.very.long.name.that.goes.on.and.on+sample@a-long-name.of-a-long-name.example.com', 'ada.sample@'],
    [/\b(cc number|card ?(number|no)|credit ?card)\b/, ['4242 4242 4242 4242', '4242424242424242'], '', '4242 4242 4242 4241'],
    [/\b(cc csc|cvc|cvv|csc|security code)\b/, ['123', '1234'], '', '1'],
    [/\b(cc exp month|exp\w* month)\b/, ['12'], '', '13'],
    [/\b(cc exp year|exp\w* year)\b/, ['2030', '30'], '', '2001'],
    [/\b(cc exp|expiry|expiration|expires)\b/, ['12/30', '12/2030', '12 / 30', '1230'], '', '13/01'],
    [/\biban\b/, ['GB82 WEST 1234 5698 7654 32', 'GB82WEST12345698765432'], '', 'GB00 WEST 1234'],
    [/\b(post(al)? ?code|zip|plz)\b/, ['12345', 'SW1A 1AA', '1234', '123456', 'K1A 0B6'], '', '?'],
    [/\b(birth\w*|bday|dob)\b.*\byear\b/, ['1990'], '', '2990'],
    [/\b(birth\w*|bday|dob)\b.*\bmonth\b/, ['5', '05'], '', '13'],
    [/\b(birth ?day|birth\w*|bday|dob)\b/, ['1990-05-17', '17/05/1990', '05/17/1990', '17', '17.05.1990'], '', '1990-02-31'],
    [/\b(tel|phone|mobile|fax)\b/, PHONES, '+1 202 555 0143 ext. 98765', 'call me'],
    [/\b(url|web ?site|home ?page|link)\b/, ['https://example.com/', 'example.com'], `https://example.com/${'a-long-path/'.repeat(12)}?name=sample&note=%E8%A6%8B`, 'https//example'],
    [/\b(one time code|otp|verification|passcode|pin)\b/, ['123456', '1234'], '', '1'],
    [/\b(given|first|fore) ?name\b/, ['Ada'], 'Zo\u00eb-Ana\u00efs Marie-Th\u00e9r\u00e8se', ''],
    [/\b(family|last|sur) ?name\b/, ['Sample'], "O'Connor-\u00d1and\u00fa van der \u00d8sterg\u00e5rd", ''],
    [/\b(user ?name|nick ?name|login|handle)\b/, ['ada.sample', 'adasample', 'ada_sample'], '', 'a b'],
    [/\b(company|organi[sz]ation|business|employer)\b/, ['Example Bakery'], 'Br\u00f6tchen, Brioche & Daughters (Example) Trading Company, Inc.', ''],
    [/\b(house|street|building) (number|no)\b/, ['12'], '', ''],
    [/\b(address ?(line ?)?[23]|line ?2|apartment|apt|suite|unit)\b/, ['Flat 2'], '', ''],
    [/\b(street|address ?(line ?)?1?)\b/, ['1 Example Street'], '12345\u00bd Llanfairpwllgwyngyllgogerychwyrndrobwllllantysiliogogogoch Road, Building C, Floor 14', ''],
    [/\b(city|town|locality)\b/, ['Springfield'], 'Llanfairpwllgwyngyllgogerychwyrndrobwllllantysiliogogogoch', ''],
    [/\b(state|region|province|county)\b/, ['New York', 'NY'], '', ''],
    [/\bcountry\b/, ['United States', 'US', 'USA'], 'United Kingdom of Great Britain and Northern Ireland', ''],
    [/\b(amount|price|quantity|qty|age|count|number of|how many)\b/, ['2', '20', '2.00'], '', '-1'],
    [/\b(full ?name|name)\b/, ['Ada Sample'], "Zo\u00eb-Ana\u00efs O'Connor-\u00d1and\u00fa van der \u00d8sterg\u00e5rd \u738b\u5c0f\u660e", ''],
  ]
  const ODD = 'Cr\u00e8me br\u00fbl\u00e9e & a friend\'s "sample" <b>not bold</b> \u898b\u672c \u0645\u0631\u062d\u0628\u0627 \u{1f35e} Donaudampfschifffahrtselektrizit\u00e4tenhauptbetriebswerkbauunterbeamtengesellschaft '
  // Tried in turn for a field that only takes what looks a certain way.
  const SHAPES = ['Sample', 'sample', 'SAMPLE', '1234', '12345', '123456', '12345678', '1234567890', '12', '1', 'ABC', 'abc', 'A', 'a', 'Abc123', 'ABC123', 'AB-123', 'AB-1234', 'ABC-123', '123-45-6789', '12:30', '2026-12-24', '1.50']
  const UNITS = { number: 1, date: 864e5, week: 6048e5, month: 1, time: 6e4, 'datetime-local': 6e4 }

  /** What a field is for, in the words that name it. */
  const hintsOf = (field) => [field.getAttribute('autocomplete'), field.name, field.id, field.labels?.[0]?.textContent, field.getAttribute('aria-label'), field.placeholder]
    .join(' ').replace(/([a-z])([A-Z])/g, '$1 $2').replace(/[^\p{L}\p{N}]+/gu, ' ').toLowerCase()

  /**
   * What is put in a field that is typed in or picked from, or undefined if it stays as it is. `kind` is
   * "right", "awkward", "wrong" or "empty", `day` a day to come, and `again` says that there is a password before this one.
   */
  function madeFor(field, kind, day, again) {
    if (kind === 'empty') return /^(color|range)$/.test(field.type) ? undefined : ''
    const { type, min, max } = field
    const trial = field.cloneNode()
    const fits = (text) => {
      trial.value = text
      if (text === '' || trial.value === '') return false
      if (field.maxLength >= 0 && text.length > field.maxLength || field.minLength > 0 && text.length < field.minLength) return false
      return trial.validity.valid
    }
    const shorten = (text) => (field.maxLength >= 0 ? text.slice(0, field.maxLength) : text)
    const beside = (edge, steps) => {
      trial.value = edge
      const at = trial.valueAsNumber
      if (edge === '' || Number.isNaN(at)) return ''
      trial.valueAsNumber = at + steps * UNITS[type]
      return trial.value
    }
    if (type === 'color') return kind === 'wrong' ? undefined : '#c4005f'
    if (type === 'range') return kind === 'wrong' ? undefined : kind === 'awkward' ? max || '100' : String((Number(min || 0) + Number(max || 100)) / 2)
    const hints = hintsOf(field)
    if (UNITS[type]) {
      const born = /\b(birth\w*|bday|dob)\b/.test(hints)
      const usual = {
        number: ['2', '1', '10', '100', '0'], date: [...(born ? ['1990-05-17'] : []), day], month: [day.slice(0, 7)], week: [`${day.slice(0, 4)}-W50`],
        time: ['09:30', '12:00'], 'datetime-local': [`${day}T09:30`],
      }[type]
      const far = { number: ['999999999', '1000000'], date: born ? ['1900-01-01'] : ['2099-12-31'], month: ['2099-12'], week: ['2099-W50'], time: ['23:59'], 'datetime-local': ['2099-12-31T23:59'] }[type]
      if (kind === 'wrong') return beside(max, 1) || beside(min, -1) || (type === 'date' ? (born ? day : '1900-01-01') : type === 'number' ? '-1' : '')
      return [...(kind === 'awkward' ? [max, ...far] : []), ...usual, min, max, beside(min, 1), beside(max, -1)].find(fits) ?? usual[0]
    }
    if (type === 'password') {
      if (kind === 'wrong') return again ? 'b' : 'a'
      const all = ['Sample-Pass-2026!', 'Sample2026', '123456', '1234']
      return [...(kind === 'awkward' ? [`Cr\u00e8me br\u00fbl\u00e9e \u898b\u672c 1! ${'long '.repeat(9)}`.trim()] : []), ...all].find(fits) ?? shorten(all[0])
    }
    const typed = { email: 'email', tel: 'phone', url: 'url' }[type]
    const [, right, odd, wrong] = MEANT.find(([names]) => names.test(typed ?? hints)) ?? [undefined, [], '', '']
    const long = field.localName === 'textarea'
    if (kind === 'wrong') return shorten(wrong || (field.minLength > 1 ? 'x' : field.pattern ? '?' : ''))
    if (kind === 'awkward') {
      const most = Math.min(field.maxLength >= 0 ? field.maxLength : Infinity, long ? 3000 : 300)
      // Never half of a character that takes two.
      const all = right.length > 0 ? (odd ? [odd, shorten(odd)] : []) : [ODD.repeat(Math.ceil(most / ODD.length)).slice(0, most).replace(/[\ud800-\udbff]$/, '').trimEnd()]
      const found = all.find(fits)
      if (found) return found
    }
    const listed = [...(field.list?.options ?? [])].map(({ value }) => value).slice(0, 5)
    const usual = long ? ['This is a sample message. It was made to try a form with.\nIt has two lines.'] : type === 'search' ? ['sample'] : right.length > 0 ? right : ['Sample']
    const padded = field.minLength > 0 ? [`${usual[0]} `.repeat(Math.ceil(field.minLength / usual[0].length)).slice(0, Math.max(field.minLength, usual[0].length))] : []
    return [...listed, ...usual, ...padded, ...SHAPES].find(fits) ?? shorten(usual[0])
  }

  /** Which options of a drop-down are chosen, by their numbers, or undefined if it stays as it is. */
  function picksOf(select, kind) {
    const all = [...select.options]
    const offers = all.filter((option) => !option.disabled && !option.parentElement.disabled && option.value !== '')
    if (kind === 'wrong' || kind === 'empty') return select.multiple ? [] : all.filter((option) => option.value === '').slice(0, 1).map(({ index }) => index)
    if (kind === 'awkward') offers.sort((one, other) => other.label.length - one.label.length)
    return offers.slice(0, select.multiple ? 2 : 1).map(({ index }) => index)
  }

  /** Puts something in a field as if it had been typed there, and left. It says whether there was anything to do. */
  function putIn(field, kind, day, again) {
    if (field.localName === 'select') {
      const picks = picksOf(field, kind)
      if (picks.length === 0 && !field.multiple) return
      for (const option of field.options) option.selected = picks.includes(option.index)
    } else {
      const text = madeFor(field, kind, day, again)
      if (text === undefined) return
      field.value = text
    }
    field.dispatchEvent(new InputEvent('input', { bubbles: true, composed: true, inputType: 'insertReplacementText' }))
    field.dispatchEvent(new Event('change', { bubbles: true }))
    // Many pages only say what is wrong once a field is left.
    field.dispatchEvent(new FocusEvent('blur', { composed: true }))
    field.dispatchEvent(new FocusEvent('focusout', { bubbles: true, composed: true }))
  }

  let own = null
  /** Describes the form that is to be filled in: the one that has focus, or else the largest. */
  function describeForm() {
    const all = forms()
    if (all.size === 0) return { problem: 'none' }
    const has = focused()?.at(-1)?.element
    const used = has?.matches(FIELDS) ? formOf(has) : undefined
    const typedFields = (fields) => fields.filter(({ type }) => !TICKED.test(type)).length
    own = used !== undefined && all.has(used) ? used
      : [...all].reduce((best, one) => (typedFields(one[1]) - typedFields(best[1]) || one[1].length - best[1].length) > 0 ? one : best)[0]
    return { form: own && { steps: rootsOf(own).map(({ root, element }) => describeIn(root, element)) } }
  }

  /** Fills in the form that was described, by this page if `here`, or the fields that are in none if that is null. */
  async function fill(wanted, kind, day, here) {
    let form = here ? own : null
    if (wanted && !here) {
      const found = afresh(locate)(wanted, false)
      if (found.problem) return { problem: found.problem }
      form = found.element
    }
    const done = new Set()
    // What is chosen in one field may bring others, or draw the form anew.
    for (let turn = 0; turn < 4; turn++) {
      const left = (forms().get(form) ?? []).filter((field) => !done.has(field))
      if (left.length === 0) break
      const groups = new Set()
      let secret = false
      for (const field of left) {
        done.add(field)
        if (!field.isConnected || field.type === 'file') continue
        if (TICKED.test(field.type)) {
          let on = kind === 'right' || kind === 'awkward'
          if (field.type === 'radio') {
            on &&= !groups.has(field.name)
            groups.add(field.name)
          }
          if (field.checked === on) continue
          // Pressing a radio button never takes its dot away.
          if (field.type === 'checkbox' || on) field.click()
          else {
            field.checked = false
            field.dispatchEvent(new Event('change', { bubbles: true }))
          }
          continue
        }
        putIn(field, kind, day, secret)
        secret ||= field.type === 'password'
      }
      await drawn()
      await new Promise((go) => setTimeout(go, 50))
    }
    const now = forms().get(form) ?? []
    if (now.length === 0) return { problem: 'missing' }
    const files = now.filter(({ type }) => type === 'file')
    const filled = now.filter(({ type }) => type !== 'file')
    const refused = kind === 'right' || kind === 'awkward' ? filled.filter(({ validity }) => !validity.valid).map(titleOf) : []
    return { fields: filled.length, files: files.length, refused: [...new Set(refused)].slice(0, 20) }
  }

  globalThis.panesthesia = {
    hasLanded,
    describeForm: afresh(describeForm),
    fill,
    describe: afresh(describe),
    find: afresh(patiently(find)),
    scrolledByTouch: () => taken,
    meantByTouch: () => meant,
    describeFocus: afresh(describeFocus),
    focus: afresh(patiently(focus)),
    scrollToPlace: afresh(patiently(scrollToPlace)),
    putHere,
    lookForOpened: afresh(lookForOpened),
    describeAsked: afresh(describeAsked),
    choose: afresh(patiently(choose)),
    read,
    bring,
    shows,
    handle: afresh(handle),
    wind,
    tellPlace: afresh(tellPlace),
    dress,
    adorn: afresh(adorn),
    tryRule,
    wordsOfPicked: afresh(wordsOfPicked),
    turn,
    strain,
    wantsRoom,
    uncover,
    leave,
    sideways,
    speed,
    markup,
    stored,
    storedValue,
    store,
    unstore,
    head,
    structured,
    touchIcon,
    framed,
    pose,
    restyle,
    check: afresh(check),
    links,
    arrived,
    stack: afresh(stack),
    overPicked: afresh(overPicked),
    holding: afresh(holding),
    marks: afresh(marks),
    pointAt: afresh(pointAt),
    pointLayer: afresh(pointLayer),
    hold,
    pointLogged: afresh(pointLogged),
    layers: afresh(layers),
    thePicked: () => (picked?.isConnected ? picked : null),
    shapeOf: afresh(shapeOf),
    pickedNow: afresh(pickedNow),
    pointNoted: afresh(pointNoted),
    site: () => location.origin,
  }
})()
