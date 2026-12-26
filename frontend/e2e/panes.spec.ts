import type { Page } from '@playwright/test'
import { expect, test } from './support'

const PANES = [
  { id: 1, width: 400, height: 300 },
  { id: 2, width: 800, height: 600 },
]

// Sixteen by eight pixels of #cb0162.
const JPEG = '/9j/2wCEABsSFBcUERsXFhceHBsgKEIrKCUlKFE6PTBCYFVlZF9VXVtqeJmBanGQc1tdhbWGkJ6jq62rZ4C8ybqmx5moq6QBHB4eKCMoTisrTqRuXW6kpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpP/AABEIAAgAEAMBIgACEQEDEQH/xAGiAAABBQEBAQEBAQAAAAAAAAAAAQIDBAUGBwgJCgsQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQygZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2drh4uPk5ebn6Onq8fLz9PX29/j5+gEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoLEQACAQIEBAMEBwUEBAABAncAAQIDEQQFITEGEkFRB2FxEyIygQgUQpGhscEJIzNS8BVictEKFiQ04SXxFxgZGiYnKCkqNTY3ODk6Q0RFRkdISUpTVFVWV1hZWmNkZWZnaGlqc3R1dnd4eXqCg4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2dri4+Tl5ufo6ery8/T19vf4+fr/2gAMAwEAAhEDEQA/AM6iiitD2z//2Q=='

/** Packs a picture as internal/panes/frames.go does. */
function packed(pane: number, number: number, picture = JPEG): Buffer {
  const jpeg = Buffer.from(picture, 'base64')
  const header = Buffer.alloc(12)
  header.writeUInt32LE(pane, 0)
  header.writeUInt32LE(number, 4)
  header.writeUInt32LE(jpeg.length, 8)
  return Buffer.concat([header, jpeg])
}

/** Answers the page's first request for pictures, and leaves the next one waiting, as Go does. */
async function servePictures(page: Page, body: Buffer): Promise<string[]> {
  const asked: string[] = []
  await page.route('**/frames?*', async (route) => {
    asked.push(new URL(route.request().url()).search)
    if (asked.length === 1) await route.fulfill({ contentType: 'application/octet-stream', body })
  })
  return asked
}

const answers = { 'panes.Panes': PANES, 'panes.Show': null, 'panes.Input': null }

test('draws each picture in its own pane', async ({ page, open, stopped, errors }) => {
  const asked = await servePictures(page, Buffer.concat([packed(2, 6), packed(1, 7)]))
  await open(answers)

  for (const name of ['The page at 400 by 300', 'The page at 800 by 600']) {
    const canvas = page.getByLabel(name)
    await expect(canvas).toHaveJSProperty('width', 16)
    const [red, green, blue] = await canvas.evaluate((element: HTMLCanvasElement) => [...element.getContext('2d')!.getImageData(8, 4, 1, 1).data])
    expect(red).toBeGreaterThan(180)
    expect(green).toBeLessThan(30)
    expect(blue).toBeLessThan(130)
  }
  // The next request asks only for what is newer than both.
  await expect.poll(() => asked).toEqual(['?after=0', '?after=7'])
  expect(stopped).toEqual([])
  expect(errors).toEqual([])
})

/** Steps down from full size, which is what two small panes fit at. */
async function half(page: Page) {
  for (let i = 0; i < 5; i++) await page.getByRole('button', { name: 'Smaller' }).click()
}

test('asks for pictures at the size they are drawn', async ({ page, open }) => {
  await page.setViewportSize({ width: 1500, height: 900 })
  await servePictures(page, Buffer.alloc(0))
  const backend = await open(answers)
  const last = (id: number) => backend.calls.filter(([name, pane]) => name === 'panes.Show' && pane === id).at(-1)?.slice(2)

  await expect.poll(() => last(1)).toEqual([400, 300, 1])
  await half(page)
  await expect.poll(() => last(1)).toEqual([200, 150, 1])
  await expect.poll(() => last(2)).toEqual([400, 300, 1])

  await page.getByRole('button', { name: 'Fit' }).click()
  await expect.poll(() => last(1)).toEqual([400, 300, 1])
})

