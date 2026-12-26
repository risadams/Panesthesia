import { say } from './backend'
import { expect, test } from './support'

const pane = { id: 1, width: 390, height: 300, touch: false, scheme: '', motion: '', agent: '' }
const answers = {
  'panes.Panes': [pane, { ...pane, id: 2, width: 800 }],
  'panes.Show': null,
  'panes.Input': null,
  'panes.Go': null,
  'panes.Open': (address: string) => `http://${address}/`,
}
const place = { pane: 1, address: 'http://localhost:5173/', loading: false, back: false, forward: false, crashed: false, turn: 1 }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('the address follows the pane that is used, but never what is being typed', async ({ page, open }) => {
  await open(answers)
  const address = page.getByLabel('Address')
  const status = page.getByRole('figure').nth(1).getByRole('status')
  await say(page, 'went', place)
  await say(page, 'went', { ...place, pane: 2 })
  await expect(address).toHaveValue('http://localhost:5173/')
  await say(page, 'went', { ...place, address: 'http://localhost:5173/about' })
  await expect(address).toHaveValue('http://localhost:5173/about')
  await expect(status).toHaveText('At localhost:5173/')
  await page.getByLabel('The page at 800 by 300').click()
  await expect(address).toHaveValue('http://localhost:5173/')
  await expect(status).toHaveText('')

  await address.fill('example.com')
  await say(page, 'went', { ...place, pane: 2, address: 'http://localhost:5173/other' })
  await expect(address).toHaveValue('example.com')
  await address.press('Enter')
  await expect(address).toHaveValue('http://example.com/')
  await say(page, 'went', { ...place, pane: 2, address: 'http://localhost:5173/other', loading: true })
  await expect(address).toHaveValue('http://example.com/')
  await say(page, 'went', { ...place, pane: 2, address: 'https://www.example.com/' })
  await expect(address).toHaveValue('https://www.example.com/')
})

test("the address becomes the page's own, even if that is the first thing the panes say", async ({ page, open }) => {
  await open({ ...answers, 'panes.Open': (address: string) => `http://${address}` })
  await page.getByLabel('Address').fill('localhost:5173')
  await page.keyboard.press('Enter')
  await expect(page.getByLabel('Address')).toHaveValue('http://localhost:5173')
  await say(page, 'went', place)
  await expect(page.getByLabel('Address')).toHaveValue('http://localhost:5173/')
})

test('a window that missed what the panes said asks them', async ({ page, open }) => {
  await open({ ...answers, 'panes.Places': [{ ...place, back: true }] })
  await expect(page.getByLabel('Address')).toHaveValue('http://localhost:5173/')
  await expect(page.getByRole('button', { name: 'Back' })).toBeEnabled()
  await say(page, 'went', { ...place, address: 'http://localhost:5173/new', turn: 3 })
  await say(page, 'went', { ...place, address: 'http://localhost:5173/old', turn: 2 })
  await expect(page.getByLabel('Address')).toHaveValue('http://localhost:5173/new')
})

test('back, forward, reload and stop, with buttons and keys', async ({ page, open }) => {
  const backend = await open(answers)
  const gone = () => backend.calls.filter(([name]) => name === 'panes.Go').map(([, where]) => where)
  for (const name of ['Back', 'Forward', 'Reload']) await expect(page.getByRole('button', { name })).toBeDisabled()
  await say(page, 'went', { ...place, back: true })
  await page.getByRole('button', { name: 'Back' }).click()
  await page.getByRole('button', { name: 'Reload' }).click()
  await say(page, 'went', { ...place, back: true, loading: true })
  await page.getByRole('button', { name: 'Stop' }).click()
  await expect.poll(gone).toEqual(['back', 'reload', 'stop'])

  // They are the window's while a page is typed in as well, and the page never hears of them.
  await page.getByLabel('Typing for the 390 by 300 pane').focus()
  const mac = await page.evaluate(() => navigator.platform.startsWith('Mac'))
  for (const keys of mac ? ['Meta+[', 'Meta+]', 'Meta+r'] : ['Alt+ArrowLeft', 'Alt+ArrowRight', 'Control+r']) await page.keyboard.press(keys)
  await expect.poll(gone).toEqual(['back', 'reload', 'stop', 'back', 'forward', 'reload'])
  expect(JSON.stringify(backend.calls)).not.toContain('ArrowLeft')
  await page.keyboard.press(mac ? 'Meta+l' : 'Control+l')
  await expect(page.getByLabel('Address')).toBeFocused()
})

test('a browser that stops can be started again, where it was', async ({ page, open }) => {
  const backend = await open(answers)
  await say(page, 'went', place)
  const canvas = page.locator('main')
  const before = await canvas.boundingBox()
  await say(page, 'stopped', true)
  await expect(page.getByRole('alert')).toContainText('The browser has stopped')
  expect(await canvas.boundingBox()).toEqual(before) // It lies over the panes, and moves none of them.
  await page.getByRole('button', { name: 'Start it again' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Open')).toEqual([['panes.Open', 'http://localhost:5173/']])
  await expect(page.getByRole('alert')).toBeHidden()
  expect(backend.calls.filter(([name]) => name === 'panes.Panes')).toHaveLength(2)
  await expect(page.getByLabel('The page at 390 by 300')).toBeVisible()
})

test('says why a page did not open, and which pane crashed', async ({ page, open }) => {
  const backend = await open({
    ...answers,
    'panes.Revive': null,
    'panes.Open': () => {
      throw new Error('nothing answers at localhost:5173. Is its server running')
    },
  })
  await page.getByLabel('Address').fill('localhost:5173')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('alert')).toContainText('othing answers at localhost:5173. Is its server running?')
  await say(page, 'went', { ...place, crashed: true })
  const pane = page.getByRole('figure').first()
  await expect(pane.getByRole('alert')).toHaveText('This page crashed')
  await expect(page.getByRole('figure').nth(1).getByRole('alert')).toHaveCount(0)
  // Only that one is loaded again, so nothing that was typed in the others is lost.
  await pane.getByRole('button', { name: 'Reload the 390 by 300 pane' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Revive')).toEqual([['panes.Revive', 1]])
  expect(backend.calls.filter(([name]) => name === 'panes.Go')).toEqual([])
  await say(page, 'went', { ...place, turn: 2 })
  await expect(pane.getByRole('alert')).toHaveCount(0)
})

test('the page is opened in the everyday browser', async ({ page, open }) => {
  const backend = await open({ 'panes.Panes': [{ id: 4, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }], 'panes.Show': null, 'panes.OpenOutside': null })
  const button = page.getByRole('button', { name: 'Open in your everyday browser' })
  await expect(button).toBeDisabled()
  await say(page, 'went', { pane: 4, address: 'http://localhost:5173/menu', loading: false, back: false, forward: false, crashed: false, turn: 1 })
  await button.click()
  await expect(page.locator('footer').getByRole('status')).toHaveText('Opened in your everyday browser.')
  expect(backend.calls.filter(([name]) => name === 'panes.OpenOutside')).toEqual([['panes.OpenOutside', 4]])
})
