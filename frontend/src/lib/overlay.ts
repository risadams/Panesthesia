/** What the window lays over a pane to compare its page with a design. The page never knows of it. */

export interface Picture {
  name: string
  width: number
  height: number
  bitmap: ImageBitmap
}

/** All of it is in the page's pixels. */
export interface Laid {
  picture?: Picture
  /** Where the picture's corner is, and how wide it is drawn. */
  x: number
  y: number
  width: number
  /** From 0 to 100. */
  strength: number
  difference: boolean
  grid?: Grid
  guides: Guide[]
}

export interface Grid {
  columns: number
  gutter: number
  margin: number
  /** How wide all of it gets, or 0 for as wide as there is room. */
  most: number
}

export interface Guide {
  /** Whether it goes down the page, or across it. */
  down: boolean
  at: number
}

export const nothing = (): Laid => ({ x: 0, y: 0, width: 0, strength: 50, difference: false, guides: [] })
export const isNothing = (laid?: Laid) => !laid || (!laid.picture && !laid.grid && laid.guides.length === 0)

export const usualGrid = (pane: number): Grid => (pane < 600 ? { columns: 4, gutter: 16, margin: 16, most: 0 } : pane < 1000 ? { columns: 8, gutter: 24, margin: 24, most: 0 } : { columns: 12, gutter: 24, margin: 24, most: 1200 })

/** Where the columns are in a pane, in the middle of it. None if there is no room for them. */
export function columns({ columns, gutter, margin, most }: Grid, pane: number): { x: number; width: number }[] {
  const all = Math.min(pane - 2 * margin, most || Infinity)
  const width = (all - gutter * (columns - 1)) / columns
  if (!(width > 0)) return []
  return Array.from({ length: columns }, (_, i) => ({ x: (pane - all) / 2 + i * (width + gutter), width }))
}

/** What is typed in a field for a number, within limits. Undefined if it is none yet. */
export function number(typed: string, least: number, most: number): number | undefined {
  const value = Number(typed)
  return typed.trim() && Number.isFinite(value) ? Math.min(most, Math.max(least, value)) : undefined
}

/** A file that somebody chose, as a picture. Only the window reads it. */
export async function readPicture(file: File): Promise<Picture> {
  try {
    const bitmap = await createImageBitmap(file)
    return { name: file.name, width: bitmap.width, height: bitmap.height, bitmap }
  } catch {
    throw new Error("that isn't a picture that can be read. Use a PNG, JPEG or WebP")
  }
}
