import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const pane = { id: 1, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }
const place = { pane: 1, address: 'https://www.bakery.example/', loading: false, back: false, forward: false, crashed: false }
const meta = (name: string, content: string) => ({ name, content })
const head = { address: place.address, title: 'Bakery', lang: 'en', canonical: '', picture: 'https://bakery.example/card.png', metas: [meta('description', 'Bread & <b>more</b>'), meta('og:image', '/card.png')] }
const found = { picture: { number: 7, problem: '', status: 200, width: 1200, height: 630, size: 214_000 }, robots: 'open' }
const answers = { 'panes.Panes': [pane], 'panes.Places': [place], 'panes.Show': null, 'panes.Input': null, 'panes.Head': head, 'panes.Behind': found }
const DOT = Buffer.from('R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7', 'base64')

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', async (route) => {
    // Pictures of panes are left waiting, as Go leaves them.
    if (route.request().url().endsWith('?card=7')) await route.fulfill({ contentType: 'image/gif', body: DOT })
  })
})

const show = (page: Page) => page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Share' }).click()
const card = (page: Page, name: string) => page.getByRole('article', { name })

test('a link is shown as each place would, and changes as its words do', async ({ page, open, stopped }) => {
  const backend = await open(answers)
  await show(page)
  await expect(card(page, 'Facebook')).toContainText('bakery.example Bakery Bread & <b>more</b>') // The site's words are only words.
  const picture = card(page, 'Facebook').locator('img')
  await expect(picture).toHaveJSProperty('naturalWidth', 1)
  await expect(card(page, 'Google').locator('img')).toHaveCount(0)
  expect(stopped).toEqual([])

  await page.getByRole('textbox', { name: 'Title' }).fill('Warm by seven')
  for (const name of ['Google', 'X', 'Slack', 'WhatsApp']) await expect(card(page, name)).toContainText('Warm by seven')
  await page.getByRole('button', { name: 'Undo', exact: true }).click()
  await expect(card(page, 'X')).toContainText('Bakery')
  // Neither typing nor waiting fetches the picture again. Another page does.
  await page.waitForTimeout(2500)
  const fetched = () => backend.calls.filter(([name]) => name === 'panes.Behind').length
  expect(fetched()).toBe(1)
  await say(page, 'went', { ...place, loading: true })
  await say(page, 'went', { ...place, loading: false })
  await expect.poll(fetched).toBe(2)
})

test('the tags say what is wrong with them', async ({ page, open }) => {
  await open(answers)
  await show(page)
  const row = (tag: string) => page.getByRole('row').filter({ has: page.getByRole('rowheader', { name: tag, exact: true }) })
  await expect(row('og:image')).toContainText('1200 × 630, 214 kB. Its address has to start with https://')
  await expect(row('og:image:alt')).toContainText("The picture isn't described")
  await expect(row('og:title')).toContainText('The title is used')
  await expect(row('robots')).toContainText('robots.txt lets this page be found')
  await expect(page.getByRole('button', { name: 'Copy the tags to add' })).toBeEnabled()
})

test('pictures of whole pages are saved, and what came of it is said', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.SavePages': (id: number) => (id ? { files: 1, cut: false, left: 0 } : { files: 5, cut: true, left: 1 }) })
  await show(page)
  await page.getByRole('button', { name: 'Pictures' }).click()
  const group = page.getByRole('group', { name: 'Save the whole page' })
  await group.getByRole('button', { name: '390' }).click()
  await expect(page.getByRole('status').last()).toHaveText('Saved the picture')
  await group.getByRole('button', { name: 'Every pane' }).click()
  await expect(page.getByRole('status').last()).toHaveText('Saved 5 pictures. A page was too large to have all of it. 1 pane has no page to picture')
  expect(backend.calls.filter(([name]) => name === 'panes.SavePages').map(([, id]) => id)).toEqual([1, 0])
})

