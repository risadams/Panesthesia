import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
]
const by = (pane: number, more = {}) => ({ pane, state: 'done', why: '', status: 200, size: 6100, cached: false, began: 0, took: 18, ...more })
const request = (id: number, name: string, kind: string, all: object[], method = 'GET') => ({ id, method, address: `http://localhost/${name}`, name, kind, by: all })
const requests = [
  request(1, 'shop.css', 'Stylesheet', [by(1), by(2)]),
  request(2, 'hours', 'Fetch', [by(1, { status: 404, size: 200 }), by(2, { state: 'failed', status: 0, size: 0, why: 'net::ERR_FAILED' })], 'POST'),
  request(3, 'wide.jpg', 'Image', [by(2, { cached: true, size: 0 })]),
]
const speed = (pane: number, more = {}) => ({ pane, problem: '', answer: 20, first: 210, largest: 1420, loaded: 900, jumps: 0, ...more })
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Requests': requests, 'panes.Speeds': [speed(1), speed(2, { jumps: 0.14, largest: 0 })] }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('what the pages ask for is one list, with what came of it in each pane', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: 'Debug' }).click()
  await page.getByRole('button', { name: 'Network' }).click()
  const rows = page.getByRole('region', { name: 'Requests' }).locator('tbody tr')
  await expect(rows).toHaveCount(3)
  await expect(rows.nth(0)).toHaveText(/shop\.css\s*200\s*Stylesheet\s*6\.1 kB\s*18 ms\s*Every pane/)
  await expect(rows.nth(1)).toHaveText(/POST\s*hours\s*404, Failed/)
  await expect(rows.nth(2)).toHaveText(/wide\.jpg\s*200\s*Image\s*Cached\s*18 ms\s*1280/)
  await rows.nth(2).getByRole('button').click()
  await expect(page.locator('.more')).toContainText('http://localhost/wide.jpg')
  await expect(page.locator('.more')).toContainText("390 Didn't ask for it")
  await page.getByRole('button', { name: 'What went wrong' }).click()
  await expect(rows).toHaveCount(1)
  await rows.nth(0).getByRole('button').click()
  await expect(page.locator('.more')).toContainText('Failed, net::ERR_FAILED')
})

test('it is asked for when there is something new, and only while it shows', async ({ page, open }) => {
  let now: object[] = []
  const backend = await open({ ...answers, 'panes.Requests': () => now })
  const asked = () => backend.calls.filter(([name]) => name === 'panes.Requests').length
  await say(page, 'fetched', 0)
  await page.getByRole('button', { name: 'Debug' }).click()
  await expect(page.getByRole('region', { name: 'Console' })).toBeVisible()
  expect(asked()).toBe(0)
  await page.getByRole('button', { name: 'Network' }).click()
  await expect(page.getByText('The pages have asked for nothing yet.')).toBeVisible()
  now = requests
  await say(page, 'fetched', 1)
  await expect(page.getByText('shop.css')).toBeVisible()
  // Debug opens the one that was open last.
  await page.getByRole('button', { name: 'Debug' }).click()
  await expect(page.getByText('shop.css')).toHaveCount(0)
  await page.getByRole('button', { name: 'Debug' }).click()
  await expect(page.getByText('shop.css')).toBeVisible()
})

test('how fast the page was is beside the other panes', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: 'Debug' }).click()
  await page.getByRole('button', { name: 'Speed' }).click()
  const row = (name: string) => page.getByRole('row', { name }).getByRole('cell')
  await expect(row('First text')).toHaveText(['210 ms', '210 ms'])
  await expect(row('Largest item')).toHaveText(['1.42 s', '–'])
  await expect(row('Page jumps')).toHaveText(['0.00', '0.14'])
  await expect(row('Requests')).toHaveText(['2', '3'])
  await expect(row('Size')).toHaveText(['6.3 kB', '6.1 kB'])
  await page.getByRole('button', { name: 'Pick Laptop' }).click()
  await expect(page.getByRole('figure').nth(1)).toHaveClass(/picked/)
})
