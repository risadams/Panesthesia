import type { Page } from '@playwright/test'
import { expect, test } from './support'
import { say } from './backend'

const phone = { id: 1, width: 390, height: 300, touch: true, scheme: '', motion: '', agent: 'iphone' }
const desk = { id: 2, width: 800, height: 500, touch: false, scheme: '', motion: '', agent: '' }
const answers = { 'panes.Panes': [phone, desk], 'panes.Show': null, 'panes.Change': null, 'panes.Input': null }

/** The first pane, and what is set for it. */
const first = (page: Page) => page.getByRole('figure').first()
const settings = (page: Page) => page.getByRole('region', { name: 'Pane', exact: true })
/** Opens every group of the settings. */
const unfold = async (page: Page) => {
  const closed = settings(page).locator('details:not([open]) > summary')
  await expect(settings(page)).toBeVisible()
  while ((await closed.count()) > 0) await closed.first().click()
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('each setting changes its own pane and nothing else', async ({ page, open }) => {
  const backend = await open(answers)
  const last = () => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]
  await page.getByLabel('Settings of the 390 by 300 pane').click()
  await unfold(page)
  await settings(page).getByLabel('Colours').selectOption('Dark')
  await expect.poll(last).toEqual({ ...phone, scheme: 'dark' })
  await settings(page).getByLabel('Motion').selectOption('Reduced')
  await expect.poll(last).toEqual({ ...phone, scheme: 'dark', motion: 'reduce' })
  await settings(page).getByLabel('Says it is').selectOption('Chrome on Android')
  await expect.poll(last).toEqual({ ...phone, scheme: 'dark', motion: 'reduce', agent: 'android' })
  await settings(page).getByLabel('Touch screen').uncheck()
  await expect.poll(last).toEqual({ ...phone, scheme: 'dark', motion: 'reduce', agent: 'android', touch: false })
  // One that was kept from before panes had a density has that of a desktop.
  await expect(settings(page).getByLabel('Density')).toHaveValue('1')
  await settings(page).getByLabel('Density').selectOption('3')
  await expect.poll(last).toEqual({ ...phone, scheme: 'dark', motion: 'reduce', agent: 'android', touch: false, density: 3 })
  await settings(page).getByRole('combobox', { name: /^Contrast/ }).selectOption('More')
  await settings(page).getByLabel('Laid out for print').check()
  await expect.poll(last).toEqual({ ...phone, scheme: 'dark', motion: 'reduce', agent: 'android', touch: false, density: 3, contrast: 'more', print: true })
  await settings(page).getByLabel('Language').fill('ar-EG')
  await settings(page).getByLabel('Laid out from right to left').check()
  await settings(page).getByLabel('Time zone').fill('Africa/Cairo')
  await settings(page).getByLabel('Place').fill('30.04, 31.24')
  await page.keyboard.press('Enter')
  await expect.poll(last).toMatchObject({ contrast: 'more', print: true, language: 'ar-EG', rtl: true, zone: 'Africa/Cairo', place: '30.04, 31.24' })
  await settings(page).getByLabel('Network').selectOption('3G')
  await settings(page).getByLabel('Processor').selectOption('4 times slower')
  await expect.poll(last).toMatchObject({ zone: 'Africa/Cairo', network: 'slower', slowed: 4 })
  await expect(first(page).getByText('390 × 300, dark, 3G, 4× slower')).toBeVisible()
  await settings(page).getByLabel('Laid out for print').uncheck()
  await expect.poll(last).toMatchObject({ contrast: 'more', print: false })

  await settings(page).getByRole('spinbutton', { name: 'Width' }).fill('500')
  await page.keyboard.press('Enter')
  await expect(page.getByLabel('The page at 500 by 300')).toBeVisible()
  await settings(page).getByRole('button', { name: 'Turn on its side' }).click()
  await expect(page.getByLabel('The page at 300 by 500')).toBeVisible()
  await expect(page.getByLabel('The page at 800 by 500')).toBeVisible()
  // The pictures are asked for at the new size.
  await expect.poll(() => backend.calls.filter(([name, id]) => name === 'panes.Show' && id === 1).at(-1)?.slice(2, 4).join(' by ')).toMatch(/^(\d+) by \d+$/)
  const [, , width, height] = backend.calls.filter(([name, id]) => name === 'panes.Show' && id === 1).at(-1) as [string, number, number, number]
  expect(width / height).toBeCloseTo(0.6, 1)
})

