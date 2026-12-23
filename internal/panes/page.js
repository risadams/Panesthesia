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
})()
