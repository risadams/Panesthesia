import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 390, height: 844 }, { ...plain, id: 2, width: 1024, height: 600, touch: true }]
const phones = { name: 'Phones', row: true, address: '', panes }
const options = { start: 'left', set: '', browser: '', devices: [] as object[] }
const till = { name: 'Till', width: 1024, height: 600, touch: true }
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Sets': [phones], 'panes.Choose': (wanted: unknown) => wanted }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('what the app starts with and the browser it uses are chosen', async ({ page, open }) => {
  const backend = await open(answers)
  const chosen = () => backend.calls.filter(([name]) => name === 'panes.Choose').at(-1)?.[1]
  await page.getByRole('button', { name: 'Options' }).click()
  const dialog = page.getByRole('dialog', { name: 'Options' })
  await expect(dialog).toContainText("The panes don't warn you of dangerous sites")
  await dialog.getByLabel('Start with').selectOption({ label: 'Phones' })
  await expect.poll(chosen).toEqual({ ...options, start: 'set', set: 'Phones' })
  await dialog.getByLabel('Start with').selectOption({ label: 'The panes, without a page' })
  await expect.poll(chosen).toEqual({ ...options, start: 'panes' })

  await expect(dialog.getByText('This counts from the next start.')).toHaveCount(0)
  await dialog.getByLabel('Draw the panes with').selectOption('Edge')
  await expect.poll(chosen).toEqual({ ...options, start: 'panes', browser: 'Edge' })
  await expect(dialog.getByText('This counts from the next start.')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(dialog).toHaveCount(0)
  await page.keyboard.press('Control+,')
  await expect(dialog.getByLabel('Draw the panes with')).toHaveValue('Edge')
})

test('the window follows the computer again', async ({ page, open }) => {
  await page.emulateMedia({ colorScheme: 'light' })
  await open(answers)
  const root = page.locator('html')
  await page.getByRole('button', { name: 'Use the dark window' }).click()
  await expect(root).toHaveAttribute('data-theme', 'dark')
  await page.getByRole('button', { name: 'Options' }).click()
  await page.getByRole('dialog').getByLabel('Window').selectOption({ label: 'As this computer' })
  await expect(root).not.toHaveAttribute('data-theme')
  await open(answers)
  await expect(page.getByRole('button', { name: 'Use the dark window' })).toBeVisible()
})

test('a size of your own is offered, and names the panes that have it', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.Add': { ...plain, ...till, id: 3 } })
  await page.getByRole('button', { name: 'Options' }).click()
  const dialog = page.getByRole('dialog', { name: 'Options' })
  await dialog.getByLabel('Name').fill('Till')
  await dialog.getByLabel('Width').fill('1024')
  await dialog.getByLabel('Height').fill('600')
  await dialog.getByLabel('Touch').check()
  await dialog.getByRole('button', { name: 'Add' }).click()
  await expect(dialog.getByRole('listitem')).toHaveText(/Till\s*1024 × 600, touch/)
  await page.keyboard.press('Escape')

  await page.getByRole('button', { name: 'Add a pane' }).click()
  await page.getByRole('dialog', { name: 'Add a pane' }).getByRole('button', { name: /^Till/ }).click()
  await expect(page.locator('footer').getByRole('status')).toHaveText('Added Till, 1024 wide.')
  expect(backend.calls.find(([name]) => name === 'panes.Add')?.[1]).toMatchObject({ width: 1024, height: 600, touch: true })

  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: 'Options' }).click()
  await dialog.getByRole('button', { name: 'Remove Till' }).click()
  await expect(dialog.getByText('None yet.')).toBeVisible()
})

test('a choice that is refused says why, and a browser that is not there cannot be chosen', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Browsers': ['Chrome'],
    'panes.Choose': () => {
      throw new Error('there is a size called Till already')
    },
  })
  await page.getByRole('button', { name: 'Options' }).click()
  const dialog = page.getByRole('dialog', { name: 'Options' })
  await expect(dialog.getByRole('option', { name: 'Edge, not installed' })).toBeDisabled()
  await dialog.getByLabel('Name').fill('till')
  await dialog.getByRole('button', { name: 'Add' }).click()
  await expect(dialog.getByRole('alert')).toContainText('there is a size called Till already')
  await expect(dialog.getByLabel('Name')).toHaveValue('till')
})

test('a set that the app starts with brings its layout', async ({ page, open }) => {
  await open({ ...answers, 'panes.Options': { ...options, start: 'set', set: 'Phones' } })
  await expect(page.getByRole('button', { name: 'Row', exact: true })).toHaveAttribute('aria-pressed', 'true')
})
