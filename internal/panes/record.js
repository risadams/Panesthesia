// Makes a film of the pictures that Go has of the panes. It runs in an empty page, and Go collects what
// is made of it bit by bit, so that a long one takes no memory.
((places, width, height) => {
  const canvas = Object.assign(document.createElement('canvas'), { width, height })
  const context = canvas.getContext('2d', { alpha: false })
  context.fillStyle = places.length > 1 ? '#ede3cf' : '#fff'
  context.fillRect(0, 0, width, height)
  context.fillStyle = '#fff'
  for (const { x, y, width, height } of places) context.fillRect(x, y, width, height)

  // Most programs play the first. A browser may lack it, and has the others.
  const kind = ['video/mp4;codecs=avc1.640033', 'video/mp4;codecs=avc1.42E033', 'video/webm;codecs=vp9', 'video/webm;codecs=vp8'].find((type) => MediaRecorder.isTypeSupported(type))
  if (!kind) return ''
  const stream = canvas.captureStream(0)
  const [track] = stream.getVideoTracks()
  const recorder = new MediaRecorder(stream, { mimeType: kind, videoBitsPerSecond: Math.max(2_500_000, width * height * 4), videoKeyFrameIntervalDuration: 2000 })
  let parts = []
  recorder.ondataavailable = ({ data }) => parts.push(data)
  const over = new Promise((done) => (recorder.onstop = done))
  recorder.start(1000)
  const began = performance.now()
  // The browser only takes a picture of a canvas that something was drawn on, even if it looks the same.
  const shoot = () => {
    context.drawImage(canvas, 0, 0, 1, 1, 0, 0, 1, 1)
    track.requestFrame()
  }
  shoot()

  const collect = async () => {
    const made = new Blob(parts)
    parts = []
    return new Uint8Array(await made.arrayBuffer()).toBase64()
  }
  globalThis.film = {
    take: async (pictures) => {
      const read = await Promise.all(places.map(({ id }) => pictures[id] && createImageBitmap(new Blob([Uint8Array.fromBase64(pictures[id])])).catch(() => null)))
      for (const [i, picture] of read.entries()) {
        if (!picture) continue
        // A pane can have been made another size since it began. All of it still shows.
        const { x, y, width, height } = places[i]
        const scale = Math.min(width / picture.width, height / picture.height)
        const [wide, tall] = [picture.width * scale, picture.height * scale]
        if (wide < width - 2 || tall < height - 2) context.fillRect(x, y, width, height)
        context.drawImage(picture, x, y, wide > width - 2 ? width : wide, tall > height - 2 ? height : tall)
        picture.close()
      }
      shoot()
      return collect()
    },
    end: async () => {
      // One that is ended at once would be empty, because it takes a moment to begin.
      do {
        shoot()
        await new Promise((done) => setTimeout(done, 100))
      } while (performance.now() - began < 1000)
      recorder.stop()
      await over
      return collect()
    },
  }
  return kind.slice(6).split(';')[0]
})
