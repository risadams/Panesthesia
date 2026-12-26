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

test('the window has a theme, and is light, dark or as the computer is', async ({ page, open }) => {
  await page.emulateMedia({ colorScheme: 'light' })
  await open(answers)
  const root = page.locator('html')
  const look = page.getByRole('dialog', { name: 'Look' })
  await page.getByRole('button', { name: 'Look' }).press('Enter') // WebKit gives a button that is clicked no focus to come back to.
  await expect(look.getByRole('button', { name: /^Ink/ })).toBeFocused()
  await look.getByRole('button', { name: 'Dark' }).click()
  await expect(root).toHaveAttribute('data-theme', 'dark')
  await look.getByRole('button', { name: /^Phosphor/ }).click()
  await expect(root).toHaveAttribute('data-ui-theme', 'phosphor')
  await expect(root).toHaveCSS('background-color', 'rgb(12, 16, 13)')
  await page.keyboard.press('Escape')
  await expect(look).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Look' })).toBeFocused()

  await open(answers) // It is the same the next time.
  await expect(root).toHaveAttribute('data-ui-theme', 'phosphor')
  await page.getByRole('button', { name: 'Look' }).click()
  await look.getByRole('button', { name: 'As this computer' }).click()
  await expect(root).not.toHaveAttribute('data-theme')
  await expect(root).toHaveCSS('background-color', 'rgb(243, 246, 239)')
  await page.keyboard.press('Control+k')
  await page.keyboard.type('look ink')
  await page.keyboard.press('Enter')
  await expect(root).not.toHaveAttribute('data-ui-theme')
})

test('the app can be larger, and its panes stay as wide to their pages', async ({ page, open }) => {
  let backend = await open(answers)
  const sizes = () => backend.window.map(({ args }) => args)
  await page.getByRole('button', { name: 'Look' }).click()
  const look = page.getByRole('dialog', { name: 'Look' })
  await look.getByRole('button', { name: 'Larger text and buttons' }).click()
  await expect(look.getByRole('button', { name: '110%' })).toBeVisible()
  await page.keyboard.press('Escape')
  await page.keyboard.press('Control+=')
  await expect.poll(sizes).toEqual([{ zoom: 1.1 }, { zoom: 1.25 }])
  await expect(page.getByLabel('The page at 390 by 844')).toBeVisible()

  backend = await open(answers) // It is as large the next time.
  await expect.poll(sizes).toEqual([{ zoom: 1.25 }])
  await page.keyboard.press('Control+-')
  await page.keyboard.press('Control+0')
  await expect.poll(sizes).toEqual([{ zoom: 1.25 }, { zoom: 1.1 }, { zoom: 1 }])
  backend = await open(answers)
  expect(sizes()).toEqual([])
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

test('a header is sent to a site until it is stopped, and its value is not shown', async ({ page, open }) => {
  let headers: object[] = []
  const backend = await open({
    ...answers,
    'panes.SendHeader': (header: { name: string }, value: string) => {
      if (header.name === 'Cookie') throw new Error('the browser sets Cookie itself')
      return value && (headers = [...headers, { ...header, site: `https://${(header as { site?: string }).site}` }])
    },
    'panes.StopHeader': () => (headers = []),
  })
  await page.getByRole('button', { name: 'Options' }).click()
  const part = page.getByRole('region', { name: 'Headers for a site' })
  await part.getByLabel('Site').fill('staging.example.com')
  await part.getByLabel('Header').fill('Cookie')
  await part.getByLabel('Value').fill('a secret')
  await expect(part.getByLabel('Value')).toHaveAttribute('type', 'password')
  await part.getByRole('button', { name: 'Send it' }).click()
  await expect(part.getByRole('alert')).toContainText('the browser sets Cookie itself')

  await part.getByLabel('Header').fill('X-Key')
  await part.getByLabel('Keep after closing').check()
  await part.getByRole('button', { name: 'Send it' }).click()
  await expect(part.getByRole('listitem')).toHaveText(/X-Key\s*staging\.example\.com, kept/)
  await expect(part.getByLabel('Value')).toHaveValue('')
  expect(backend.calls.filter(([name]) => name === 'panes.SendHeader').at(-1)).toEqual(['panes.SendHeader', { site: 'staging.example.com', name: 'X-Key', keep: true }, 'a secret'])
  await part.getByRole('button', { name: 'Stop sending X-Key' }).click()
  await expect(part.getByRole('listitem')).toHaveCount(0)
})
