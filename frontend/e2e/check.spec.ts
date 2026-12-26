import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 390, height: 844 }, { ...plain, id: 2, width: 1280, height: 800 }]
const shape = (pane: number) => ({ pane, problem: '', box: { x: 20, y: 40, width: 300, height: 72 }, margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 1, styles: [] })
const finding = (kind: string, layer: number, more = {}) => ({ kind, layer, name: 'p.faint', text: '<b>Rye</b>', a: 2.2, b: 4.5, bad: true, ...more })
const checked = (pane: number, more = {}) => ({ pane, problem: '', findings: [], headings: [], unsure: 0, apart: 0, left: 0, ...more })
const found = [
  checked(1, {
    findings: [finding('faint', 11), finding('faint', 12), finding('wide', 13, { name: 'ul.shelf', a: 700, b: 390 })],
    headings: [{ layer: 21, level: 1, text: 'Bakery', skips: false }, { layer: 22, level: 3, text: 'Hours', skips: true }],
    unsure: 2,
  }),
  checked(2, { findings: [finding('faint', 31)], headings: [{ layer: 41, level: 1, text: 'Wide bakery', skips: false }] }),
]
const answers = {
  'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Check': found, 'panes.Unpick': null,
  'panes.PointLayer': (_: number, layer: number) => ({ name: `e${layer}`, path: ['html'], shapes: [shape(1), shape(2)] }),
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

const flip = (page: Page) => page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Check' }).click()
const part = (page: Page, name: string) => page.getByRole('group', { name: 'Check shows' }).getByRole('button', { name }).click()

test('what needs a look is listed once, and shown where it is', async ({ page, open }) => {
  const backend = await open(answers)
  const shown = () => backend.calls.filter(([name]) => name === 'panes.PointLayer').map(([, pane, layer, pick]) => [pane, layer, pick])
  await flip(page)
  const items = page.getByRole('region', { name: 'What needs a look' }).getByRole('listitem')
  await expect(items).toHaveCount(2)
  await expect(items.first()).toContainText('The page scrolls sideways. This is 700 wide, and there is room for 390.')
  await expect(items.last()).toContainText('p.faint')
  await expect(items.last()).toContainText('<b>Rye</b>') // The page's words are only words.
  await expect(items.last()).toContainText('2 times')
  await expect(items.last()).toContainText('Every pane')
  await expect(page.getByText('2 texts lie over a picture or an effect. Look at them yourself.')).toBeVisible()

  await items.last().getByRole('button', { name: /^Show/ }).click()
  await expect.poll(shown).toEqual([[1, 11, true]])
  await expect(page.locator('.outline')).toHaveCount(2)
  await expect(items.last().getByRole('button', { name: /^Show/ })).toHaveText('Next')
  await items.last().getByRole('button', { name: /^Show/ }).click()
  await expect.poll(shown).toEqual([[1, 11, true], [1, 12, true]])

  // The outline on the pages goes with the bench.
  const unpicked = () => backend.calls.filter(([name]) => name === 'panes.Unpick').length
  const before = unpicked()
  await flip(page)
  await expect(page.locator('.outline')).toHaveCount(0)
  await expect.poll(unpicked).toBe(before + 1)
})

test('text can need the stricter contrast, and a colour that would do is shown', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.Check': [checked(1, { findings: [finding('faint', 11, { what: '#595959' }), finding('lost', 14, { name: 'label', what: 'for town' })] }), checked(2)] })
  const asked = () => backend.calls.filter(([name]) => name === 'panes.Strictly').map(([, on]) => on)
  await flip(page)
  const items = page.getByRole('region', { name: 'What needs a look' }).getByRole('listitem')
  await expect(items.first()).toContainText('The nearest colour that passes is #595959.')
  await expect(items.first().locator('i')).toHaveCSS('background-color', 'rgb(89, 89, 89)')
  await expect(items.last()).toContainText('Its for leads to town, and nothing has that id.')
  await part(page, 'View')
  await page.getByRole('checkbox', { name: 'Text needs 7:1' }).check()
  await expect.poll(asked).toEqual([false, true])
  await expect.poll(() => page.evaluate(() => localStorage.getItem('strict'))).toBe('on')
  await page.reload()
  await expect.poll(asked).toEqual([false, true, true])
})