test("a size that can't be is not asked for", async ({ page, open }) => {
  const backend = await open(answers)
  await page.getByLabel('Settings of the 390 by 300 pane').click()
  await unfold(page)
  await settings(page).getByRole('spinbutton', { name: 'Width' }).fill('20')
  await page.keyboard.press('Enter')
  await expect(settings(page).getByRole('spinbutton', { name: 'Width' })).toHaveJSProperty('validity.valid', false)
  expect(backend.calls.filter(([name]) => name === 'panes.Change')).toEqual([])
})

test('a pane stays as it was when a change fails', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Change': () => {
      throw new Error("the browser isn't running")
    },
  })
  await page.getByLabel('Settings of the 390 by 300 pane').click()
  await unfold(page)
  await settings(page).getByLabel('Touch screen').click()
  await expect(page.getByRole('alert')).toContainText("browser isn't running")
  await expect(settings(page).getByLabel('Touch screen')).toBeChecked()
})

test('the settings go along to the pane that is used, and say what is set while they are folded', async ({ page, open }) => {
  const backend = await open(answers)
  const changed = () => backend.calls.filter(([name]) => name === 'panes.Change').map(([, pane]) => pane)
  const button = page.getByLabel('Settings of the 390 by 300 pane')
  await button.click()
  await expect(button).toHaveAttribute('aria-pressed', 'true')
  await expect(settings(page).getByRole('region', { name: 'The browser' })).toContainText('Safari on an iPhone')
  await settings(page).getByRole('combobox', { name: 'Colours' }).selectOption('Dark')
  await expect(settings(page).getByRole('region', { name: 'What the visitor asks for' }).locator('summary')).toContainText('Dark colours')

  // What was typed is still of the first when another is pressed.
  await settings(page).getByRole('spinbutton', { name: 'Width' }).fill('500')
  await page.getByRole('figure').last().locator('canvas').click()
  await expect(settings(page).getByRole('spinbutton', { name: 'Width' })).toHaveValue('800')
  await expect.poll(() => changed().at(-1)).toMatchObject({ id: 1, width: 500 })
  await expect(settings(page).getByRole('region', { name: 'The browser' })).toContainText('As installed')

  // A group that was opened is open for each, and the next time.
  await settings(page).getByText('What a phone takes').click()
  await page.getByLabel('Settings of the 500 by 300 pane').click()
  await expect(settings(page).getByRole('spinbutton', { name: 'Notch' })).toBeVisible()
  await page.getByLabel('Settings of the 500 by 300 pane').click()
  await expect(settings(page)).toHaveCount(0)
  await page.reload()
  await page.getByLabel('Settings of the 390 by 300 pane').click()
  await expect(settings(page).getByRole('spinbutton', { name: 'Notch' })).toBeVisible()
})

test('what a phone takes of the page is drawn over it, and a keyboard is put away', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.PutAway': null })
  const last = () => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]
  await page.getByLabel('Settings of the 390 by 300 pane').click()
  await unfold(page)
  await settings(page).getByRole('spinbutton', { name: 'Notch' }).fill('40')
  await settings(page).getByRole('spinbutton', { name: 'Bars' }).fill('60')
  await settings(page).getByLabel('A keyboard for its fields').check()
  await expect.poll(last).toMatchObject({ notch: 40, bars: 60, keys: true })
  await expect(first(page).getByTitle("The page ends here while the browser's bars are out")).toBeVisible()

  const picture = first(page).getByLabel('The page at 390 by 300')
  const high = async () => (await picture.boundingBox())!.height
  const before = await high()
  const keyboard = first(page).getByRole('group', { name: 'Keyboard of the 390 by 300 pane' })
  await say(page, 'raised', { pane: 1, height: 120, room: false })
  await expect(keyboard).toBeVisible()
  expect(await high()).toBeCloseTo(before, 0)
  // What is under it isn't pressed.
  await keyboard.click({ position: { x: 20, y: 60 } })
  expect(backend.calls.filter(([name]) => name === 'panes.Input')).toEqual([])
  await say(page, 'raised', { pane: 1, height: 120, room: true })
  await expect.poll(high).toBeCloseTo(before * 0.6, 0)
  await keyboard.getByRole('button', { name: 'Put it away' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.PutAway')).toEqual([['panes.PutAway', 1]])
  await say(page, 'raised', { pane: 1, height: 0, room: false })
  await expect(keyboard).toHaveCount(0)
  await expect.poll(high).toBeCloseTo(before, 0)
})

