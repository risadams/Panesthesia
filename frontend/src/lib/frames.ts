/** One pane's newest picture: a JPEG while the pane moves, and a PNG once it is still. */
export interface Picture {
  pane: number
  number: number
  data: Uint8Array<ArrayBuffer>
}

/** Takes apart an answer from /frames. internal/panes/frames.go writes it. */
export function unpack(answer: ArrayBuffer): Picture[] {
  const view = new DataView(answer)
  const pictures: Picture[] = []
  for (let at = 0; at < answer.byteLength; ) {
    const length = view.getUint32(at + 8, true)
    pictures.push({
      pane: view.getUint32(at, true),
      number: view.getUint32(at + 4, true),
      data: new Uint8Array(answer, at + 12, length),
    })
    at += 12 + length
  }
  return pictures
}

const pause = (ms: number) => new Promise((done) => setTimeout(done, ms))

/**
 * Hands over each new picture until the signal ends it. It asks for the next ones only when it
 * has an answer, so pictures never pile up behind a window that is busy.
 */
export async function followPictures(show: (picture: Picture) => void, signal: AbortSignal): Promise<void> {
  let last = 0
  while (!signal.aborted) {
    try {
      const response = await fetch(`/frames?after=${last}`, { signal })
      if (!response.ok) throw new Error(`status ${response.status}`)
      for (const picture of unpack(await response.arrayBuffer())) {
        last = Math.max(last, picture.number)
        show(picture)
      }
    } catch {
      if (!signal.aborted) await pause(250)
    }
  }
}

/**
 * Draws pictures on a canvas, always the newest. One that arrives while another is being decoded
 * waits its turn, and is dropped if a newer one arrives first.
 */
export function painter(canvas: HTMLCanvasElement): (data: Uint8Array<ArrayBuffer>) => Promise<void> {
  const context = canvas.getContext('2d', { alpha: false })
  if (context) {
    // It would be black until the first picture, and a page with nothing in it is white.
    context.fillStyle = '#fff'
    context.fillRect(0, 0, canvas.width, canvas.height)
  }
  let next: Uint8Array<ArrayBuffer> | undefined
  let busy = false
  return async (data) => {
    next = data
    if (busy) return
    busy = true
    try {
      while (next) {
        const blob = new Blob([next])
        next = undefined
        const picture = await createImageBitmap(blob)
        // Setting a canvas's size clears it, so it is only set when it changes.
        if (canvas.width !== picture.width || canvas.height !== picture.height) {
          canvas.width = picture.width
          canvas.height = picture.height
        }
        context?.drawImage(picture, 0, 0)
        picture.close()
      }
    } finally {
      busy = false
    }
  }
}