test('the outline is of the pane that is picked', async ({ page, open }) => {
  await open(answers)
  await flip(page)
  await part(page, 'Outline')
  const outline = page.getByRole('region', { name: 'Outline' }).getByRole('listitem')
  await expect(outline).toHaveText(['h1 Bakery', 'h3 Hoursskips a level'])
  await page.locator('main canvas').nth(1).click()
  await expect(outline).toHaveText(['h1 Wide bakery'])
})

test('the pages are looked at again once they change, and not all the time', async ({ page, open }) => {
  const backend = await open(answers)
  const looks = () => backend.calls.filter(([name]) => name === 'panes.Check').length
  await flip(page)
  await expect.poll(looks).toBeGreaterThan(0)
  await page.waitForTimeout(2000)
  const before = looks()
  for (let i = 0; i < 10; i++) await say(page, 'grown', 1)
  await expect.poll(looks).toBeGreaterThan(before)
  await page.waitForTimeout(500)
  expect(looks() - before).toBeLessThanOrEqual(2)
})

test('the pages can be seen as others do, and the window says so until they no longer are', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.See': null })
  const seen = () => backend.calls.filter(([name]) => name === 'panes.See').map(([, sight]) => sight)
  await expect.poll(seen).toEqual(['']) // The window may be a new one.
  await flip(page)
  await part(page, 'View')
  await page.getByRole('combobox', { name: 'See the pages' }).selectOption({ label: 'Without green' })
  await expect.poll(seen).toEqual(['', 'green'])
  await expect(page.getByRole('status').last()).toContainText('The pages are seen without green.')
  await flip(page)
  await page.getByRole('button', { name: 'Stop showing: Without green' }).click()
  await expect.poll(seen).toEqual(['', 'green', ''])
  await expect(page.getByRole('button', { name: /^Seen/ })).toHaveCount(0)
})

test('a sight that the browser has not got is drawn over the panes, as strong as is wanted', async ({ page, open }) => {
  const backend = await open(answers)
  /** How light a point of the first pane is, from 0 to 255. Its page is white. */
  const light = async (x: number, y: number) => {
    const box = (await page.locator('#pane-1 canvas').boundingBox())!
    const picture = await page.screenshot({ clip: { x: Math.round(box.x + box.width * x), y: Math.round(box.y + box.height * y), width: 1, height: 1 } })
    return page.evaluate(async (bytes) => {
      const canvas = document.createElement('canvas').getContext('2d')!
      canvas.drawImage(await createImageBitmap(new Blob([new Uint8Array(bytes)])), 0, 0)
      return canvas.getImageData(0, 0, 1, 1).data[1]
    }, [...picture])
  }
  const sights = page.getByRole('combobox', { name: 'See the pages' })
  const strong = page.getByRole('slider', { name: 'How strong' })
  await flip(page)
  await part(page, 'View')
  await expect(strong).toHaveCount(0)
  await sights.selectOption({ label: 'On a dim screen' })
  await expect(page.getByRole('status').last()).toContainText('The pages are seen on a dim screen.')
  await expect.poll(() => light(0.5, 0.5)).toBeLessThan(130)
  const half = await light(0.5, 0.5)
  await strong.press('End')
  await expect.poll(() => light(0.5, 0.5)).toBeLessThan(half - 40)

  // Each keeps its own strength, and in these two the pointer is where they look, in every pane.
  await sights.selectOption({ label: 'Through a tunnel' })
  await expect(strong).toHaveValue('50')
  const other = (await page.locator('#pane-2 canvas').boundingBox())!
  await page.mouse.move(other.x + other.width * 0.2, other.y + other.height * 0.2)
  await expect.poll(() => light(0.2, 0.2)).toBe(255)
  expect(await light(0.9, 0.9)).toBeLessThan(30)
  await sights.selectOption({ label: 'Without the middle' })
  await expect.poll(() => light(0.2, 0.2)).toBeLessThan(150)
  expect(await light(0.9, 0.9)).toBe(255)
  await sights.selectOption({ label: 'With cataracts' })
  await expect.poll(() => light(0.5, 0.5)).toBeLessThan(250)

  // The browser is asked for nothing, and the way back is where it always is.
  expect(backend.calls.filter(([name]) => name === 'panes.See').every(([, sight]) => sight === '')).toBe(true)
  await page.getByRole('button', { name: 'Stop showing: With cataracts' }).click()
  await expect.poll(() => light(0.5, 0.5)).toBe(255)
})

