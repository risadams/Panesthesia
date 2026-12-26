import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const phone = { ...plain, id: 1, width: 390, height: 844, touch: true, agent: 'iphone' }
const laptop = { ...plain, id: 2, width: 1280, height: 800 }
const wide = { ...plain, id: 3, width: 1920, height: 1080 }
let last = 0
const answers = {
  'panes.Panes': [phone, laptop, wide],
  'panes.Show': null,
  'panes.Input': null,
  'panes.Change': null,
  'panes.Remove': null,
  'panes.Add': (pane: object) => ({ ...pane, id: ++last }),
}

test.beforeEach(async ({ page }) => {
  last = 3
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

const canvases = (page: Page) => page.locator('main canvas')

/** Whether the canvas shows all that is on it. */
const allInSight = (page: Page) => page.locator('main').evaluate((main) => main.scrollWidth <= main.clientWidth && main.scrollHeight <= main.clientHeight)

test('panes are added by size, and removed down to none', async ({ page, open }) => {
  const backend = await open(answers)
  const calls = (name: string) => backend.calls.filter(([called]) => called === name).map(([, given]) => given)
  await expect(canvases(page)).toHaveCount(3)
  await page.getByRole('button', { name: 'Add a pane' }).click()
  const menu = page.getByRole('dialog', { name: 'Add a pane' })
  await menu.getByRole('button', { name: /^Tablet/ }).click()
  await menu.getByLabel('Width').fill('640')
  await menu.getByLabel('Height').fill('900')
  await page.keyboard.press('Enter')
  await expect(canvases(page)).toHaveCount(5)
  expect(calls('panes.Add')).toEqual([
    { ...plain, id: 0, width: 768, height: 1024, touch: true, agent: 'safari', density: 2 },
    { ...plain, id: 0, width: 640, height: 900, touch: true, density: 2 },
  ])
  // A new one moves with the others from the start, and is the one that is used.
  await expect.poll(() => calls('panes.Together').at(-1)).toEqual([1, 2, 3, 4, 5])
  await expect(page.getByRole('contentinfo')).toContainText('Added 640 × 900')

  await menu.getByRole('button', { name: 'Keep only the picked pane' }).click()
  await expect(canvases(page)).toHaveCount(1)
  await expect(page.getByLabel('The page at 640 by 900')).toBeVisible()
  await page.getByLabel('Remove the 640 by 900 pane').click()
  await expect(page.getByRole('heading', { name: 'No panes' })).toBeVisible()
  expect(calls('panes.Remove')).toEqual([1, 2, 3, 4, 5])
})

test('panes that were removed come back where they were', async ({ page, open }) => {
  let refuses = false
  const backend = await open({
    ...answers,
    'panes.Restore': (pane: object) => {
      if (refuses) throw new Error("the browser isn't running")
      return { ...pane, id: ++last }
    },
  })
  const given = () => backend.calls.filter(([name]) => name === 'panes.Restore').map(([, pane, at, where]) => [(pane as { width: number }).width, at, where])
  const strip = page.getByRole('contentinfo')
  const order = () => page.locator('main canvas').evaluateAll((all) => all.map((one) => one.getAttribute('aria-label')))
  const [narrow, middle, broad] = ['The page at 390 by 844', 'The page at 1280 by 800', 'The page at 1920 by 1080']
  await say(page, 'went', { pane: 2, address: 'http://localhost:5173/hours', title: '', loading: false, back: false, forward: false })
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  const list = page.getByRole('complementary', { name: 'Panes' })
  await page.keyboard.press('Control+Shift+T') // There is nothing to bring back yet.

  await list.getByRole('button', { name: 'Remove Laptop' }).click()
  await expect(strip).toContainText('Removed Laptop.')
  await strip.getByRole('button', { name: 'Bring it back' }).click()
  await expect.poll(order).toEqual([narrow, middle, broad])
  await expect(strip).toContainText('Laptop is back.')
  await expect(strip.getByRole('button', { name: 'Bring it back' })).toHaveCount(0)
  expect(given()).toEqual([[1280, 1, '']]) // It goes where the others are.

  // The picked one is kept, and the others come back together.
  await page.keyboard.press('Control+k')
  await page.keyboard.type('keep only')
  await page.keyboard.press('Enter')
  await expect(strip).toContainText('Removed 2 panes.')
  await expect.poll(order).toEqual([middle])
  refuses = true
  await page.keyboard.press('Control+Shift+T')
  await expect(page.getByRole('alert')).toContainText(/the browser isn't running/i)
  refuses = false
  await page.keyboard.press('Control+Shift+T')
  await expect.poll(order).toEqual([narrow, middle, broad])
  await expect(strip).toContainText('2 panes are back.')
  expect(backend.calls.filter(([name]) => name === 'panes.Add')).toEqual([])
})

test('a pane on its own comes back on its own, at its own page', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.Restore': (pane: object) => ({ ...pane, id: ++last }) })
  for (const [pane, path] of [[1, ''], [2, 'hours'], [3, '']] as const) await say(page, 'went', { pane, address: `http://localhost:5173/${path}`, title: '', loading: false, back: false, forward: false })
  const together = () => backend.calls.filter(([name]) => name === 'panes.Together').at(-1)?.[1]
  await page.getByLabel('Settings of the 1280 by 800 pane').click()
  await page.getByLabel('Move the 1280 by 800 pane with the others').uncheck()
  await expect.poll(together).toEqual([1, 3])
  await page.keyboard.press('Escape')
  await page.getByLabel('Remove the 1280 by 800 pane').click()
  await expect(canvases(page)).toHaveCount(2)
  await page.keyboard.press('Control+Shift+T')
  await expect(canvases(page)).toHaveCount(3)
  expect(backend.calls.find(([name]) => name === 'panes.Restore')?.slice(2)).toEqual([1, 'http://localhost:5173/hours'])
  await expect.poll(together).toEqual([1, 3])
  await page.getByLabel('Settings of the 1280 by 800 pane').click()
  await expect(page.getByLabel('Move the 1280 by 800 pane with the others')).not.toBeChecked()
})

test('one pane fills the canvas, and the others are only there when they are shown again', async ({ page, open }) => {
  const backend = await open(answers)
  const last = () => backend.calls.filter(([name]) => name === 'panes.Focus').at(-1)?.slice(1)
  await page.getByLabel('Focus on the 1280 by 800 pane').click()
  await expect(canvases(page)).toHaveCount(1)
  const room = (await page.locator('main').boundingBox())!
  const size = async () => {
    const box = (await canvases(page).boundingBox())!
    return [box.x, box.y, box.width, box.height]
  }
  await expect.poll(size).toEqual([room.x, room.y, room.width, room.height])
  await expect.poll(last).toEqual([2, room.width, room.height])
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Show').at(-1)).toEqual(['panes.Show', 2, room.width, room.height, 1])

  // Its own width, and all the height there is. One that is too wide is drawn smaller.
  await page.getByRole('button', { name: 'Its own width' }).click()
  await page.getByRole('button', { name: 'Phone' }).click()
  await expect.poll(last).toEqual([1, 390, room.height])
  await expect.poll(async () => (await size()).slice(1)).toEqual([room.y, 390, room.height])
  await page.getByRole('button', { name: 'Wide' }).click()
  await expect.poll(async () => (await size())[2]).toBe(room.width)
  expect(await allInSight(page)).toBe(true)

  await page.getByRole('button', { name: 'Show all 3 panes' }).click()
  await expect(canvases(page)).toHaveCount(3)
  await expect.poll(last).toEqual([0, 0, 0])
})

test('all the panes are in sight, wrapped or in a row, unless a zoom is chosen', async ({ page, open }) => {
  await open(answers)
  const zoom = page.getByLabel('Zoom').locator('output')
  await expect(canvases(page)).toHaveCount(3)
  const across = async () => new Set(await canvases(page).evaluateAll((all) => all.map((canvas) => canvas.getBoundingClientRect().top))).size
  for (const size of [{ width: 1280, height: 800 }, { width: 900, height: 1000 }]) {
    await page.setViewportSize(size)
    await page.getByRole('button', { name: 'Wrap' }).click()
    await expect.poll(() => allInSight(page)).toBe(true)
    await page.getByRole('button', { name: 'Row', exact: true }).click()
    await expect.poll(across).toBe(1)
    await expect.poll(() => allInSight(page)).toBe(true)
  }
  for (let i = 0; i < 6; i++) await page.getByRole('button', { name: 'Larger' }).click()
  const chosen = await zoom.textContent()
  await page.getByRole('button', { name: 'Wrap' }).click()
  await expect(zoom).toHaveText(chosen!)
  expect(await allInSight(page)).toBe(false)
  // However they lie, each starts on a whole pixel, or its text is blurred.
  const starts = await canvases(page).evaluateAll((all) => all.map((canvas) => canvas.getBoundingClientRect()).flatMap(({ x, y }) => [x, y]))
  expect(starts).toEqual(starts.map(Math.round))
})

test('the list picks, focuses and removes, and says how each pane is', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  const list = page.getByRole('complementary', { name: 'Panes' })
  await expect(list.getByRole('listitem')).toHaveText([/Phone.*390/, /Laptop.*1280/, /Wide.*1920/])
  await say(page, 'went', { pane: 3, address: 'http://localhost/', loading: false, back: false, forward: false, crashed: true, turn: 1 })
  await expect(list.getByRole('listitem').nth(2)).toContainText('crashed')
  await expect(page.getByRole('contentinfo')).toContainText('A page crashed')
  await list.getByRole('button', { name: 'Focus on Laptop' }).click()
  await expect(list.getByRole('listitem')).toHaveText([/asleep/, /1280/, /asleep/])
  await list.getByRole('button', { name: /^Phone/ }).click()
  await expect(page.getByLabel('The page at 390 by')).toBeHidden() // It is as wide as the canvas now.
  await expect(list.getByRole('listitem')).toHaveText([/390/, /asleep/, /asleep/])
  await list.getByRole('button', { name: 'Remove Phone' }).click()
  await expect(canvases(page)).toHaveCount(2)
  await expect(list.getByRole('listitem')).toHaveText([/1280/, /crashed/])
})

test('the window is light or dark as the system is, until it is switched here', async ({ page, open }) => {
  await page.emulateMedia({ colorScheme: 'dark' })
  await open(answers)
  const paper = () => page.evaluate(() => getComputedStyle(document.documentElement).backgroundColor)
  await expect.poll(paper).toBe('rgb(26, 22, 20)')
  await page.getByRole('button', { name: 'Look' }).click()
  await page.getByRole('button', { name: 'Light' }).click()
  await expect.poll(paper).toBe('rgb(250, 246, 239)')
  await page.reload()
  await expect(page.getByRole('button', { name: 'Look' })).toBeVisible()
  expect(await paper()).toBe('rgb(250, 246, 239)')
})

test('a pane is asked for its dark colours from its caption', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.Panes': [laptop] })
  await page.getByLabel('Dark page in the 1280 by 800 pane').click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]).toEqual({ ...laptop, scheme: 'dark' })
  await expect(page.getByRole('figure')).toContainText('Laptop, dark')
})

