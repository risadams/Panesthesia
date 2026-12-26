import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const answers = {
  'panes.Panes': [{ ...plain, id: 1, width: 390, height: 844 }, { ...plain, id: 2, width: 1280, height: 800 }],
  'panes.Show': null,
  'panes.Input': null,
  'panes.Change': null,
  'panes.Add': (pane: object) => ({ ...pane, id: 3 }),
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a tool is found by typing, and used with the keys alone', async ({ page, open }) => {
  const backend = await open(answers)
  const dialog = page.getByRole('dialog', { name: 'Find a tool' })
  await page.keyboard.press('Control+k')
  const field = dialog.getByRole('combobox')
  await expect(field).toBeFocused()
  await page.keyboard.type('tablet')
  await expect(dialog.getByRole('option').nth(0)).toHaveText(/^Add Tablet/)
  await expect(dialog.getByRole('option').nth(1)).toHaveText(/^Add Large tablet/)
  await page.keyboard.press('ArrowDown')
  await expect(dialog.getByRole('option', { selected: true })).toHaveText(/Large tablet/)
  await expect(field).toHaveAttribute('aria-activedescendant', (await dialog.getByRole('option', { selected: true }).getAttribute('id'))!)
  await page.keyboard.press('ArrowUp')
  await page.keyboard.press('Enter')
  await expect(dialog).toHaveCount(0)
  await expect.poll(() => backend.calls.find(([name]) => name === 'panes.Add')?.[1]).toMatchObject({ width: 768, height: 1024 })

  await page.keyboard.press('Control+k')
  await page.keyboard.type('no such thing')
  await expect(dialog.getByRole('status')).toContainText('Nothing is called that')
  await page.keyboard.press('Enter')
  await expect(dialog).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(dialog).toHaveCount(0)
})

test('it can be pressed, and a press beside it closes it', async ({ page, open }) => {
  await open(answers)
  const dialog = page.getByRole('dialog', { name: 'Find a tool' })
  const opener = page.getByRole('button', { name: 'Find a tool' })
  await opener.click()
  await dialog.getByRole('option', { name: 'Focus on Laptop' }).click()
  await expect(page.getByRole('button', { name: 'Show all 2 panes' })).toBeVisible()
  await opener.click()
  await page.mouse.click(10, 500)
  await expect(dialog).toHaveCount(0)
  await opener.click()
  await page.keyboard.type('address')
  await page.keyboard.press('Enter')
  await expect(page.getByLabel('Address')).toBeFocused()
})

test('every pane is changed at once', async ({ page, open }) => {
  const backend = await open(answers)
  await page.keyboard.press('Control+Shift+P')
  await page.keyboard.type('every dark')
  await page.keyboard.press('Enter')
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Change').map(([, pane]) => pane)).toEqual([
    { ...plain, id: 1, width: 390, height: 844, scheme: 'dark' },
    { ...plain, id: 2, width: 1280, height: 800, scheme: 'dark' },
  ])
})

test('a page that is typed in keeps its own Ctrl K, and gets the keys back', async ({ page, open }) => {
  const backend = await open(answers)
  const dialog = page.getByRole('dialog', { name: 'Find a tool' })
  const downs = () => backend.calls.filter(([name]) => name === 'panes.Input').flatMap(([, , events]) => events as { kind: string; key?: string }[]).filter(({ kind }) => kind === 'keydown').map(({ key }) => key)
  await say(page, 'went', { pane: 1, address: 'http://localhost:5173/', loading: false, back: false, forward: false, crashed: false, turn: 1 })
  await page.getByLabel('The page at 390 by 844').click()
  await page.keyboard.press('Control+k')
  await expect.poll(downs).toEqual(['Control', 'k'])
  await expect(dialog).toHaveCount(0)
  await page.keyboard.press('Control+Shift+P')
  await expect(dialog).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.getByLabel('Typing for the 390 by 844 pane')).toBeFocused()
  expect(downs()).not.toContain('P')
})
