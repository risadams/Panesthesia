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

test('the ruler shows where the site changes, and adds a pane there', async ({ page, open }) => {
  const backend = await open(answers)
  const ruler = page.getByRole('group', { name: 'Widths' })
  await expect(ruler.getByRole('slider')).toHaveCount(2)
  await expect(ruler.getByRole('button')).toHaveCount(0) // Nothing is open yet.
  await say(page, 'went', { ...place, loading: true })
  await say(page, 'went', { ...place, turn: 2 })
  await expect(ruler.getByRole('button')).toHaveText(['640', '1000'])
  // Each is where its width is between the two ends.
  const [scale, mark] = [(await ruler.locator('.scale').boundingBox())!, (await ruler.getByRole('button').first().boundingBox())!]
  expect((mark.x - scale.x) / scale.width).toBeCloseTo((640 - 320) / 1600, 2)

  await ruler.getByRole('button', { name: /640/ }).click()
  await page.getByRole('button', { name: 'Add a pane', exact: true }).click()
  await expect(page.getByRole('dialog').getByRole('button', { name: /^From 1000/ })).toBeVisible()
  expect(backend.calls.filter(([name]) => name === 'panes.Add').map(([, pane]) => pane)).toEqual([{ ...plain, id: 0, width: 640, height: 900, touch: true }])
  await expect(ruler.getByRole('slider')).toHaveCount(3)
})

test('says so when a page changes at no width', async ({ page, open }) => {
  await open({ ...answers, 'panes.Turns': [] })
  await say(page, 'went', place)
  await expect(page.getByText("This page's CSS has no breakpoints")).toBeVisible()
})

test("a pane's width is changed on the ruler, with the pointer and with keys", async ({ page, open }) => {
  const backend = await open(answers)
  const last = () => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]
  const dot = page.getByRole('slider', { name: 'Laptop' })
  const box = (await dot.boundingBox())!
  const scale = (await page.locator('.scale').boundingBox())!
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
  await page.mouse.down()
  await page.mouse.move(scale.x + scale.width / 2, box.y + 5, { steps: 4 })
  await page.mouse.up()
  await expect.poll(last).toEqual({ ...laptop, width: 1120 })
  await page.mouse.move(scale.x + scale.width / 4, box.y + 5) // It was let go of.
  const other = page.getByRole('slider', { name: '1120 × 800' })
  await other.focus()
  await page.keyboard.press('ArrowRight')
  await expect.poll(last).toEqual({ ...laptop, width: 1121 })
  await expect(page.getByRole('slider', { name: '1121 × 800' })).toBeFocused()
  await page.keyboard.press('Shift+ArrowLeft')
  await expect.poll(last).toEqual({ ...laptop, width: 1111 })
})

test('a page that scrolls sideways is said on its pane, in the list and at the bottom', async ({ page, open }) => {
  await open({ ...answers, 'panes.Fitting': [{ pane: 1, room: 390, wide: 700 }] })
  const strip = page.getByRole('contentinfo')
  await expect(page.getByRole('figure').first()).toContainText('Scrolls sideways')
  await expect(strip).toContainText('Scrolls sideways in Phone')
  await say(page, 'fitted', { pane: 2, room: 1280, wide: 1400 })
  await expect(strip).toContainText('Scrolls sideways in 2 panes')
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  await expect(page.getByRole('complementary').getByRole('listitem')).toHaveText([/too wide/, /too wide/])
  await say(page, 'fitted', { pane: 1, room: 390, wide: 0 })
  await say(page, 'fitted', { pane: 2, room: 1280, wide: 0 })
  await expect(page.getByText('Scrolls sideways')).toHaveCount(0)
  // The note lies in room that is always there, so nothing moved.
  expect(await page.locator('main').evaluate((main) => main.scrollHeight <= main.clientHeight)).toBe(true)
})
