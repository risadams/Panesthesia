import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const pane = { id: 1, width: 800, height: 600, touch: false, scheme: '', motion: '', agent: '' }
const answers = { 'panes.Panes': [pane, { ...pane, id: 2, width: 400 }], 'panes.Show': null, 'panes.Input': null }
const at = { pane: 1, x: 100, y: 40, width: 200, height: 30, value: '', min: '', max: '', step: '', options: null, selected: -1 }
const option = (label: string, group = '', more = {}) => ({ label, group, disabled: false, hidden: false, ...more })
const countries = {
  ...at,
  kind: 'select',
  selected: 0,
  options: [option('Choose one'), option('Belgium', 'Near'), option('Netherlands', 'Near'), option('Secret', 'Near', { hidden: true }), option('New Zealand', 'Far'), option('Antarctica', 'Far', { disabled: true })],
}

const canvas = (page: Page) => page.getByLabel('The page at 800 by 600')
const field = (page: Page) => page.getByLabel('Typing for the 800 by 600 pane')

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test.describe('with an engine that opens pickers', () => {
  test.skip(({ browserName }) => browserName === 'webkit', 'it shows the field instead, as tested below')

  test('a drop-down opens over its place in the page, and says what was chosen', async ({ page, open }) => {
    const backend = await open(answers)
    const inputs = () => backend.calls.filter(([name]) => name === 'panes.Input').flatMap(([, id, events]) => (events as { kind: string; text?: string }[]).filter(({ kind }) => kind === 'choose').map(({ text }) => [id, text]))
    await canvas(page).hover({ position: { x: 100, y: 30 } })
    await page.mouse.down()
    await say(page, 'asked', countries)
    const list = page.getByRole('combobox', { name: 'Choose' })
    await expect(list).toBeAttached()
    // It waits for the button, or the release might choose something.
    expect(await list.evaluate((element) => element.matches(':open'))).toBe(false)
    await page.mouse.up()
    await expect.poll(() => list.evaluate((element) => element.matches(':open'))).toBe(true)
    const [box, around] = [await list.boundingBox(), await canvas(page).boundingBox()]
    const zoom = around!.width / 800
    for (const [got, inPage] of [[box!.x - around!.x, 100], [box!.y - around!.y, 40], [box!.width, 200], [box!.height, 30]]) expect(Math.abs(got - inPage * zoom)).toBeLessThan(1)
    expect(await list.evaluate((element: HTMLSelectElement) => [...element.options].map((o) => `${(o.parentElement as HTMLOptGroupElement).label ?? ''}:${o.label}${o.disabled ? '!' : ''}`))).toEqual([
      ':Choose one', 'Near:Belgium', 'Near:Netherlands', 'Far:New Zealand', 'Far:Antarctica!',
    ])
    await page.keyboard.press('ArrowDown')
    await page.keyboard.press('ArrowDown')
    await page.keyboard.press('ArrowDown')
    await page.keyboard.press('Enter')
    await expect.poll(inputs).toEqual([[1, '4']])
    await expect(list).toBeHidden()
    await expect(field(page)).toBeFocused()
  })

  test('a drop-down closed without a choice gives the typing back', async ({ page, open }) => {
    const backend = await open(answers)
    await canvas(page).click()
    await say(page, 'asked', countries)
    const list = page.getByRole('combobox', { name: 'Choose' })
    await expect.poll(() => list.evaluate((element) => element.matches(':open'))).toBe(true)
    await page.keyboard.press('Escape')
    await expect(list).toBeHidden()
    await expect(field(page)).toBeFocused()
    expect(JSON.stringify(backend.calls)).not.toContain('choose')
  })

  test('a drop-down closed as soon as it opens gives the typing back too', async ({ page, open }) => {
    await open(answers)
    await page.evaluate(() => {
      // Closes each one before anything can look.
      const show = HTMLSelectElement.prototype.showPicker
      HTMLSelectElement.prototype.showPicker = function () {
        show.call(this)
        const { display } = this.style
        this.style.display = 'none'
        void this.offsetWidth
        this.style.display = display
      }
    })
    await canvas(page).click()
    await say(page, 'asked', countries)
    await expect(page.getByRole('combobox', { name: 'Choose' })).toBeHidden()
    await expect(field(page)).toBeFocused()
  })

  test('a calendar opens with the limits the page gives', async ({ page, open }) => {
    await open(answers)
    await canvas(page).click()
    await say(page, 'asked', { ...at, kind: 'date', value: '2026-05-17', min: '2026-01-01', max: '2026-12-31' })
    const day = page.locator('input[type=date]')
    await expect.poll(() => day.evaluate((element) => element.matches(':open'))).toBe(true)
    await expect(day).toHaveValue('2026-05-17')
    await expect(day).toHaveAttribute('max', '2026-12-31')
    // It goes when the page does.
    await say(page, 'asked', { ...at, kind: '' })
    await expect(day).toBeHidden()
  })
})