test.describe('on a dense screen', () => {
  test.use({ deviceScaleFactor: 2 })

  test("asks for pictures in the screen's own pixels", async ({ page, open }) => {
    await page.setViewportSize({ width: 1500, height: 900 })
    await servePictures(page, Buffer.alloc(0))
    const backend = await open(answers)
    await half(page)
    await expect.poll(() => backend.calls.filter(([name, pane]) => name === 'panes.Show' && pane === 1).at(-1)?.slice(2)).toEqual([400, 300, 2])
    // The canvas covers exactly that many of them.
    const box = await page.getByLabel('The page at 400 by 300').boundingBox()
    expect([box!.width, box!.height]).toEqual([200, 150])
  })
})

test('asks for no pictures of a pane out of sight', async ({ page, open }) => {
  await servePictures(page, Buffer.alloc(0))
  const backend = await open(answers)
  await page.getByRole('button', { name: 'Row', exact: true }).click()
  await page.getByRole('button', { name: 'Larger' }).click()
  while ((await page.getByLabel('Zoom').locator('output').textContent()) !== '200%') await page.getByRole('button', { name: 'Larger' }).click()
  const last = (id: number) => backend.calls.filter(([name, pane]) => name === 'panes.Show' && pane === id).at(-1)?.slice(2)

  await expect.poll(() => last(1)).toEqual([800, 600, 1])
  await expect.poll(() => last(2)).toEqual([1600, 1200, 1])

  await page.locator('main').evaluate((row) => row.scrollTo(1500, 0))
  await expect.poll(() => last(1)).toEqual([0, 0, 1])
})

test('each pane starts on a whole pixel, or its text is blurred', async ({ page, open }) => {
  await servePictures(page, Buffer.alloc(0))
  await open(answers)
  await expect(page.locator('main canvas')).toHaveCount(2)
  const starts = await page.locator('main canvas').evaluateAll((all) => all.map((canvas) => canvas.getBoundingClientRect()).flatMap(({ x, y }) => [x, y]))
  expect(starts).toEqual(starts.map(Math.round))
})

test("passes the pointer on in the pane's own pixels", async ({ page, open }) => {
  await page.setViewportSize({ width: 1500, height: 900 })
  await servePictures(page, Buffer.alloc(0))
  const backend = await open(answers)
  const canvas = page.getByLabel('The page at 400 by 300')
  await half(page) // So this is 100, 60 in the pane.
  await canvas.dblclick({ position: { x: 50, y: 30 } })
  await page.mouse.wheel(0, 120)

  const events = () => backend.calls.filter(([name, pane]) => name === 'panes.Input' && pane === 1).flatMap(([, , batch]) => batch as Record<string, unknown>[])
  await expect.poll(() => events().at(-1)?.kind).toBe('wheel')
  expect(events().filter(({ kind }) => kind === 'press' || kind === 'release').map(({ kind, button, clicks }) => [kind, button, clicks])).toEqual([
    ['press', 'left', 1],
    ['release', 'left', 1],
    ['press', 'left', 2],
    ['release', 'left', 2],
  ])
  expect(events().at(-1)).toMatchObject({ deltaY: 120 })
  for (const { x, y } of events()) {
    expect(x).toBeCloseTo(100, 0)
    expect(y).toBeCloseTo(60, 0)
  }
})

test('opens an address, and says why one failed', async ({ page, open }) => {
  let works = true
  const backend = await open({
    'panes.Open': (typed: unknown) => {
      if (!works) throw new Error("that isn't a web address")
      return `https://${String(typed)}`
    },
  })
  const address = page.getByLabel('Address')
  await address.fill('example.com')
  await address.press('Enter')
  await expect(address).toHaveValue('https://example.com')
  expect(backend.calls).toContainEqual(['panes.Open', 'example.com'])

  works = false
  await address.press('Enter')
  await expect(page.getByRole('alert')).toContainText("hat isn't a web address")
})