test('a pane with no page has no link', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Places': [],
    'panes.Head': () => {
      throw new Error('only pages have a link to share')
    },
  })
  await show(page)
  await expect(page.getByRole('region', { name: 'Share' })).toContainText('No page is open in this pane.')
})

// One green pixel.
const PNG = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M/wHwAEBgIApD5fRAAAAABJRU5ErkJggg=='

const described = {
  blocks: [
    { from: 'JSON-LD', text: '{"@type": "Product", "name": "Rye <b>loaf</b>"}', cut: false },
    { from: 'JSON-LD', text: '{"@type": "Bakery",}', cut: false },
  ],
  manifest: {
    address: 'https://bakery.example/site.webmanifest', problem: '', faults: ['The start address is of another site'], name: 'Bakery', short: '', start: '/', display: 'browser', theme: '', back: '',
    icons: [{ address: '/a.png', sizes: '512x512', purpose: 'maskable', problem: '', status: 200, width: 192, height: 192, drawn: PNG }],
    kept: ['no-acceptable-icon:144'], touch: { address: '', sizes: '', purpose: '', problem: '', status: 0, width: 0, height: 0, drawn: null },
  },
}

test('structured data and the manifest say what they lack', async ({ page, open, stopped }) => {
  let rest = 'a'
  const backend = await open({ ...answers, 'panes.Head': () => ({ ...head, rest }), 'panes.Described': described, 'panes.Open': (address: string) => address })
  await page.keyboard.press('Control+k')
  await page.keyboard.type('json-ld')
  await page.keyboard.press('Enter')
  const data = page.getByRole('region', { name: 'Structured data' })
  await expect(data).toContainText('Rye <b>loaf</b>')
  await expect(data).toContainText("Can't be shown as a product without offers or review or aggregateRating")
  await expect(data).toContainText("It isn't JSON that can be read")
  const manifest = page.getByRole('region', { name: 'Manifest' })
  await expect(manifest).toContainText('The start address is of another site')
  await expect(manifest.getByRole('row').filter({ hasText: '/a.png' })).toContainText("It's 192 × 192, not 512x512, maskable")
  await expect(manifest).toContainText('No icon is a square of at least 144 pixels')
  const icons = manifest.getByRole('list', { name: 'The icon on each system' })
  await expect(icons.getByRole('listitem')).toHaveCount(4)
  await expect(icons.getByRole('listitem').nth(1)).toContainText('The maskable icon')
  await expect.poll(() => icons.locator('canvas').first().evaluate((canvas: HTMLCanvasElement) => canvas.getContext('2d')!.getImageData(90, 90, 1, 1).data[3])).toBe(255)
  expect(stopped).toEqual([])
  await manifest.getByRole('button', { name: 'Open where it starts' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Open').at(-1)?.[1]).toBe('https://bakery.example/')

  // It's read again only once the page says something else.
  const read = () => backend.calls.filter(([name]) => name === 'panes.Described').length
  await page.waitForTimeout(2500)
  expect(read()).toBe(1)
  rest = 'b'
  await expect.poll(read).toBe(2)
  await page.getByRole('group', { name: 'Share shows' }).getByRole('button', { name: 'Link' }).click()
  await expect(card(page, 'Google')).toBeVisible()
})

test('the previews are in sight of what is written, however wide the panel is', async ({ page, open }) => {
  await open(answers)
  await show(page)
  const top = async (one: ReturnType<typeof card>) => (await one.boundingBox())!
  const [field, first, tags] = [page.getByRole('textbox', { name: 'Description' }), card(page, 'Google'), page.getByRole('table')]
  await expect(first).toBeInViewport({ ratio: 1 })
  expect((await top(first)).y).toBeGreaterThan((await top(field)).y)
  expect((await top(tags)).y).toBeGreaterThan((await top(first)).y)
  await page.getByRole('button', { name: 'Pin to the bottom' }).click()
  await expect.poll(async () => (await top(first)).x > (await top(field)).x + (await top(field)).width).toBe(true)
  await expect(tags).toHaveCount(1)
})
