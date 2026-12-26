import type { Locator, Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const phone = { ...plain, id: 1, width: 390, height: 844 }
const laptop = { ...plain, id: 2, width: 1280, height: 800 }
const place = { pane: 1, address: 'http://localhost:5173/', loading: false, back: false, forward: false, crashed: false, turn: 1 }
const answers = {
  'panes.Panes': [phone, laptop],
  'panes.Show': null,
  'panes.Input': null,
  'panes.Change': null,
  'panes.Add': (pane: object) => ({ ...pane, id: 3 }),
  'panes.Turns': [{ width: 640, files: ['shop.css'] }, { width: 1000, files: ['shop.css', 'the page'] }],
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

const rulerOf = (page: Page, size: string) => page.getByRole('group', { name: `Ruler of the ${size} pane` })

test('each pane has a ruler of its own, which marks where the site changes and adds a pane there', async ({ page, open }) => {
  const backend = await open(answers)
  const [phones, laptops] = [rulerOf(page, '390 by 844'), rulerOf(page, '1280 by 800')]
  await expect(page.getByRole('slider')).toHaveCount(2)
  await expect(laptops.getByRole('button')).toHaveCount(0) // Nothing is open yet.
  await say(page, 'went', { ...place, loading: true })
  await say(page, 'went', { ...place, turn: 2 })
  await expect(laptops.getByRole('button')).toHaveText(['640', '1000'])
  await expect(phones.getByRole('button')).toHaveCount(0) // It is narrower than either.
  // It lies along the top of the picture, and each mark is where its width is on the page.
  const box = async (what: Locator) => (await what.boundingBox())!
  const [ruler, picture, mark] = [await box(laptops), await box(page.getByLabel('The page at 1280 by 800')), await box(laptops.getByRole('button').first())]
  expect([ruler.x, ruler.width, ruler.y + ruler.height]).toEqual([picture.x, picture.width, picture.y])
  expect((mark.x - picture.x) / picture.width).toBeCloseTo(640 / 1280, 2)

  await laptops.getByRole('button', { name: /640/ }).click()
  await page.getByRole('button', { name: 'Add a pane', exact: true }).click()
  await expect(page.getByRole('dialog').getByRole('button', { name: /^From 1000/ })).toBeVisible()
  expect(backend.calls.filter(([name]) => name === 'panes.Add').map(([, pane]) => pane)).toEqual([{ ...plain, id: 0, width: 640, height: 900, touch: true, density: 2 }])
  await expect(page.getByRole('slider')).toHaveCount(3)

  await page.keyboard.press('Escape')
  await page.getByLabel('Focus on the 1280 by 800 pane').click()
  await expect(page.getByRole('slider')).toHaveCount(0)
})

test('says so when a page changes at no width', async ({ page, open }) => {
  await open({ ...answers, 'panes.Turns': [] })
  await say(page, 'went', place)
  await page.getByRole('button', { name: 'Add a pane', exact: true }).click()
  await expect(page.getByText("This page's CSS has no breakpoints")).toBeVisible()
})

test("a pane's width is changed on its ruler, with the pointer and with keys", async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.Panes': [phone, laptop, { ...laptop, id: 4, width: 1100 }] })
  const last = () => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]
  const width = () => (last() as typeof phone | undefined)?.width ?? 0
  const slider = page.getByRole('figure').first().getByRole('slider')
  const canvases = page.locator('main canvas')
  const lie = () => canvases.evaluateAll((all) => all.map((canvas) => canvas.getBoundingClientRect()).map(({ x, y }) => [x, y]))
  await expect(canvases).toHaveCount(3)
  const before = await lie()
  const drawn = (await canvases.first().boundingBox())!
  const end = (await slider.boundingBox())!
  const [x, y] = [end.x + end.width / 2, end.y + end.height / 2]
  expect(x).toBeCloseTo(drawn.x + drawn.width, 0)
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(x + 150, y, { steps: 5 })
  await expect.poll(width).toBe(Math.round(390 + (150 * 390) / drawn.width))
  // The end is still under the pointer, and nothing else has moved.
  await expect.poll(async () => Math.abs((await slider.boundingBox())!.x - end.x - 150)).toBeLessThanOrEqual(1)
  expect(await lie()).toEqual(before)
  // It lies over the pane beside it.
  expect(await slider.evaluate((end) => end.contains(document.elementFromPoint(end.getBoundingClientRect().x + 12, end.getBoundingClientRect().y + 12)))).toBe(true)
  await page.mouse.up()
  await expect.poll(async () => (await lie())[1]).not.toEqual(before[1])
  const wide = width()
  await page.mouse.move(x, y) // It was let go of.

  await slider.focus()
  await page.keyboard.press('ArrowRight')
  await expect.poll(last).toEqual({ ...phone, width: wide + 1 })
  await expect(slider).toBeFocused()
  await page.keyboard.press('Shift+ArrowLeft')
  await expect.poll(last).toEqual({ ...phone, width: wide - 9 })
})

test('no press of a key is lost while the pane is still changing', async ({ page, open }) => {
  const slowly = () => new Promise((done) => setTimeout(() => done(null), 150))
  const backend = await open({ ...answers, 'panes.Panes': [phone, laptop], 'panes.Change': slowly })
  await page.getByRole('figure').first().getByRole('slider').focus()
  for (let i = 0; i < 6; i++) await page.keyboard.press('ArrowRight')
  await page.keyboard.press('Shift+ArrowLeft')
  await expect(page.getByRole('figure').first().getByRole('slider')).toHaveAttribute('aria-valuenow', '386')
  expect(backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]).toEqual({ ...phone, width: 386 })
})

test('a page that scrolls sideways is said on its pane, in the list and at the bottom', async ({ page, open }) => {
  await open({ ...answers, 'panes.Fitting': [{ pane: 1, room: 390, wide: 700 }] })
  const strip = page.getByRole('contentinfo')
  await expect(page.getByRole('figure').first()).toContainText('Scrolls sideways')
  await expect(strip).toContainText('Scrolls sideways in Phone')
  await say(page, 'fitted', { pane: 2, room: 1280, wide: 1400 })
  await expect(strip).toContainText('Scrolls sideways in 2 panes')
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  await expect(page.getByRole('dialog', { name: 'Panes' }).getByRole('listitem')).toHaveText([/too wide/, /too wide/])
  await say(page, 'fitted', { pane: 1, room: 390, wide: 0 })
  await say(page, 'fitted', { pane: 2, room: 1280, wide: 0 })
  await expect(page.getByText('Scrolls sideways')).toHaveCount(0)
  // The note lies in room that is always there, so nothing moved.
  expect(await page.locator('main').evaluate((main) => main.scrollHeight <= main.clientHeight)).toBe(true)
})
