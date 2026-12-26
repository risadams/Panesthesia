import { expect, test } from './support'

const pane = { id: 1, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }
const answers = { 'panes.Panes': [pane], 'panes.Show': null, 'panes.Input': null, 'panes.Open': (address: string) => (/^https?:/.test(address) ? address : `http://${address}/`) }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('what was opened is offered again, and can be cleared', async ({ page, open }) => {
  let backend = await open(answers)
  const field = page.getByLabel('Address', { exact: true })
  const list = page.getByRole('listbox', { name: 'Addresses to open' })
  await field.click()
  await expect(list).toHaveCount(0) // There is nothing yet.
  for (const address of ['localhost:5173', 'localhost:4000', 'example.com']) {
    await field.fill(address)
    await field.press('Enter')
    await expect(field).toHaveValue(`http://${address}/`)
  }

  backend = await open(answers)
  const opened = () => backend.calls.filter(([name]) => name === 'panes.Open').map(([, address]) => address)
  await field.click()
  await expect(list.getByRole('option')).toHaveText(['example.com/', 'localhost:4000/', 'localhost:5173/'])
  await field.fill('local')
  await expect(list.getByRole('option')).toHaveText(['localhost:4000/', 'localhost:5173/'])
  await field.press('ArrowDown')
  await field.press('ArrowDown')
  await expect(list.getByRole('option', { selected: true })).toHaveText('localhost:5173/')
  await field.press('Enter')
  await expect(list).toHaveCount(0)
  await expect.poll(opened).toEqual(['http://localhost:5173/'])

  // It is first now. A press opens one as well.
  await field.click()
  await expect(list.getByRole('option').first()).toHaveText('localhost:5173/')
  await list.getByRole('option', { name: 'example.com/' }).click()
  await expect.poll(opened).toEqual(['http://localhost:5173/', 'http://example.com/'])

  await field.press('ArrowDown')
  await field.press('Escape')
  await expect(list).toHaveCount(0)
  await field.press('ArrowUp')
  await page.getByRole('button', { name: 'Clear the recent addresses' }).click()
  await expect(list).toHaveCount(0)
  await open(answers)
  await field.click()
  await expect(list).toHaveCount(0)
})

test('an address that could not be opened is not kept', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Open': () => {
      throw new Error('nothing answers there')
    },
  })
  const field = page.getByLabel('Address', { exact: true })
  await field.fill('localhost:1')
  await field.press('Enter')
  await expect(page.getByRole('alert')).toContainText('nothing answers there')
  await field.click()
  await expect(page.getByRole('listbox', { name: 'Addresses to open' })).toHaveCount(0)
})

test('sites that run on this computer are offered when the list opens, and not before', async ({ page, open }) => {
  const backend = await open({
    ...answers,
    'panes.Running': [
      { address: 'http://localhost:4321/', title: '' },
      { address: 'http://localhost:5173/', title: 'The bakery' },
    ],
  })
  const looked = () => backend.calls.filter(([name]) => name === 'panes.Running').length
  const field = page.getByLabel('Address', { exact: true })
  const list = page.getByRole('listbox', { name: 'Addresses to open' })
  await expect(page.getByText('1 awake')).toBeVisible()
  expect(looked()).toBe(0)
  await field.click()
  await expect(page.getByText('Running on this computer')).toBeVisible()
  await expect(list.getByRole('option')).toHaveText(['localhost:4321/', /^localhost:5173\/\s*The bakery$/])
  await expect(page.getByRole('button', { name: 'Clear the recent addresses' })).toHaveCount(0)
  expect(looked()).toBe(1)

  // By its title as well.
  await field.fill('bak')
  await expect(list.getByRole('option')).toHaveCount(1)
  await field.press('ArrowDown')
  await field.press('Enter')
  await expect(field).toHaveValue('http://localhost:5173/')
  expect(backend.calls.filter(([name]) => name === 'panes.Open')).toEqual([['panes.Open', 'http://localhost:5173/']])
})
