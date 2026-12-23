// Runs in every page a pane opens, and in its frames, in a world of its own: it shares the page's
// elements and events, and the page can see neither it nor `report`.
(() => {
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

  /** Describes what is at a point, so that another pane can find its own. */
  function describe(x, y) {
    const hit = through(x, y)
    if (!hit) return null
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

  /**
   * Finds what was described, and a point where a press would land on it. With `reach`, it is
   * scrolled into sight first. Otherwise `problem` says why there is none: "missing", "hidden",
   * "away" (out of sight) or "covered".
   */
  function find(wanted, reach) {
    const { element, left, top, problem } = locate(wanted, reach)
    if (problem) return { problem }
    // The same place in it first, as for a slider. Then others, because a line of text that wraps
    // leaves some of its box empty.
    const points = [[wanted.across, wanted.down], [0.5, 0.5], [0.1, 0.5], [0.5, 0.1], [0.9, 0.9], [0.02, 0.1]]
    const acts = acting(element)
    // A landmark holds much that isn't it, so only its own bare ground will do.
    const bare = wanted.steps.at(-1).landmark
    const aim = () => {
      let sighted = false
      for (const box of [element.getBoundingClientRect(), ...element.getClientRects()]) {
        const spots = points.map(([across, down]) => [box.width * across, box.height * down])
        spots.splice(1, 0, [wanted.right, wanted.below])
        for (const [right, below] of spots) {
          if (right > box.width || below > box.height) continue
          const x = left + box.left + right
          const y = top + box.top + below
          if (x < 0 || y < 0 || x >= innerWidth || y >= innerHeight) continue
          sighted = true
          const hit = through(x, y)?.roots.at(-1).element
          if (hit === element || (!bare && hit && element.contains(hit) && acting(hit) === acts)) return { x, y }
        }
      }
      return { problem: sighted ? 'covered' : 'away' }
    }
    let answer = aim()
    if (answer.problem && reach) {
      element.scrollIntoView({ block: 'center', inline: 'nearest', behavior: 'instant' })
      answer = aim()
    }
    return answer
  }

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
    { from: 'top', size: 'height', length: 'clientHeight', whole: 'scrollHeight', at: 'scrollTop', border: 'clientTop' },
    { from: 'left', size: 'width', length: 'clientWidth', whole: 'scrollWidth', at: 'scrollLeft', border: 'clientLeft' },
  ]

  /** Where what a scroller shows begins, and how much there is of it. */
  function view(scroller, axis) {
    const start = scroller === document.scrollingElement ? 0 : scroller.getBoundingClientRect()[axis.from] + scroller[axis.border]
    return { start, length: scroller[axis.length], most: scroller[axis.whole] - scroller[axis.length] }
  }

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
      const { start, most } = view(scroller, axis)
      const at = Math.abs(scroller[axis.at])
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
    aim(scroller, wanted)
    placed.set(scroller, [scroller.scrollTop, scroller.scrollLeft])
    return {}
  }

  function aim(scroller, wanted) {
    const to = {}
    for (const [i, axis] of AXES.entries()) {
      const goal = wanted.axes[i]
      const { start, most } = view(scroller, axis)
      if (!goal || most < 1) continue
      const direction = scroller[axis.at] < 0 || (axis.from === 'left' && getComputedStyle(scroller).direction === 'rtl') ? -1 : 1
      to[axis.from] = direction * goal.share * most
      if (goal.end) continue
      // A sticky header may be taller here, or not be here at all.
      const edge = start + cover(looker(scroller, axis), view(scroller, axis).length)
      for (const anchor of goal.anchors) {
        const element = findIn(document, anchor.step)
        if (!element || !shown(element) || !scroller.contains(element)) continue
        const box = element.getBoundingClientRect()
        to[axis.from] = scroller[axis.at] + box[axis.from] + box[axis.size] * anchor.through - edge - anchor.beyond
        break
      }
    }
    scroller.scrollTo({ ...to, behavior: 'instant' })
  }

  if (window === top) {
    const scrolled = new Set()
    const tell = afresh(() => {
      for (const scroller of scrolled) {
        const [top, left] = placed.get(scroller) ?? []
        if (scroller.isConnected && (scroller.scrollTop !== top || scroller.scrollLeft !== left)) {
          placed.delete(scroller)
          report(JSON.stringify({ scrolled: place(scroller) }))
        }
      }
      scrolled.clear()
    })
    addEventListener(
      'scroll',
      ({ target }) => {
        if (scrolled.size === 0) requestAnimationFrame(tell)
        scrolled.add(target === document ? document.scrollingElement : target)
      },
      { capture: true, passive: true },
    )
  }

  // A page that is still loading may have it in a moment.
  const patiently = (work) => (...given) => {
    const answer = work(...given)
    if (answer.problem) answer.loading = document.readyState !== 'complete'
    return answer
  }

  globalThis.panesthesia = {
    describe: afresh(describe),
    find: afresh(patiently(find)),
    describeFocus: afresh(describeFocus),
    focus: afresh(patiently(focus)),
    scrollToPlace: afresh(patiently(scrollToPlace)),
  }
})()
