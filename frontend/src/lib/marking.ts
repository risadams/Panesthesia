/** What is drawn on a picture before it is shown to somebody. */
export type Kind = 'arrow' | 'box' | 'words' | 'blur'

export interface Mark {
  kind: Kind
  /** Where it starts, and how far it goes from there, in the page's pixels. An arrow points to its end. */
  x: number
  y: number
  width: number
  height: number
  text: string
}

export interface Size {
  width: number
  height: number
}

// They are for any page, and leave with the picture. So they don't change with the window.
const ROSE = '#cb0162'
const PAPER = '#faf6ef'
const FONT = "500 18px 'Fraunces Variable', Georgia, serif"
/** How large a square of a blurred part comes from one colour. Text of a usual size has none left. */
const SQUARE = 14

const clamp = (value: number, least: number, most: number) => Math.min(Math.max(value, least), Math.max(least, most))

/** The part of a picture that a mark covers, whichever way it was drawn. */
export function covered({ x, y, width, height }: Mark, { width: wide, height: tall }: Size) {
  const [left, top] = [clamp(Math.min(x, x + width), 0, wide), clamp(Math.min(y, y + height), 0, tall)]
  return { x: left, y: top, width: clamp(Math.max(x, x + width), 0, wide) - left, height: clamp(Math.max(y, y + height), 0, tall) - top }
}

/** A new mark in the middle of a picture, for whoever has no pointer. */
export function centred(kind: Kind, { width, height }: Size): Mark {
  const [w, h] = [Math.min(120, width / 2), Math.min(80, height / 2)]
  return { kind, x: (width - w) / 2, y: (height - h) / 2, width: w, height: h, text: kind === 'words' ? 'Look here' : '' }
}

/** A mark after a key: the arrows move it, and with Shift they size it. Undefined if the key is another's. */
export function nudged(mark: Mark, key: string, sizes: boolean, { width, height }: Size): Mark | undefined {
  const step = { ArrowLeft: [-8, 0], ArrowRight: [8, 0], ArrowUp: [0, -8], ArrowDown: [0, 8] }[key]
  if (!step) return undefined
  if (sizes) return { ...mark, width: clamp(mark.width + step[0], -mark.x, width - mark.x), height: clamp(mark.height + step[1], -mark.y, height - mark.y) }
  return { ...mark, x: clamp(mark.x + step[0], 0, width), y: clamp(mark.y + step[1], 0, height) }
}

/** Whether a mark is large enough to have been meant. */
export const meant = ({ kind, width, height }: Mark) => kind === 'words' || Math.hypot(width, height) >= 6

/** The barbs of an arrow: how far each is from its point. */
export function barbs({ width, height }: Mark): [number, number][] {
  const back = Math.atan2(height, width) + Math.PI
  const long = Math.min(18, Math.hypot(width, height) / 2)
  return [back - 0.5, back + 0.5].map((way) => [Math.cos(way) * long, Math.sin(way) * long])
}

function canvasOf(width: number, height: number) {
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const context = canvas.getContext('2d')
  if (!context) throw new Error("the window can't draw a picture")
  return { canvas, context }
}

/** Draws a part again from one colour for each square. What was there can't be had back from it. */
function blur(context: CanvasRenderingContext2D, area: Size & { x: number; y: number }, density: number) {
  const [x, y] = [Math.floor(area.x * density), Math.floor(area.y * density)]
  const [width, height] = [Math.ceil(area.width * density), Math.ceil(area.height * density)]
  if (width < 1 || height < 1) return
  let from: CanvasImageSource = context.canvas
  let [fromX, fromY, wide, tall] = [x, y, width, height]
  const [across, down] = [Math.max(1, Math.ceil(area.width / SQUARE)), Math.max(1, Math.ceil(area.height / SQUARE))]
  // By halves, so that every pixel counts.
  do {
    const [nextWide, nextTall] = [Math.max(across, Math.ceil(wide / 2)), Math.max(down, Math.ceil(tall / 2))]
    const smaller = canvasOf(nextWide, nextTall)
    smaller.context.drawImage(from, fromX, fromY, wide, tall, 0, 0, nextWide, nextTall)
    ;[from, fromX, fromY, wide, tall] = [smaller.canvas, 0, 0, nextWide, nextTall]
  } while (wide > across || tall > down)
  // What was there would show through a picture that is see-through.
  context.clearRect(x, y, width, height)
  context.imageSmoothingEnabled = false
  context.drawImage(from, 0, 0, wide, tall, x, y, width, height)
  context.imageSmoothingEnabled = true
}

