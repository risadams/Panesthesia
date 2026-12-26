import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
  { ...plain, id: 3, width: 1920, height: 1080 },
]
const shape = (pane: number, width: number, size: string) => ({
  pane,
  problem: '',
  box: { x: 20, y: 40, width, height: 72 },
  margin: [10, 20, 10, 20],
  border: [1, 1, 1, 1],
  padding: [5, 5, 5, 5],
  scale: 1,
  styles: [{ name: 'display', value: 'block' }, { name: 'font-size', value: size }, { name: 'position', value: 'static' }],
})
const absent = { pane: 3, problem: 'hidden', box: { x: 0, y: 0, width: 0, height: 0 }, margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 0, styles: null }
const shelf = { name: 'div.shelf', path: ['html', 'body', 'main#shop'], shapes: [shape(1, 350, '16px'), shape(2, 512, '20px'), absent] }
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Point': shelf }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

const inspector = (page: Page) => page.getByRole('region', { name: 'Element', exact: true })
const outlines = (page: Page) => page.locator('main .outline')

test('what is pressed is picked in every pane, and the page hears nothing of it', async ({ page, open }) => {
  const backend = await open(answers)
  const called = (name: string) => backend.calls.filter(([one]) => one === name)
  await page.getByRole('button', { name: 'Build' }).click()
  await expect(page.getByRole('button', { name: 'Pick an element' })).toHaveAttribute('aria-pressed', 'true')
  const canvas = page.locator('main canvas').first()
  // The inspector takes room, and the panes take a moment to fit in what is left.
  await expect(inspector(page)).toBeVisible()
  await expect.poll(async () => {
    const before = await canvas.boundingBox()
    await page.waitForTimeout(150)
    return JSON.stringify(before) === JSON.stringify(await canvas.boundingBox())
  }).toBe(true)
  const drawn = (await canvas.boundingBox())!
  await page.mouse.move(drawn.x + drawn.width / 2, drawn.y + drawn.height / 2)
  await expect(outlines(page)).toHaveCount(2) // It is hidden in the third.
  await expect(outlines(page).first()).toHaveText('div.shelf 350 × 72')
  await page.mouse.down()
  await page.mouse.up()
  await expect(inspector(page).getByRole('heading', { name: 'div.shelf' })).toBeVisible()
  const [, pane, x, y, pick] = called('panes.Point').at(-1)! as [string, number, number, number, boolean]
  expect([pane, pick]).toEqual([1, true])
  expect(Math.abs(x - 195) + Math.abs(y - 422)).toBeLessThan(6)
  expect(called('panes.Input')).toEqual([])

  // It lies where the page has it, at the canvas's zoom.
  const box = (await outlines(page).first().boundingBox())!
  const scale = drawn.width / 390
  expect(Math.abs(box.x - drawn.x - 20 * scale)).toBeLessThan(1.5)
  expect(Math.abs(box.width - 350 * scale)).toBeLessThan(1.5)

  // The pages have the pointer again.
  await expect(page.getByRole('button', { name: 'Pick an element' })).toHaveAttribute('aria-pressed', 'false')
  await canvas.click()
  await expect.poll(() => called('panes.Input').length).toBeGreaterThan(0)
})

test('the inspector says what differs, and follows the pages', async ({ page, open }) => {
  const backend = await open(answers)
  await page.getByRole('button', { name: 'Build' }).click()
  await page.locator('main canvas').first().click()
  const about = inspector(page)
  await expect(about.getByText('html › body › main#shop')).toBeVisible()
  await expect(about.getByRole('row')).toHaveText([/390\s*350 × 72/, /1280\s*512 × 72/, /1920\s*Hidden/])
  const differs = about.locator('dl', { hasText: 'font-size' }).first()
  await expect(differs.locator('dd')).toHaveText([/16px\s*390/, /20px\s*1280/])
  const box = about.getByRole('region', { name: 'Box' })
  await expect(box.locator('summary')).toContainText('338 × 60')
  await about.getByRole('button', { name: 'Pick Laptop' }).click()
  await expect(box.locator('summary')).toContainText('500 × 60')
  await box.locator('summary').click()
  await expect(box.locator('.content')).toHaveText('500 × 60')

  await say(page, 'shaped', shape(3, 512, '20px'))
  await expect(about.getByRole('row').nth(2)).toHaveText(/1920\s*512 × 72/)
  await expect(outlines(page)).toHaveCount(3)
  await say(page, 'shaped', { ...absent, pane: 1, problem: 'missing' })
  await expect(about.getByRole('row').first()).toHaveText(/390\s*Not in this pane/)

  await about.getByRole('button', { name: 'Close' }).click()
  await expect(outlines(page)).toHaveCount(0)
  // Once when the window opened, and now.
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Unpick').length).toBe(2)
  await say(page, 'shaped', shape(1, 350, '16px'))
  await expect(outlines(page)).toHaveCount(0)
})

test('it is opened, and stopped, with the keys', async ({ page, open }) => {
  const backend = await open(answers)
  await expect(page.getByRole('button', { name: 'Build' })).toBeEnabled()
  await page.locator('main textarea').first().focus() // A page has the keys.
  await page.keyboard.press('ControlOrMeta+Shift+C')
  const pick = page.getByRole('button', { name: 'Pick an element' })
  await expect(pick).toHaveAttribute('aria-pressed', 'true')
  await page.keyboard.press('Escape')
  await expect(pick).toHaveAttribute('aria-pressed', 'false')
  await page.keyboard.press('ControlOrMeta+Shift+C')
  await expect(pick).toHaveAttribute('aria-pressed', 'true')
  const typed = () => backend.calls.filter(([name]) => name === 'panes.Input').flatMap(([, , events]) => (events as { kind: string; key: string }[]).filter(({ kind }) => kind === 'keydown').map(({ key }) => key))
  expect(typed()).not.toContain('Escape')
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')
  await expect.poll(typed).toContain('Escape') // Once nothing is being picked, it is the page's.
})