test('suggestions are taken with the arrows, and typing goes on', async ({ page, open }) => {
  const backend = await open(answers)
  const sent = () => backend.calls.filter(([name]) => name === 'panes.Input').flatMap(([, , events]) => (events as { kind: string; key?: string; text?: string }[]).filter(({ kind }) => ['keydown', 'keyup', 'choose'].includes(kind)).map(({ kind, key, text }) => `${kind} ${key ?? text}`))
  await canvas(page).click()
  await say(page, 'asked', { ...at, kind: 'suggestions', options: [option('Apple'), option('Apricot'), option('Banana', 'Long and yellow')] })
  const list = page.getByRole('listbox', { name: 'Suggestions' })
  await expect(list.getByRole('option')).toHaveText(['Apple', 'Apricot', 'Banana Long and yellow'])
  await expect(field(page)).toBeFocused()
  await page.keyboard.press('a')
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('ArrowDown')
  await expect(list.getByRole('option', { selected: true })).toHaveText('Apricot')
  await page.keyboard.press('Enter')
  await expect(list).toBeHidden()
  await expect.poll(sent).toEqual(['keydown a', 'keyup a', 'choose Apricot'])
  // With none shown, the arrows are the page's again.
  await page.keyboard.press('ArrowDown')
  await expect.poll(sent).toEqual(['keydown a', 'keyup a', 'choose Apricot', 'keydown ArrowDown', 'keyup ArrowDown'])
})

test('a suggestion can be pressed', async ({ page, open }) => {
  const backend = await open(answers)
  await canvas(page).click()
  await say(page, 'asked', { ...at, kind: 'suggestions', options: [option('Apple'), option('Apricot')] })
  await page.getByRole('option', { name: 'Apricot' }).click()
  await expect.poll(() => JSON.stringify(backend.calls)).toContain('{"kind":"choose","text":"Apricot"}')
  await expect(field(page)).toBeFocused()
})

test('the words on a tooltip are those of the pane that is used', async ({ page, open }) => {
  await open(answers)
  await say(page, 'tipped', { pane: 1, text: 'Where to send it' })
  await expect(canvas(page)).toHaveAttribute('title', 'Where to send it')
  await expect(page.getByLabel('The page at 400 by 600')).not.toHaveAttribute('title')
  await say(page, 'tipped', { pane: 1, text: '' })
  await expect(canvas(page)).not.toHaveAttribute('title')
})

test("where the engine can't open a picker, the field is shown to be pressed", async ({ page, open }) => {
  await page.addInitScript(() => {
    for (const kind of [HTMLSelectElement, HTMLInputElement]) delete (kind.prototype as Partial<HTMLInputElement>).showPicker
  })
  const backend = await open(answers)
  await canvas(page).click()
  await say(page, 'asked', countries)
  const list = page.getByRole('combobox', { name: 'Choose' })
  await expect(list).toHaveCSS('opacity', '1')
  await list.selectOption('Netherlands')
  await expect.poll(() => JSON.stringify(backend.calls)).toContain('{"kind":"choose","text":"2"}')
  await expect(list).toBeHidden()
})
