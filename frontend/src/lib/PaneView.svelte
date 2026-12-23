<script lang="ts">
  import { devicePixelRatio } from 'svelte/reactivity/window'
  import { Service as Panes, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { painter, type Picture } from './frames'
  import { newestOnly, paneEvent, pointerQueue } from './pointer'

  interface Props {
    pane: Pane
    /** How large the pane is drawn: 1 is a CSS pixel of the page for each one of the window. */
    zoom: number
    /** Asks for this pane's pictures. What it returns stops them. */
    pictures: (pane: number, show: (picture: Picture) => void) => () => void
  }

  const { pane, zoom, pictures }: Props = $props()

  let canvas: HTMLCanvasElement
  let inSight = $state(false)

  $effect(() => {
    const paint = painter(canvas)
    return pictures(pane.id, (picture) => void paint(picture.data))
  })

  $effect(() => {
    const observer = new IntersectionObserver((entries) => {
      inSight = entries.at(-1)?.isIntersecting ?? false
    })
    observer.observe(canvas)
    return () => observer.disconnect()
  })

  // The pane is drawn over a whole number of the screen's own pixels. A picture stretched by even
  // half of one is blurred.
  const density = $derived(devicePixelRatio.current ?? 1)
  const pixels = $derived({ width: Math.round(pane.width * zoom * density), height: Math.round(pane.height * zoom * density) })

  // The browser makes pictures for the size they are drawn, and none for a pane out of sight.
  const show = $derived.by(() => {
    const id = pane.id
    return newestOnly(({ width, height, density }: { width: number; height: number; density: number }) => Panes.Show(id, width, height, density))
  })
  $effect(() => {
    show(inSight ? { ...pixels, density } : { width: 0, height: 0, density })
  })

  const point = $derived.by(() => {
    const id = pane.id
    return pointerQueue((events) => Panes.Point(id, events))
  })
  let clicks = 1

  function pass(kind: string, event: MouseEvent) {
    const passed = paneEvent(kind, event, canvas, pane.width, pane.height)
    if (kind === 'press' || kind === 'release') passed.clicks = clicks
    point(passed)
  }

  let pressed = { at: 0, x: 0, y: 0, button: -1 }

  function press(event: PointerEvent) {
    event.preventDefault()
    // The pointer stays with the pane while a button is down, so a drag can leave it and return.
    canvas.setPointerCapture(event.pointerId)
    const again =
      event.timeStamp - pressed.at < 500 &&
      event.button === pressed.button &&
      Math.hypot(event.clientX - pressed.x, event.clientY - pressed.y) < 5
    clicks = again ? clicks + 1 : 1
    pressed = { at: event.timeStamp, x: event.clientX, y: event.clientY, button: event.button }
    pass('press', event)
  }

  function wheel(event: WheelEvent) {
    event.preventDefault()
    pass('wheel', event)
  }
</script>

<figure style:width="{pixels.width / density}px">
  <figcaption>{pane.width} × {pane.height}</figcaption>
  <canvas
    bind:this={canvas}
    width="1"
    height="1"
    style:height="{pixels.height / density}px"
    aria-label="The page at {pane.width} by {pane.height}"
    onpointermove={(event) => pass('move', event)}
    onpointerdown={press}
    onpointerup={(event) => pass('release', event)}
    onwheel={wheel}
    oncontextmenu={(event) => event.preventDefault()}
  ></canvas>
</figure>

<style>
  figure {
    flex: none;
    margin: 0;
  }

  figcaption {
    padding-block: 0.25rem;
    font-size: 0.8125rem;
    /* A whole number of pixels, so that the canvas below starts on one. Text drawn across two
       half pixels is blurred. */
    line-height: 1.25rem;
  }

  canvas {
    display: block;
    width: 100%;
    background: #fff;
    touch-action: none;
  }
</style>