/** Draws a picture with what is marked on it. */
export function drawMarked(canvas: HTMLCanvasElement, picture: ImageBitmap, marks: Mark[], size: Size) {
  const density = picture.width / size.width
  if (canvas.width !== picture.width || canvas.height !== picture.height) {
    canvas.width = picture.width
    canvas.height = picture.height
  }
  const context = canvas.getContext('2d')
  if (!context) return
  context.setTransform(1, 0, 0, 1, 0, 0)
  context.drawImage(picture, 0, 0)
  // What is blurred is the page, and never the other marks.
  for (const mark of marks) if (mark.kind === 'blur') blur(context, covered(mark, size), density)
  context.setTransform(density, 0, 0, density, 0, 0)
  context.lineCap = context.lineJoin = 'round'
  for (const mark of marks) {
    const { kind, x, y, width, height, text } = mark
    if (kind === 'blur') continue
    if (kind === 'words') {
      if (!text) continue
      context.font = FONT
      context.textBaseline = 'middle'
      const wide = context.measureText(text).width + 16
      context.fillStyle = ROSE
      context.fillRect(x, y, wide, 30)
      context.fillStyle = PAPER
      context.fillText(text, x + 8, y + 16)
      continue
    }
    const path = new Path2D()
    if (kind === 'box') path.rect(x, y, width, height)
    else {
      const [endX, endY] = [x + width, y + height]
      path.moveTo(x, y)
      path.lineTo(endX, endY)
      for (const [atX, atY] of barbs(mark)) {
        path.moveTo(endX, endY)
        path.lineTo(endX + atX, endY + atY)
      }
    }
    // The light edge has it be seen on any colour.
    for (const [colour, line] of [[PAPER, 7], [ROSE, 3]] as const) {
      context.strokeStyle = colour
      context.lineWidth = line
      context.stroke(path)
    }
  }
}

/** A picture that Go has ready. */
export async function takeShot(number: number): Promise<Blob> {
  const response = await fetch(`/frames?shot=${number}`)
  if (!response.ok) throw new Error('the picture is gone')
  return response.blob()
}

export const asPNG = (canvas: HTMLCanvasElement) =>
  new Promise<Blob>((done, fail) => canvas.toBlob((blob) => (blob ? done(blob) : fail(new Error("the window can't make a picture of it"))), 'image/png'))

/** A file's bytes as Go reads them. */
export const asBase64 = (blob: Blob) =>
  new Promise<string>((done, fail) => {
    const reader = new FileReader()
    reader.onload = () => done(String(reader.result).split(',', 2)[1])
    reader.onerror = () => fail(new Error("the picture can't be read"))
    reader.readAsDataURL(blob)
  })

/**
 * Puts a picture on the system's clipboard. It has to be asked for in the press itself, so the picture
 * may come later.
 */
export async function copyPicture(coming: Promise<Blob>): Promise<void> {
  let failed: unknown
  const picture = coming.catch((error: unknown) => {
    failed = error
    throw error
  })
  try {
    await navigator.clipboard.write([new ClipboardItem({ 'image/png': picture })])
  } catch {
    await picture.catch(() => undefined)
    throw failed ?? new Error("this system didn't take the picture. Save it instead")
  }
}