test('a pane with a site of its own says which, and the address stays that of the others', async ({ page, open }) => {
  const at = (pane: number, address: string) => ({ pane, address, loading: false, back: false, forward: false, crashed: false, turn: 1 })
  const backend = await open({ ...answers, 'panes.Places': [at(1, 'http://localhost:5173/menu'), at(2, 'http://localhost:5173/menu')] })
  const last = () => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]
  await page.getByLabel('Settings of the 390 by 300 pane').click()
  await unfold(page)
  await expect(settings(page).getByLabel('On the same page as the others')).toBeDisabled()
  await settings(page).getByLabel('Site', { exact: true }).fill('example.com')
  await page.keyboard.press('Enter')
  await expect.poll(last).toMatchObject({ own: 'example.com' })
  await expect(first(page).getByTitle('The same page at example.com')).toBeVisible()
  await say(page, 'went', { ...at(1, 'https://example.com/menu'), turn: 2 })
  const address = page.getByRole('combobox', { name: 'Address' })
  await expect(address).toHaveValue('http://localhost:5173/menu')
  await expect(first(page).getByRole('status')).toHaveText('')
  await say(page, 'went', { ...at(1, 'https://example.com/hours'), turn: 3 })
  await expect(first(page).getByRole('status')).toHaveText('At example.com/hours')
  await settings(page).getByLabel('On the same page as the others').uncheck()
  await expect.poll(last).toMatchObject({ own: 'example.com', stays: true })
  await expect(first(page).getByRole('status')).toHaveText('')
  await expect(first(page).getByTitle('It stays at example.com')).toBeVisible()
})

test('a pane with a sign-in of its own says so, and its name is offered to the others', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.Stored': { site: 'https://example.com', session: 'Anna', items: [], left: 0, sizes: [] } })
  const last = () => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]
  await page.getByLabel('Settings of the 390 by 300 pane').click()
  await unfold(page)
  await settings(page).getByLabel('Sign-in', { exact: true }).fill('Anna')
  await page.keyboard.press('Enter')
  await expect.poll(last).toMatchObject({ session: 'Anna' })
  await expect(first(page).getByTitle('It has a sign-in of its own, called Anna')).toBeVisible()
  await page.getByLabel('Settings of the 800 by 500 pane').click()
  await expect(page.locator('#sessions-2 option')).toHaveAttribute('value', 'Anna')
})

test('a device is found by name, and a foldable opens', async ({ page, open }) => {
  let id = 2
  const backend = await open({ ...answers, 'panes.Add': (pane: object) => ({ ...pane, id: ++id }) })
  await page.getByRole('button', { name: 'Add a pane' }).click()
  const menu = page.getByRole('dialog', { name: 'Add a pane' })
  await menu.getByLabel('Find a device').fill('fold 7')
  await expect(menu.getByRole('region', { name: 'Devices by name' }).getByRole('button').first()).toHaveText(/^Galaxy Z Fold 7, folded/)
  await menu.getByRole('button', { name: /^Galaxy Z Fold 7, folded/ }).click()
  await expect(page.getByRole('figure').last().getByText('Galaxy Z Fold 7, folded')).toBeVisible()
  await page.getByLabel('Settings of the 360 by 840 pane').click()
  await settings(page).getByRole('button', { name: 'Open it' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]).toMatchObject({ id: 3, width: 984, height: 1092, density: 2 })
  await expect(page.getByRole('figure').last().getByText('Galaxy Z Fold 7, open')).toBeVisible()
})

test('a pane can be an installed app, but not with a sign-in of its own', async ({ page, open }) => {
  const backend = await open(answers)
  await page.getByLabel('Settings of the 390 by 300 pane').click()
  await unfold(page)
  await settings(page).getByRole('checkbox', { name: 'As an installed app' }).check()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]).toMatchObject({ installed: true })
  await expect(settings(page).getByLabel('Sign-in', { exact: true })).toBeDisabled()
  await expect(first(page).getByTitle('Shown as an installed app')).toBeVisible()
})
