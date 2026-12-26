import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
]
const shape = (pane: number, size = '16px') => ({
  pane, problem: '', box: { x: 20, y: 40, width: 300, height: 72 }, margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 1, styles: [{ name: 'font-size', value: size }],
})
const line = (name: string, value: string, more = {}) => ({ name, value, off: false, wrong: false, ...more })
const where = (head: string) => ({ site: 'http://localhost', sheet: 'http://localhost/shop.css', head, nth: 0 })
const rules = [
  { where: where('.shelf {'), file: 'shop.css', address: 'http://localhost/shop.css', line: 12, around: ['@media (min-width: 640px)'], selector: '.shelf', fixed: false, declarations: [line('color', 'red'), line('margin', '4px', { off: true }), line('gap', 'many', { wrong: true })] },
  { where: where('div {'), file: 'a script', address: '', line: 0, around: [], selector: 'div', fixed: true, declarations: [line('color', 'green')] },
]
const change = { id: 7, file: 'shop.css', line: 12, around: ['@media (min-width: 640px)'], selector: '.shelf', now: ['color: blue'], gone: ['color: red'], missing: [2] }
const answers = {
  'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Edit': null, 'panes.Revert': null,
  'panes.Point': { name: 'div.shelf', path: ['html'], shapes: [shape(1), shape(2)] }, 'panes.Rules': rules,
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

async function pick(page: Page) {
  await page.getByRole('button', { name: /^Build/ }).click()
  await page.locator('main canvas').first().click()
  const css = page.getByRole('region', { name: 'Its CSS' })
  await expect(css.locator('.rule')).toHaveCount(2)
  return css
}

test('the rules are listed with where they are, and what counts', async ({ page, open }) => {
  await open(answers)
  const css = await pick(page)
  const [shelf, div] = [css.getByRole('group', { name: '.shelf' }), css.getByRole('group', { name: 'div' })]
  await expect(shelf).toContainText('shop.css:12')
  await expect(shelf).toContainText('@media (min-width: 640px)')
  await expect(shelf.getByRole('checkbox', { name: 'Use color: red' })).toBeChecked()
  await expect(shelf.getByRole('checkbox', { name: 'Use margin: 4px' })).not.toBeChecked()
  await expect(shelf.getByRole('button', { name: 'gap: many' })).toHaveAttribute('title', "The browser doesn't understand this")
  await expect(div.getByRole('button', { name: 'color: green' })).toHaveAttribute('title', 'Another line has more say')
  await expect(div.getByRole('button', { name: 'color: green' })).toBeDisabled()
  await expect(div).toContainText("Can't be changed here")
})

test('a line is turned off, rewritten, taken out and added', async ({ page, open }) => {
  const backend = await open(answers)
  const edits = () => backend.calls.filter(([name]) => name === 'panes.Edit').map(([, pane, where, change]) => [pane, (where as { head: string }).head, change])
  const shelf = (await pick(page)).getByRole('group', { name: '.shelf' })
  await shelf.getByRole('checkbox', { name: 'Use color: red' }).click()
  await expect.poll(edits).toEqual([[1, '.shelf {', { line: 0, text: 'color: red', off: true }]])

  const field = shelf.getByLabel('Line', { exact: true })
  await shelf.getByRole('button', { name: 'color: red' }).click()
  await expect(field).toBeFocused()
  await field.fill('color: blue')
  await field.press('Escape') // Never mind.
  await expect(field).toHaveCount(0)
  await shelf.getByRole('button', { name: 'color: red' }).click()
  await field.press('Enter') // As it was.
  await shelf.getByRole('button', { name: 'color: red' }).click()
  await field.fill('color: blue')
  await field.press('Enter')
  await shelf.getByRole('button', { name: 'margin: 4px' }).click()
  await field.fill('')
  await field.press('Enter')
  await shelf.getByRole('button', { name: 'Add a line to .shelf' }).click()
  await shelf.getByLabel('New line').fill('order: 2')
  await page.getByRole('heading', { name: 'div.shelf' }).click() // Leaving it keeps it.
  await expect.poll(edits).toEqual([
    [1, '.shelf {', { line: 0, text: 'color: red', off: true }],
    [1, '.shelf {', { line: 0, text: 'color: blue', off: false }],
    [1, '.shelf {', { line: 1, text: '', off: true }],
    [1, '.shelf {', { line: -1, text: 'order: 2', off: false }],
  ])
  expect(backend.calls.filter(([name]) => name === 'panes.Input')).toEqual([])
})

test('the rules are read again when the element looks different, and not when it only moves', async ({ page, open }) => {
  const backend = await open(answers)
  const read = () => backend.calls.filter(([name]) => name === 'panes.Rules').length
  await pick(page)
  const before = read()
  const moved = shape(1)
  await say(page, 'shaped', { ...moved, box: { ...moved.box, y: 10 } })
  await expect(page.locator('main .outline')).toHaveCount(2)
  await say(page, 'shaped', shape(1, '20px'))
  await expect.poll(read).toBe(before + 1)
  // A file that was saved can have other rules that look the same.
  await say(page, 'watched', { folder: 'C:\\bakery', changed: ['shop.css'], more: 0, styles: true, problem: '' })
  await expect.poll(read).toBe(before + 2)
})

test('what was changed is listed, undone, and said by the tool', async ({ page, open }) => {
  let now: object[] = []
  const backend = await open({ ...answers, 'panes.Changes': () => now })
  now = [change, { ...change, id: 8, selector: 'h1', missing: [] }]
  await say(page, 'changed', 2)
  await page.getByRole('button', { name: 'Build, 2 rules changed' }).click()
  await page.getByRole('button', { name: 'Changes', exact: true }).click()
  const changes = page.getByRole('region', { name: 'Changes' })
  await expect(changes).toContainText('No file is changed')
  await expect(changes).toContainText('Not in 1280')
  await changes.getByRole('button', { name: 'Undo the change to .shelf' }).click()
  await changes.getByRole('button', { name: 'Undo all' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Revert').map(([, id]) => id)).toEqual([7, 0])
  now = []
  await say(page, 'changed', 0)
  await expect(changes).toContainText('Nothing yet.')
  await expect(page.getByRole('button', { name: 'Build', exact: true })).toBeVisible()
})

test('a rule of one\'s own is written for a width', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.AddRule': null })
  await pick(page)
  await page.getByRole('region', { name: 'A rule of your own' }).locator('summary').click()
  const form = page.getByRole('form', { name: 'A rule of your own' })
  await expect(form.getByLabel('Selector')).toHaveValue('div.shelf')
  await form.getByLabel('Selector').fill('.shelf')
  await form.getByLabel('From').fill('640')
  await expect(form.getByRole('button', { name: 'Add the rule' })).toBeDisabled()
  await form.getByLabel('Lines').fill('color: teal; gap: 4px')
  await form.getByLabel('Lines').press('Enter')
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.AddRule')).toEqual([['panes.AddRule', 1, '.shelf', 640, 0, 'color: teal; gap: 4px']])
  await expect(form.getByLabel('Lines')).toHaveValue('')
})

test('the words of what is picked are changed, and listed with the rest', async ({ page, open }) => {
  const worded = { id: 9, kind: 'words', file: 'the words', line: 0, around: [], selector: 'div.shelf', now: [], gone: [], missing: [], from: 'Bread', to: 'Brot' }
  const own = { id: 10, kind: 'own', file: 'yours', line: 0, around: ['@media (min-width: 640px)'], selector: '.till', now: ['color: teal'], gone: [], missing: [] }
  const backend = await open({ ...answers, 'panes.Words': 'Bread', 'panes.Reword': null, 'panes.Changes': [worded, own] })
  await pick(page)
  const field = page.getByLabel('Its words')
  await expect(field).toHaveValue('Bread')
  await field.fill('Never')
  await field.press('Escape')
  await expect(field).toHaveValue('Bread')
  await field.fill('Brot')
  await field.press('Enter')
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Reword')).toEqual([['panes.Reword', 1, 'Brot']])
  await page.getByRole('button', { name: 'Changes', exact: true }).click()
  const changes = page.getByRole('region', { name: 'Changes' })
  await expect(changes.getByRole('heading', { name: '2 changes' })).toBeVisible()
  await expect(changes).toContainText('“Brot”')
  await changes.getByRole('button', { name: 'Undo the change to .till' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Revert')).toEqual([['panes.Revert', 10]])
})
