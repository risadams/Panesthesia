import { say } from './backend'
import { expect, test } from './support'

const pane = { id: 1, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }
const [home, menu, shop] = ['http://localhost:5173/', 'http://localhost:5173/menu', 'https://shop.example/']
const at = (address: string, turn = 1) => ({ pane: 1, address, loading: false, back: false, forward: false, crashed: false, turn })

/** A backend whose pane goes where it is told, as Go's does. */
function going(first: string) {
  let where = at(first)
  const to = (address: string) => {
    where = at(address, where.turn + 1)
    return address
  }
  return { 'panes.Panes': [pane], 'panes.Show': null, 'panes.Input': null, 'panes.Resume': first, 'panes.Places': () => [where], 'panes.Open': to, 'panes.Turn': to }
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a tab is opened, turned to and closed, and only the one that shows is loaded', async ({ page, open }) => {
  const backend = await open(going(home))
  const field = page.getByLabel('Address', { exact: true })
  const tabs = page.getByRole('navigation', { name: 'Tabs' })
  await expect(field).toHaveValue(home)
  await expect(tabs).toHaveCount(0) // One page needs none.

  await page.keyboard.press('Control+T')
  await expect(field).toBeFocused()
  await expect(tabs.locator('[aria-current]')).toHaveText('localhost:5173')
  await field.fill(menu)
  await field.press('Enter')
  await expect(tabs.locator('[aria-current]')).toHaveText('/menu')
  await page.getByRole('button', { name: 'New tab' }).click()
  await field.fill(shop)
  await field.press('Enter')
  await expect(tabs.getByRole('button', { name: /^(?!Close)/ })).toHaveText(['localhost:5173', 'localhost:5173/menu', 'shop.example'])
  expect(backend.calls.filter(([name]) => name === 'panes.Turn')).toEqual([])

  // They are one row above the canvas, and the panes keep their place under it.
  const row = await tabs.boundingBox()
  const bar = await page.getByRole('toolbar', { name: 'Canvas' }).boundingBox()
  expect(row?.height).toBeLessThan(48)
  expect(row!.y + row!.height).toBeCloseTo(bar!.y, 0)
  await tabs.getByRole('button', { name: 'localhost:5173/menu', exact: true }).click()
  await expect(field).toHaveValue(menu)
  await page.keyboard.press('Control+Tab')
  await expect(field).toHaveValue(shop)
  await page.keyboard.press('Control+Tab')
  await expect(field).toHaveValue(home)
  await page.keyboard.press('Control+Shift+Tab')
  await expect(field).toHaveValue(shop)
  expect(backend.calls.filter(([name]) => name === 'panes.Turn').map(([, to]) => to)).toEqual([menu, shop, home, shop])

  // A page that is followed is where its tab is.
  await say(page, 'went', at(`${shop}basket`, 90))
  await expect(tabs.locator('[aria-current]')).toHaveText('shop.example/basket')

  await tabs.getByRole('button', { name: 'Close localhost:5173', exact: true }).click()
  await expect(field).toHaveValue(`${shop}basket`)
  await tabs.getByRole('button', { name: 'Close shop.example/basket' }).click()
  await expect(field).toHaveValue(menu)
  await expect(tabs).toHaveCount(0)
})

test('the tabs are there again at the next start', async ({ page, open }) => {
  await open(going(home))
  const field = page.getByLabel('Address', { exact: true })
  const tabs = page.getByRole('navigation', { name: 'Tabs' })
  await expect(field).toHaveValue(home)
  await page.keyboard.press('Control+T')
  await field.fill(menu)
  await field.press('Enter')
  await expect(tabs.locator('[aria-current]')).toHaveText('/menu')

  const backend = await open(going(menu))
  await expect(tabs.getByRole('button', { name: /^(?!Close)/ })).toHaveText(['localhost:5173', '/menu'])
  await expect(tabs.locator('[aria-current]')).toHaveText('/menu')
  expect(backend.calls.filter(([name]) => name === 'panes.Turn')).toEqual([])

  // But not if the app starts with something else.
  await open({ ...going(''), 'panes.Options': { start: 'panes', set: '', browser: '', devices: [] } })
  await expect(page.getByText('1 awake')).toBeVisible()
  await expect(tabs).toHaveCount(0)
})

test('a tab keeps its address when its page can not be opened', async ({ page, open }) => {
  const backend = await open({ ...going(home), 'panes.Turn': () => { throw new Error('there is nothing at that address') } })
  const field = page.getByLabel('Address', { exact: true })
  const tabs = page.getByRole('navigation', { name: 'Tabs' })
  await expect(field).toHaveValue(home)
  await page.keyboard.press('Control+T')
  await field.fill(menu)
  await field.press('Enter')
  await expect(tabs.locator('[aria-current]')).toHaveText('/menu')
  await page.keyboard.press('Control+Tab')
  await expect(page.getByText('here is nothing at that address')).toBeVisible()
  // The panes are still at the page of the other tab, and saying so again changes nothing.
  await say(page, 'went', at(menu, 90))
  await expect(tabs.getByRole('button', { name: /^(?!Close)/ })).toHaveText(['localhost:5173', '/menu'])
  await expect(tabs.locator('[aria-current]')).toHaveText('localhost:5173')
  expect(backend.calls.filter(([name]) => name === 'panes.Turn').map(([, to]) => to)).toEqual([home])
})

test('what comes from outside gets a tab of its own while there are tabs', async ({ page, open }) => {
  const answers = going(home)
  let wish = { id: 0, address: '', ask: false }
  await open({
    ...answers,
    'panes.Wished': () => wish,
    'panes.Grant': () => {
      const { address } = wish
      wish = { id: 0, address: '', ask: false }
      return answers['panes.Open'](address)
    },
  })
  const field = page.getByLabel('Address', { exact: true })
  const tabs = page.getByRole('navigation', { name: 'Tabs' })
  await expect(field).toHaveValue(home)
  await page.keyboard.press('Control+T')
  await field.fill(menu)
  await field.press('Enter')
  await expect(tabs.locator('[aria-current]')).toHaveText('/menu')
  wish = { id: 1, address: shop, ask: false }
  await say(page, 'wished', true)
  await expect(tabs.getByRole('button', { name: /^(?!Close)/ })).toHaveText(['localhost:5173', 'localhost:5173/menu', 'shop.example'])
  await expect(tabs.locator('[aria-current]')).toHaveText('shop.example')
})

test('turning on before a page has come leaves it out', async ({ page, open }) => {
  const answers = going(home)
  const held: (() => void)[] = []
  await open({
    ...answers,
    'panes.Turn': (address: string) => new Promise<string>((done) => held.push(() => done(answers['panes.Turn'](address)))),
  })
  const field = page.getByLabel('Address', { exact: true })
  const tabs = page.getByRole('navigation', { name: 'Tabs' })
  await expect(field).toHaveValue(home)
  for (const address of [menu, shop]) {
    await page.keyboard.press('Control+T')
    await field.fill(address)
    await field.press('Enter')
    await expect(tabs.locator(`[aria-current][title="${address}"]`)).toBeVisible()
  }
  await page.keyboard.press('Control+Tab')
  await page.keyboard.press('Control+Tab')
  await expect(field).toHaveValue(menu)
  await expect.poll(() => held.length).toBe(2)
  for (const go of held) go()
  await expect(tabs.getByRole('button', { name: /^(?!Close)/ })).toHaveText(['localhost:5173', 'localhost:5173/menu', 'shop.example'])
  await expect(tabs.locator('[aria-current]')).toHaveText('localhost:5173/menu')
  await expect(field).toHaveValue(menu)
})
