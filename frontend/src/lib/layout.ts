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

/** How large the panes are together, wrapped to the width there is, or all in one row. */
export function pack(panes: Size[], zoom: number, room: number, row: boolean): Size {
  let x = 0
  let tallest = 0
  const all = { width: 0, height: 0 }
  for (const pane of panes) {
    const width = across(pane, zoom)
    if (!row && x > 0 && x + width > room) {
      all.height += tallest
      x = tallest = 0
    }
    all.width = Math.max(all.width, x + width)
    tallest = Math.max(tallest, CAPTION + Math.round(pane.height * zoom) + BELOW)
    x += width + GAP
  }
  return { width: all.width, height: all.height + tallest }
}

/** The zooms that the buttons step through. */
export const LEAST = 0.1
export const MOST = 2

/** The largest zoom, up to full size, at which every pane is in sight. */
export function fit(panes: Size[], room: Size, row: boolean): number {
  for (let zoom = 100; zoom > LEAST * 100; zoom--) {
    const all = pack(panes, zoom / 100, room.width, row)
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
