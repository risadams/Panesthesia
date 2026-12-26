import { say } from './backend'
import { expect, test } from './support'

const panes = [{ id: 1, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }]
const none = { folder: '', changed: [], more: 0, styles: false, problem: '' }
const bakery = { ...none, folder: 'C:\\sites\\bakery' }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a folder is watched until it is stopped, and what changed in it is said', async ({ page, open }) => {
  const backend = await open({ 'panes.Panes': panes, 'panes.Show': null, 'panes.Watch': bakery, 'panes.Unwatch': null })
  await page.getByRole('button', { name: 'Watch a folder' }).click()
  const on = page.getByRole('button', { name: 'Watching bakery' })
  await expect(on).toHaveAttribute('aria-pressed', 'true')
  const said = page.locator('footer').getByRole('status')
  await say(page, 'watched', { ...bakery, changed: ['css/shop.css'], styles: true })
  await expect(said).toHaveText('css/shop.css changed, so the styles loaded again.')
  await say(page, 'watched', { ...bakery, changed: ['a.html', 'b.html', 'c.js'], more: 4 })
  await expect(said).toHaveText('a.html, b.html, c.js and 4 more changed, so the pages loaded again.')
  await on.click()
  await expect(page.getByRole('button', { name: 'Watch a folder' })).toHaveAttribute('aria-pressed', 'false')
  expect(backend.calls.filter(([name]) => name === 'panes.Unwatch')).toHaveLength(1)
})

test('one that is gone is no longer watched, and none chosen changes nothing', async ({ page, open }) => {
  await open({ 'panes.Panes': panes, 'panes.Show': null, 'panes.Watched': bakery, 'panes.Watch': none, 'panes.Unwatch': null })
  await expect(page.getByRole('button', { name: 'Watching bakery' })).toBeVisible()
  await say(page, 'watched', { ...none, problem: 'the folder that was watched is gone' })
  await expect(page.getByRole('alert')).toContainText('The folder that was watched is gone.')
  await page.getByRole('button', { name: 'Watch a folder' }).click()
  await expect(page.getByRole('button', { name: 'Watch a folder' })).toHaveAttribute('aria-pressed', 'false')
})

test('a folder is opened as a site, from a button or by its path', async ({ page, open }) => {
  let chosen = ''
  let now = none
  const backend = await open({
    'panes.Panes': panes,
    'panes.Show': null,
    'panes.Watched': () => now,
    'panes.OpenFolder': () => chosen,
    'panes.Open': (typed: string) => {
      now = { ...none, folder: typed }
      return 'http://127.0.0.1:49200/'
    },
  })
  const button = page.getByRole('button', { name: 'Open a folder' })
  const field = page.getByRole('combobox', { name: 'Address' })
  const asked = () => backend.calls.filter(([name]) => name === 'panes.Watched').length
  await expect.poll(asked).toBeGreaterThan(0)
  const before = asked()
  await button.click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.OpenFolder')).toHaveLength(1)
  await expect.poll(asked).toBeGreaterThan(before) // It has heard that nothing is watched.
  await expect(field).toHaveValue('')
  chosen = 'http://127.0.0.1:49200/'
  now = bakery
  await button.click()
  await expect(field).toHaveValue(chosen)
  await expect(page.getByRole('button', { name: 'Watching bakery' })).toBeVisible()
  await expect(button).toHaveCount(0)

  await field.fill('C:\\sites\\shop')
  await field.press('Enter')
  await expect(field).toHaveValue(chosen)
  await expect(page.getByRole('button', { name: 'Watching shop' })).toBeVisible()
})