test('what can not be picked is said, and another can be tried', async ({ page, open }) => {
  await open({ ...answers, 'panes.Point': { name: '', path: null, shapes: [{ ...absent, pane: 1, problem: 'frame' }] } })
  await page.getByRole('button', { name: 'Build' }).click()
  await page.locator('main canvas').first().click()
  await expect(inspector(page).getByText("In a frame from another site, so it can't be picked.")).toBeVisible()
  await expect(page.getByRole('button', { name: 'Pick an element' })).toHaveAttribute('aria-pressed', 'true')
})

test('what is picked is held as hovered until something else is', async ({ page, open }) => {
  const backend = await open(answers)
  const held = () => backend.calls.filter(([name]) => name === 'panes.HoldAs').map(([, states]) => states)
  await page.getByRole('button', { name: 'Build' }).click()
  await page.locator('main canvas').first().click()
  const hold = inspector(page).getByRole('region', { name: 'Hold it as' })
  await expect(hold.locator('summary')).toContainText('as it is')
  await hold.locator('summary').click()
  const states = hold.getByRole('group', { name: 'Hold it as' })
  await states.getByRole('button', { name: 'Hovered' }).click()
  await states.getByRole('button', { name: 'Pressed' }).click()
  await expect(states.getByRole('button', { name: 'Pressed' })).toHaveAttribute('aria-pressed', 'true')
  await states.getByRole('button', { name: 'Hovered' }).click()
  await page.keyboard.press('Control+k')
  await page.keyboard.type('hold it as visited')
  await page.keyboard.press('Enter')
  await expect.poll(held).toEqual([['hover'], ['hover', 'active'], ['active'], ['active', 'visited']])
  // Go lets go of it by itself, and the window says so.
  await page.getByRole('button', { name: 'Pick an element' }).click()
  await page.locator('main canvas').first().click()
  await expect(states.getByRole('button', { name: 'Pressed' })).toHaveAttribute('aria-pressed', 'false')
})

test('two colours are picked, copied and compared', async ({ page, open }) => {
  const taken = ['#c81040', '#ffffff']
  const backend = await open({ ...answers, 'panes.ColourAt': () => taken.shift() })
  await page.keyboard.press('Control+k')
  await page.keyboard.type('pick a colour')
  await page.keyboard.press('Enter')
  const own = page.getByRole('region', { name: 'Colours' })
  await expect(own.getByRole('button', { name: 'Colour, from a pane' })).toHaveAttribute('aria-pressed', 'true')
  const canvas = page.locator('main canvas').nth(1)
  await canvas.hover()
  await expect(outlines(page)).toHaveCount(0)
  await canvas.click()
  await expect(own.getByLabel('Colour', { exact: true })).toHaveValue('#c81040')
  await expect(own.getByRole('group', { name: 'Copy colour as' }).getByRole('button')).toHaveText(['#c81040', 'rgb(200 16 64)', 'hsl(344 85% 42%)', /^oklch\(/])
  const [, pane, x, y] = backend.calls.find(([name]) => name === 'panes.ColourAt')! as [string, number, number, number]
  expect(pane).toBe(2)
  expect(Math.abs(x - 640) + Math.abs(y - 400)).toBeLessThan(6)
  await own.getByRole('button', { name: 'Beside it, from a pane' }).click()
  await canvas.click()
  await expect(own.getByRole('status')).toHaveText('5.82:1 Enough for any text (AA).')
  // One can be typed as well.
  await own.getByLabel('Beside it', { exact: true }).fill('rgb(200 16 64)')
  await expect(own.getByRole('status')).toHaveText('1:1 Too faint for text or icons.')
  await own.getByLabel('Beside it', { exact: true }).fill('nothing')
  await expect(own.getByText("That isn't a colour")).toBeVisible()
  expect(backend.calls.filter(([name, , , , pick]) => name === 'panes.Point' && pick)).toEqual([])
})

test('the inspector says what a screen reader is told, or why it is told nothing', async ({ page, open }) => {
  const heard = { problem: '', left: '', role: 'button', name: 'More', from: 'contents', about: '', value: '', states: ['not expanded', 'opens menu'] }
  let answer = heard
  let picks = 0
  await open({ ...answers, 'panes.Heard': () => answer, 'panes.Point': () => ({ ...shelf, name: `button#b${picks++}` }) })
  await page.getByRole('button', { name: 'Build' }).click()
  await page.locator('main canvas').first().click()
  const told = page.getByRole('region', { name: 'What a screen reader is told' })
  await expect(told).toContainText('More')
  await expect(told).toContainText('from its words')
  await expect(told).toContainText('not expanded, opens menu')

  answer = { ...heard, name: '', from: '', states: [] }
  await page.getByRole('button', { name: 'Pick an element' }).click()
  await page.locator('main canvas').first().click({ position: { x: 9, y: 9 } })
  await expect(told).toContainText('None, and it needs one')
  answer = { ...heard, left: 'ariaHiddenElement' }
  await page.getByRole('button', { name: 'Pick an element' }).click()
  await page.locator('main canvas').first().click({ position: { x: 5, y: 5 } })
  await expect(told).toContainText('Nothing. Its aria-hidden hides it.')
})