test('says why there are no panes, and tries again', async ({ page, open }) => {
  let found = false
  await open({
    ...answers,
    'panes.Panes': () => {
      if (!found) throw new Error('no Chrome or Edge was found on this computer')
      return PANES
    },
  })
  await expect(page.getByRole('alert')).toContainText('no Chrome or Edge was found')
  found = true
  await page.getByRole('button', { name: 'Try again' }).click()
  await expect(page.getByLabel('The page at 400 by 300')).toBeVisible()
})

test('the panes take less while another window is used, and send nothing while the window is minimised', async ({ page, open }) => {
  const backend = await open({ 'panes.Panes': [{ id: 1, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }], 'panes.Show': null, 'panes.InFront': null })
  const last = (name: string) => backend.calls.findLast(([called]) => called === name)
  await expect.poll(() => last('panes.InFront')).toEqual(['panes.InFront', true])
  await expect.poll(() => last('panes.Show')?.[2]).toBeGreaterThan(0)
  await page.evaluate(() => {
    document.hasFocus = () => false
    dispatchEvent(new Event('blur'))
  })
  await expect.poll(() => last('panes.InFront')).toEqual(['panes.InFront', false])
  const hide = (hidden: boolean) =>
    page.evaluate((hidden) => {
      Object.defineProperty(document, 'hidden', { configurable: true, get: () => hidden })
      document.dispatchEvent(new Event('visibilitychange'))
    }, hidden)
  await hide(true)
  await expect.poll(() => last('panes.Show')?.slice(1, 4)).toEqual([1, 0, 0])
  await hide(false)
  await expect.poll(() => last('panes.Show')?.[2]).toBeGreaterThan(0)
})

test('Control and the wheel zoom the panes, and the page is not told', async ({ page, open }) => {
  await servePictures(page, Buffer.alloc(0))
  const backend = await open(answers)
  const zoom = async () => parseInt((await page.getByLabel('Zoom').locator('output').textContent()) ?? '')
  const before = await zoom()
  await page.locator('main canvas').first().hover()
  await page.keyboard.down('Control')
  await page.mouse.wheel(0, 200)
  await expect.poll(zoom).toBeLessThan(before)
  const less = await zoom()
  await page.mouse.wheel(0, -100)
  await expect.poll(zoom).toBeGreaterThan(less)
  await page.keyboard.up('Control')
  expect(backend.calls.filter(([name]) => name === 'panes.Input').flatMap(([, , batch]) => batch as { kind: string }[]).filter(({ kind }) => kind === 'wheel')).toEqual([])
  await page.getByRole('button', { name: 'Fit' }).click()
  await expect.poll(zoom).toBe(before)
})

test('a picture as large as it is drawn is copied as it is, and another is made to fit', async ({ page, open }) => {
  await page.goto('about:blank')
  const png = (width: number, height: number) =>
    page.evaluate(([width, height]) => {
      const canvas = Object.assign(document.createElement('canvas'), { width, height })
      canvas.getContext('2d')?.fillRect(0, 0, 9, 9)
      return canvas.toDataURL().split(',')[1]
    }, [width, height])
  const [half, whole] = [await png(200, 150), await png(400, 300)]
  let next = () => {}
  const wanted = new Promise<void>((done) => (next = done))
  let asked = 0
  await page.route('**/frames?*', async (route) => {
    asked++
    if (asked === 2) await wanted
    if (asked <= 2) await route.fulfill({ contentType: 'application/octet-stream', body: packed(1, asked, asked === 1 ? half : whole) })
  })
  await open({ ...answers, 'panes.Panes': PANES.slice(0, 1) })
  const canvas = page.getByLabel('The page at 400 by 300')
  await expect(canvas).toHaveJSProperty('width', 200)
  await expect(canvas).toHaveCSS('image-rendering', 'auto')
  next()
  await expect(canvas).toHaveJSProperty('width', 400)
  await expect(canvas).toHaveCSS('image-rendering', 'pixelated')
})
