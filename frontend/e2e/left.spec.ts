import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 390, height: 844 }, { ...plain, id: 2, width: 1280, height: 800 }, { ...plain, id: 3, width: 1920, height: 1080 }]
const at = 'http://localhost:5173/menu'
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('the window comes back as it was left', async ({ page, open }) => {
  await open(answers)
  await expect(page.getByRole('figure')).toHaveCount(3)
  await page.getByRole('button', { name: 'Row', exact: true }).click()
  await page.getByRole('button', { name: 'Larger' }).click()
  const zoom = await page.getByRole('button', { name: 'Larger' }).locator('xpath=preceding-sibling::*[1]').textContent()
  await page.getByRole('checkbox', { name: 'Move together' }).uncheck()
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  await page.getByRole('button', { name: /^Debug/ }).click()
  await page.getByRole('button', { name: 'Speed', exact: true }).click()

  // Another launch, which numbers the panes anew.
  const backend = await open({ ...answers, 'panes.Panes': panes.map((pane) => ({ ...pane, id: pane.id + 10 })), 'panes.Resume': at })
  await expect(page.getByRole('button', { name: 'Row', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByRole('button', { name: 'Larger' }).locator('xpath=preceding-sibling::*[1]')).toHaveText(zoom ?? '')
  await expect(page.getByRole('checkbox', { name: 'Move together' })).not.toBeChecked()
  await expect(page.getByRole('button', { name: 'Panes', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByRole('button', { name: 'Speed', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByLabel('Address')).toHaveValue(at)
  expect(backend.calls.filter(([name]) => name === 'panes.Resume')).toHaveLength(1)
})

test('a pane that had the canvas has it again', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: /^Focus on/ }).nth(1).click()
  await expect(page.getByRole('figure')).toHaveCount(1)
  const backend = await open({ ...answers, 'panes.Panes': panes.map((pane) => ({ ...pane, id: pane.id + 10 })) })
  await expect(page.getByRole('figure')).toHaveCount(1)
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Focus').at(-1)?.[1]).toBe(12)
})

test('it says so when the page or the folder is not there any more', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Resume': () => {
      throw new Error("there is no folder at C:\\sites\\bakery")
    },
  })
  await expect(page.getByRole('alert')).toContainText('there is no folder at C:\\sites\\bakery')
  await expect(page.getByRole('figure')).toHaveCount(3)
})
