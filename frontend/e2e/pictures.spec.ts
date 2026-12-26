import type { Page } from '@playwright/test'
import { expect, test } from './support'

const pane = { id: 1, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }
const place = { pane: 1, address: 'https://bakery.example/', loading: false, back: false, forward: false, crashed: false }
const element = { name: 'h1.title', path: ['body'], shapes: [{ pane: 1, problem: '', box: { x: 10, y: 10, width: 80, height: 30 }, margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 1, styles: [] }] }
const answers = {
  'panes.Panes': [pane], 'panes.Places': [place], 'panes.Show': null, 'panes.Input': null, 'panes.Head': { address: place.address, title: 'Bakery', lang: 'en', canonical: '', metas: [], picture: '', rest: '' },
  'panes.Shoot': { number: 3, width: 200, height: 100 }, 'panes.SaveShot': true, 'panes.Point': element,
}

test.beforeEach(async ({ page }) => {
  const picture = await page.evaluate(() => {
    const canvas = document.createElement('canvas')
    canvas.width = 400
    canvas.height = 200
    const context = canvas.getContext('2d')
    // Stripes as thin as letters.
    for (let x = 0; x < 400; x += 4) context?.fillRect(x, 0, 2, 200)
    return canvas.toDataURL('image/png').split(',')[1]
  })
  await page.route('**/frames?*', async (route) => {
    if (route.request().url().endsWith('?shot=3')) await route.fulfill({ contentType: 'image/png', body: Buffer.from(picture, 'base64') })
  })
  // The computer's own clipboard is left alone.
  await page.addInitScript(() => {
    const copied: { size: number; type: string }[] = []
    Object.assign(window, { copied })
    class Item {
      constructor(readonly parts: Record<string, Promise<Blob>>) {}
    }
    Object.assign(window, { ClipboardItem: Item })
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: {
        write: async ([item]: Item[]) => {
          const blob = await item.parts['image/png']
          copied.push({ size: blob.size, type: blob.type })
        },
      },
    })
  })
})

const copied = (page: Page) => page.evaluate(() => (window as unknown as { copied: { type: string; size: number }[] }).copied)
const show = async (page: Page) => {
  await page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Share' }).click()
  await page.getByRole('group', { name: 'Share shows' }).getByRole('button', { name: 'Pictures' }).click()
}

test('what is in sight is copied, and so is the picked element', async ({ page, open, stopped }) => {
  const backend = await open(answers)
  await show(page)
  const [sight, picked] = ['What is in sight', 'The picked element'].map((name) => page.getByRole('region', { name }))
  await expect(picked.getByRole('button', { name: 'Copy' })).toBeDisabled()
  await sight.getByRole('button', { name: 'Copy' }).click()
  await expect(page.getByRole('contentinfo')).toContainText('Copied the picture')
  expect((await copied(page)).map(({ type }) => type)).toEqual(['image/png'])

  await picked.getByRole('button', { name: 'Pick one' }).click()
  await page.getByLabel('The page at 390 by 844').click({ position: { x: 20, y: 20 } })
  await expect(picked).toContainText('h1.title')
  await picked.getByRole('button', { name: 'Copy' }).click()
  await expect.poll(async () => (await copied(page)).length).toBe(2)
  expect(backend.calls.filter(([name]) => name === 'panes.Shoot').map(([, ...given]) => given.slice(0, 2))).toEqual([[1, false], [1, true]])
  expect(stopped).toEqual([])
})

/** How far the pixels beside a point of the picture are from each other. The stripes are black on nothing. */
const contrast = async (page: Page, x: number, y: number) => {
  const pixels = await page.getByRole('application', { name: /The picture, with/ }).evaluate((canvas: HTMLCanvasElement, [x, y]) => [...(canvas.getContext('2d')?.getImageData(x, y, 8, 1).data ?? [])], [x, y])
  const dark = pixels.filter((_, i) => i % 4 === 3)
  return Math.max(...dark) - Math.min(...dark)
}

test('a picture is marked, and saved as it looks', async ({ page, open }) => {
  const backend = await open(answers)
  await show(page)
  await page.getByRole('region', { name: 'What is in sight' }).getByRole('button', { name: 'Mark it first' }).click()
  const dialog = page.getByRole('dialog', { name: 'Mark the picture' })
  const picture = dialog.getByRole('application')
  await expect(picture).toHaveJSProperty('width', 400)
  const box = await picture.boundingBox()
  if (!box) throw new Error('there is no picture')
  const drag = async (from: [number, number], to: [number, number]) => {
    await page.mouse.move(box.x + from[0] * box.width, box.y + from[1] * box.height)
    await page.mouse.down()
    await page.mouse.move(box.x + to[0] * box.width, box.y + to[1] * box.height, { steps: 3 })
    await page.mouse.up()
  }
  expect(await contrast(page, 20, 100)).toBe(255)
  await dialog.getByRole('button', { name: 'Blur' }).click()
  await drag([0, 0], [0.4, 0.9])
  await expect(picture).toHaveAccessibleName('The picture, with 1 mark')
  // The stripes under it can't be told apart any more.
  expect(await contrast(page, 20, 100)).toBeLessThan(40)

  // The keys do what the pointer does.
  await dialog.getByRole('button', { name: 'Words' }).click()
  await picture.focus()
  await page.keyboard.press('Enter')
  await expect(dialog.getByRole('textbox', { name: 'The words' })).toBeFocused()
  await page.keyboard.type('Too long')
  await expect(picture).toHaveAccessibleName('The picture, with 2 marks')
  await dialog.getByRole('button', { name: 'Undo' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog).toHaveCount(0)
  const saved = backend.calls.find(([name]) => name === 'panes.SaveShot')
  expect(saved?.[1]).toBe(1)
  expect(Buffer.from(String(saved?.[2]), 'base64').subarray(1, 4).toString()).toBe('PNG')
})

test('a system that takes no picture says what to do', async ({ page, open }) => {
  await page.addInitScript(() => Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { write: () => Promise.reject(new Error('no')) } }))
  await open(answers)
  await show(page)
  await page.getByRole('region', { name: 'What is in sight' }).getByRole('button', { name: 'Copy' }).click()
  await expect(page.getByRole('alert')).toContainText('Save it instead')
})