test("a pane's settings lie over the panes beside it", async ({ page, open }) => {
  await open({ ...answers, 'panes.Panes': [phone, { ...laptop, id: 4 }, laptop, wide] })
  await page.getByLabel('Settings of the 390 by 844 pane').click()
  const covered = await page.locator('details[open] > div').evaluate((panel) => {
    const { left, right, top, bottom } = panel.getBoundingClientRect()
    const points = [left + 5, (left + right) / 2, right - 5].flatMap((x) => [top + 5, (top + bottom) / 2, bottom - 5].map((y) => [x, y]))
    return points.filter(([x, y]) => !panel.contains(document.elementFromPoint(x, y)))
  })
  expect(covered).toEqual([])
})

test("a narrow pane's buttons lie over its name while they are wanted", async ({ page, open }) => {
  await open({ ...answers, 'panes.Panes': Array.from({ length: 6 }, (_, i) => ({ ...phone, id: i + 1 })) })
  await page.setViewportSize({ width: 1280, height: 420 })
  const [first, second] = [page.getByRole('figure').nth(0), page.getByRole('figure').nth(1)]
  const seen = (figure: typeof first) => figure.locator('.tools').evaluate((tools) => getComputedStyle(tools).opacity)
  await expect.poll(() => seen(second)).toBe('0')
  await second.locator('figcaption').hover()
  expect(await seen(second)).toBe('1')
  await first.getByLabel(/^Focus on/).focus()
  expect(await seen(first)).toBe('1')
  await second.getByLabel(/^Remove/).click()
  await expect(canvases(page)).toHaveCount(5)
})
