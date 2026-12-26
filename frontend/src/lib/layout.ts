/** How the panes lie on the canvas. Each length is a multiple of 4, so that at any scale the
 *  system uses, a pane starts on one of the screen's own pixels. Text drawn across two is blurred. */
export const EDGE = 24
export const GAP = 24
/** The room above a pane for its caption and its ruler, and below it for the next one. */
export const CAPTION = 52
export const BELOW = 20
/** The narrowest that a pane's caption can be, and the narrowest with room for its buttons too. */
export const NARROWEST = 116
export const ROOMY = 204

export interface Size {
  width: number
  height: number
}

/** How wide a pane and its caption are. */
export const across = (pane: Size, zoom: number) => Math.max(NARROWEST, Math.round(pane.width * zoom))

/** Where a pane begins on the canvas. */
export interface Spot {
  x: number
  y: number
}

/** Where the panes are when they are wrapped to the width there is, or all in one row. */
export function lie(panes: Size[], zoom: number, room: number, row: boolean): Size & { spots: Spot[] } {
  let x = 0
  let tallest = 0
  const all = { width: 0, height: 0 }
  const spots: Spot[] = []
  for (const pane of panes) {
    const width = across(pane, zoom)
    if (!row && x > 0 && x + width > room) {
      all.height += tallest
      x = tallest = 0
    }
    spots.push({ x, y: all.height })
    all.width = Math.max(all.width, x + width)
    tallest = Math.max(tallest, CAPTION + Math.round(pane.height * zoom) + BELOW)
    x += width + GAP
  }
  return { width: all.width, height: all.height + tallest, spots }
}

/** How large they are together then. */
export function pack(panes: Size[], zoom: number, room: number, row: boolean): Size {
  const { width, height } = lie(panes, zoom, room, row)
  return { width, height }
}

/** As far as a pane can be put, in its page's pixels. */
export const FARTHEST = 20_000

/** Where a pane was put, in its page's pixels, if it was. */
export function spotOf({ spot }: { spot?: string }): Spot | undefined {
  const [, x, y] = /^(\d{1,5}),(\d{1,5})$/.exec(spot ?? '') ?? []
  return x === undefined ? undefined : { x: Number(x), y: Number(y) }
}

export function written({ x, y }: Spot): string {
  const within = (at: number) => Math.min(FARTHEST, Math.max(0, Math.round(at)))
  return `${within(x)},${within(y)}`
}

/** Where all of them are when they lie freely. One that was put nowhere goes to the right of the rest. */
export function spread(panes: (Size & { spot?: string })[]): Spot[] {
  const spots = panes.map(spotOf)
  let right = Math.max(0, ...panes.map(({ width }, i) => (spots[i] ? spots[i].x + width + 2 * GAP : 0)))
  return panes.map(({ width }, i) => {
    if (spots[i]) return spots[i]
    const x = right
    right += width + 2 * GAP
    return { x, y: 0 }
  })
}

/** Where a spot is on the canvas, on one of the screen's own pixels. */
export const drawn = ({ x, y }: Spot, zoom: number): Spot => ({ x: Math.floor((x * zoom) / 4) * 4, y: Math.floor((y * zoom) / 4) * 4 })

/** How far the panes reach when they lie freely. */
export function reach(panes: Size[], spots: Spot[], zoom: number): Size {
  const ends = panes.map((pane, i) => {
    const { x, y } = drawn(spots[i], zoom)
    return { width: x + across(pane, zoom), height: y + CAPTION + Math.round(pane.height * zoom) + BELOW }
  })
  return { width: Math.max(0, ...ends.map(({ width }) => width)), height: Math.max(0, ...ends.map(({ height }) => height)) }
}

/** The zooms that the buttons step through. */
export const LEAST = 0.1
export const MOST = 2

/** The largest zoom, up to full size, at which every pane is in sight. */
export const fit = (panes: Size[], room: Size, row: boolean) => fitting(room, (zoom) => pack(panes, zoom, room.width, row))

/** The same for whatever is this large at a zoom. */
export function fitting(room: Size, size: (zoom: number) => Size): number {
  for (let zoom = 100; zoom > LEAST * 100; zoom--) {
    const all = size(zoom / 100)
    if (all.width <= room.width && all.height <= room.height) return zoom / 100
  }
  return LEAST
}

/** The next zoom up or down, in steps of ten. */
export function step(zoom: number, up: boolean): number {
  const tens = Math.round(zoom * 100) / 10
  return Math.min(MOST, Math.max(LEAST, (up ? Math.floor(tens) + 1 : Math.ceil(tens) - 1) / 10))
}

/** The size a pane is given while it has the whole canvas, and how large that is drawn. */
export function focused(pane: Size, room: Size, keep: boolean): Size & { zoom: number } {
  if (!keep) return { ...room, zoom: 1 }
  const zoom = Math.min(1, room.width / pane.width)
  return { width: pane.width, height: Math.floor(room.height / zoom), zoom }
}
