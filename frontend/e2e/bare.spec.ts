import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 390, height: 844 }, { ...plain, id: 2, width: 1280, height: 800 }]
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('one key leaves only the panes, and brings the tools back', async ({ page, open }) => {
  await open(answers)
  const tools = [page.getByRole('navigation', { name: 'Tools' }), page.getByLabel('Address'), page.getByRole('toolbar', { name: 'Canvas' }), page.getByText('2 awake'), page.getByRole('heading', { name: 'Console' })]
  await page.getByRole('button', { name: /^Debug/ }).click()
  const before = await page.locator('main').boundingBox()
  await page.keyboard.press('Control+Shift+H')
  await expect(page.getByRole('figure')).toHaveCount(2)
  for (const tool of tools) await expect(tool).toBeHidden()
  const size = page.viewportSize()
  await expect.poll(() => page.locator('main').boundingBox()).toEqual({ x: 0, y: 0, ...size })
  await page.keyboard.press('Control+Shift+H')
  await expect(page.getByRole('navigation', { name: 'Tools' })).toBeVisible()
  await expect.poll(() => page.locator('main').boundingBox()).toEqual(before)
})

test('the way back can be pressed, and opening a tool is one as well', async ({ page, open }) => {
  await open(answers)
  const rail = page.getByRole('navigation', { name: 'Tools' })
  await page.getByRole('button', { name: 'Look' }).click()
  await page.getByRole('button', { name: /^Hide the tools/ }).click()
  await expect(rail).toBeHidden()
  await page.getByRole('button', { name: /^Show the tools/ }).click()
  await expect(rail).toBeVisible()

  await page.keyboard.press('Control+Shift+H')
  await page.keyboard.press('Control+K')
  await page.keyboard.type('show network')
  await page.keyboard.press('Enter')
  await expect(rail).toBeVisible()

  await page.keyboard.press('Control+Shift+H')
  await expect(rail).toBeHidden()
  await page.keyboard.press('Control+L')
  await expect(page.getByLabel('Address')).toBeFocused()
})

test('what waits for an answer shows without the tools', async ({ page, open }) => {
  await open({ ...answers, 'agent.State': { on: true, command: '', address: '', token: '', agent: 'Claude', wants: { id: 1, site: 'localhost:5173', address: 'http://localhost:5173/', acts: false }, did: [] } })
  await page.keyboard.press('Control+Shift+H')
  await expect(page.getByRole('navigation', { name: 'Tools' })).toBeHidden()
  await expect(page.getByRole('button', { name: 'Allow', exact: true })).toBeVisible()
})

test('the window stays on top until it is let go', async ({ page, open }) => {
  const backend = await open(answers)
  await page.getByRole('button', { name: 'Look' }).click()
  const above = page.getByRole('checkbox', { name: 'Keep the window on top' })
  await above.click()
  await expect(above).toBeChecked()
  await expect(page.getByText('The window stays on top.')).toBeVisible()
  await above.click()
  await expect(above).not.toBeChecked()
  expect(backend.window.map(({ args }) => args)).toEqual([{ alwaysOnTop: true }, { alwaysOnTop: false }])
})
