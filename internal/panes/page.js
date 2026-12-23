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
  }
})()