test('links are followed when that is asked for, and the broken ones are listed', async ({ page, open }) => {
  const link = (address: string, layers: number[], problem = '') => ({ address, problem, layers, name: 'a', text: 'Go' })
  const site = 'https://bakery.example'
  const to: Record<string, object> = { '/fine': { status: 200, problem: '' }, '/gone': { status: 404, problem: '' }, '/closed': { status: 403, problem: '' } }
  const backend = await open({
    ...answers,
    'panes.Check': [checked(1), checked(2)],
    'panes.Links': [
      { pane: 1, problem: '', left: 0, links: [link(`${site}/fine`, [51]), link(`${site}/gone`, [52]), link(`${site}/closed`, [53]), link(`${site}/#lost`, [54], 'part')] },
      { pane: 2, problem: '', left: 0, links: [link(`${site}/fine`, [61])] },
    ],
    'panes.Follow': (address: string) => to[address.slice(site.length)],
  })
  const followed = () => backend.calls.filter(([name]) => name === 'panes.Follow').length
  await flip(page)
  const items = page.getByRole('region', { name: 'What needs a look' }).getByRole('listitem')
  await expect(items).toHaveText([/The link leads to #lost, and nothing on the page is called that/])
  await part(page, 'Outline')
  await expect(page.getByText('They lead to 3 places.')).toBeVisible()
  expect(followed()).toBe(0)

  await page.getByRole('button', { name: 'Follow them' }).click()
  await expect(page.getByText('1 of 3 work.')).toBeVisible()
  await expect(page.getByRole('listitem').filter({ hasText: 'bakery.example/closed' })).toContainText('403')
  expect(followed()).toBe(3)
  await part(page, 'Found')
  await expect(items.filter({ hasText: 'bakery.example/gone answered 404' })).toHaveCount(1)
})

test('what was found is copied or saved, without what follows a ? in the address', async ({ page, open }) => {
  const copied: string[] = []
  const backend = await open({ ...answers, 'panes.Places': [1, 2].map((pane) => ({ pane, turn: 1, address: 'https://bakery.example/menu?token=secret', loading: false, back: false, forward: false, crashed: false })), 'panes.SaveReport': true })
  await page.route('**/wails/runtime', async (route) => {
    const { object, args } = route.request().postDataJSON() as { object: number; args?: { text?: string } }
    if (object !== 1) return route.fallback()
    copied.push(args?.text ?? '')
    await route.fulfill({ status: 200, body: '' })
  })
  // From Find a tool it opens by itself.
  await page.keyboard.press('Control+k')
  await page.keyboard.type('save a report')
  await page.keyboard.press('Enter')
  const saved = () => backend.calls.filter(([name]) => name === 'panes.SaveReport')
  await expect.poll(() => saved().length).toBe(1)
  await expect(page.getByText('Saved the report.')).toBeVisible()
  expect(saved()[0][2]).toContain('## The page scrolls sideways. This is 700 wide, and there is room for 390.')
  expect(saved()[0][2]).toContain('- Page: <https://bakery.example/menu>')
  expect(saved()[0][2]).not.toContain('secret')

  const list = page.getByRole('region', { name: 'What needs a look' })
  await page.getByRole('button', { name: 'Copy all' }).click()
  await expect(page.getByRole('button', { name: 'Copied', exact: true })).toBeVisible()
  await list.getByRole('listitem').last().getByRole('button', { name: /^Copy/ }).click()
  await expect(list.getByRole('listitem').last()).toContainText('Copied')
  expect(copied[0]).toBe(saved()[0][2])
  expect(copied[1]).toContain('- Element: `p.faint`, 2 times\n- Its words: `<b>Rye</b>`\n- Widths: 390, 1280\n')
})

test('what matters is drawn over the pages, and the page itself is let be', async ({ page, open }) => {
  const backend = await open(answers)
  const asked = () => backend.calls.filter(([name]) => name === 'panes.Mark').map(([, kinds]) => kinds)
  await expect.poll(asked).toEqual([[]])
  await flip(page)
  await part(page, 'View')
  const group = page.getByRole('group', { name: 'Draw on the pages' })
  await group.getByRole('checkbox', { name: 'Headings' }).check()
  await group.getByRole('checkbox', { name: 'Boxes' }).check()
  await expect.poll(asked).toEqual([[], ['headings'], ['headings', 'boxes']])
  const box = { x: 39, y: 100, width: 312, height: 50 }
  await say(page, 'marked', { pane: 1, boxes: [box, box], marks: [{ kind: 'headings', label: 'h3', bad: true, box }] })

  const pane = page.locator('#pane-1')
  await expect(pane.locator('.mark')).toHaveText('h3')
  await expect(pane.locator('.over path')).toHaveCount(1)
  // It lies where the page has it, at the size the pane is shown.
  const [canvas, mark] = await Promise.all([pane.locator('canvas').boundingBox(), pane.locator('.mark').boundingBox()])
  expect(Math.abs((mark!.x - canvas!.x) / canvas!.width - 0.1)).toBeLessThan(0.01)
  expect(Math.abs(mark!.width / canvas!.width - 0.8)).toBeLessThan(0.01)
  await expect(page.locator('#pane-2 .mark')).toHaveCount(0)

  await page.getByRole('button', { name: 'Put it all back' }).click()
  await expect(page.locator('main').locator('.mark, .over path')).toHaveCount(0)
  await expect.poll(asked).toEqual([[], ['headings'], ['headings', 'boxes'], []])
  await say(page, 'marked', { pane: 1, boxes: [], marks: [{ kind: 'headings', label: 'h3', bad: true, box }] }) // One that was on its way.
  await expect(page.locator('main .mark')).toHaveCount(0)
})

test('the layout is strained, and one press puts it all back', async ({ page, open }) => {
  let refuse = false
  const backend = await open({
    ...answers,
    'panes.Strain': () => {
      if (refuse) throw new Error('the page is too busy')
      return null
    },
  })
  const asked = () => backend.calls.filter(([name]) => name === 'panes.Strain').map(([, kinds]) => kinds)
  await expect.poll(asked).toEqual([[]]) // The window may be a new one.
  await flip(page)
  await part(page, 'View')
  const group = page.getByRole('group', { name: 'Strain the layout' })
  await group.getByRole('checkbox', { name: 'Longer words' }).check()
  await expect(page.getByText('Longer words. A third longer, as a translation is.')).toBeVisible()
  await group.getByRole('checkbox', { name: 'No scripts' }).check()
  await expect.poll(asked).toEqual([[], ['longer'], ['longer', 'scripts']])

  refuse = true
  await group.getByRole('checkbox', { name: 'No styles' }).click()
  await expect(page.getByRole('alert')).toContainText('too busy')
  await expect(group.getByRole('checkbox', { name: 'No styles' })).not.toBeChecked()
  refuse = false
  await flip(page)
  await page.getByRole('button', { name: 'Put it all back' }).click()
  await expect.poll(() => asked().at(-1)).toEqual([])
  await expect(page.getByRole('button', { name: /^Stop showing/ })).toHaveCount(0)
})

test('a pane without a page has nothing to look at', async ({ page, open }) => {
  await open({ ...answers, 'panes.Check': [checked(1, { problem: 'missing' }), checked(2, { problem: 'missing' })] })
  await flip(page)
  await expect(page.getByText('No page is open.')).toBeVisible()
})
