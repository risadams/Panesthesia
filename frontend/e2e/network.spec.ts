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
const speed = (pane: number, more = {}) => ({ pane, problem: '', answer: 20, first: 210, largest: 1420, loaded: 900, jumps: 0, press: 0, big: { layer: 0, name: '', by: 0 }, jumped: [], ...more })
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

test('the list is narrowed by words and by kind', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: 'Debug' }).click()
  await page.getByRole('button', { name: 'Network' }).click()
  const rows = page.getByRole('region', { name: 'Requests' }).locator('tbody tr')
  await page.getByLabel('Find a request').fill('post 404')
  await expect(rows).toHaveText([/hours/])
  await page.getByLabel('Find a request').fill('')
  await page.getByRole('combobox', { name: 'Kind' }).selectOption('Pictures')
  await expect(rows).toHaveText([/wide\.jpg/])
  await page.getByRole('combobox', { name: 'Kind' }).selectOption('Fonts')
  await expect(page.getByText('No request is like that.')).toBeVisible()
})

test('headers show, and what may sign someone in only when it is asked for', async ({ page, open }) => {
  const headers = {
    sent: [{ name: 'Accept', value: '*/*', covered: false }, { name: 'Cookie', value: '', covered: true }],
    got: [{ name: 'content-type', value: 'text/css', covered: false }],
  }
  const backend = await open({ ...answers, 'panes.HeadersOf': headers, 'panes.Uncover': 'basket=3' })
  await page.getByRole('button', { name: 'Debug' }).click()
  await page.getByRole('button', { name: 'Network' }).click()
  await page.getByRole('button', { name: 'shop.css' }).click()
  await page.getByRole('button', { name: 'Headers in Laptop' }).click()
  const shown = page.getByRole('group', { name: 'Headers' })
  await expect(shown).toContainText('text/css')
  await expect(shown).not.toContainText('basket=3')
  await shown.getByRole('button', { name: 'Show Cookie' }).click()
  await expect(shown).toContainText('basket=3')
  expect(backend.calls.filter(([name]) => name === 'panes.Uncover')).toEqual([['panes.Uncover', 1, 2, true, 'Cookie']])
  await shown.getByRole('button', { name: 'Cover Cookie' }).click()
  await expect(shown).not.toContainText('basket=3')
  // One that has gone says so.
  await page.getByRole('button', { name: 'Headers in Laptop' }).click()
  await expect(shown).toHaveCount(0)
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

test('what the largest item is and what jumped are outlined at a press', async ({ page, open }) => {
  const backend = await open({
    ...answers,
    'panes.Speeds': [speed(1, { big: { layer: 12, name: 'img.wide', by: 0 }, jumps: 0.2, jumped: [{ layer: 14, name: 'p#hours', by: 0.2 }] }), speed(2, { press: 240 })],
    'panes.PointLayer': { name: 'img.wide', path: [], shapes: [{ pane: 1, problem: '', box: { x: 0, y: 0, width: 300, height: 200 }, margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 1, styles: [] }] },
  })
  await page.getByRole('button', { name: 'Debug' }).click()
  await page.getByRole('button', { name: 'Speed' }).click()
  await expect(page.getByRole('row', { name: 'Answer to a press' }).getByRole('cell')).toHaveText(['Press something', '240 ms'])
  await expect(page.getByRole('button', { name: 'p#hours' })).toBeVisible()
  await page.getByRole('button', { name: 'img.wide' }).click()
  await expect(page.locator('main .outline')).toHaveCount(1)
  expect(backend.calls.find(([name]) => name === 'panes.PointLayer')).toEqual(['panes.PointLayer', 1, 12, true])
  await page.getByRole('button', { name: 'Close' }).click()
  await expect(page.locator('main .outline')).toHaveCount(0)
})
