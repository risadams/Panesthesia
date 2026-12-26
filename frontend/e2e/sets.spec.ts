import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 390, height: 844 }, { ...plain, id: 2, width: 1280, height: 800 }]
const place = { pane: 1, address: 'http://localhost:5173/menu', loading: false, back: false, forward: false, crashed: false }
const phones = { name: 'Phones', row: true, address: '', panes: [{ ...plain, id: 1, width: 360, height: 780 }, { ...plain, id: 2, width: 430, height: 932 }, { ...plain, id: 3, width: 390, height: 844 }] }
const answers = { 'panes.Panes': panes, 'panes.Places': [place], 'panes.Show': null, 'panes.Input': null, 'panes.Sets': [phones] }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a set is saved with its page, and one that is there is replaced', async ({ page, open }) => {
  const saved = { name: 'Bakery', row: false, address: place.address, panes }
  const backend = await open({ ...answers, 'panes.SaveSet': [saved, phones] })
  const calls = () => backend.calls.filter(([name]) => name === 'panes.SaveSet').map(([, ...given]) => given)
  const opener = async () => {
    await page.getByRole('button', { name: 'Panes', exact: true }).click()
    await page.getByRole('button', { name: 'Sets', exact: true }).click()
  }
  await opener()
  const menu = page.getByRole('dialog', { name: 'Sets of panes' })
  const name = menu.getByRole('textbox', { name: 'Save these 2 panes as' })
  await name.fill('phones')
  await expect(menu.getByRole('button', { name: 'Replace' })).toBeVisible()
  await name.fill('Bakery')
  await expect(menu.getByRole('checkbox', { name: 'Open localhost:5173 with them' })).toBeChecked()
  await page.keyboard.press('Enter')
  await expect(menu).toHaveCount(0)
  expect(calls()).toEqual([['Bakery', '', true]])

  // Saved again, it keeps its name and what it is saved with.
  await opener()
  await expect(menu.getByRole('button', { name: /^Bakery 390, 1280 at localhost:5173/ })).toBeVisible()
  await expect(name).toHaveValue('Bakery')
  await menu.getByRole('checkbox').uncheck()
  await menu.getByRole('button', { name: 'Replace' }).click()
  await expect.poll(calls).toEqual([['Bakery', '', true], ['Bakery', '', false]])
})

test('using a set has its panes be there, in its layout', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.UseSet': phones.panes })
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  await page.getByRole('button', { name: 'Sets', exact: true }).click()
  await page.getByRole('dialog', { name: 'Sets of panes' }).getByRole('button', { name: /^Phones/ }).first().click()
  await expect(page.getByRole('figure')).toHaveCount(3)
  await expect(page.getByLabel('The page at 430 by 932')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Row', exact: true })).toHaveAttribute('aria-pressed', 'true')
  expect(backend.calls.filter(([name]) => name === 'panes.UseSet')).toEqual([['panes.UseSet', 'Phones']])
  await page.keyboard.press('Control+k')
  await expect(page.getByRole('combobox', { name: 'Find a tool' })).toBeFocused()
  await page.keyboard.type('use phones')
  await expect(page.getByRole('dialog', { name: 'Find a tool' }).getByRole('option')).toHaveText([/^Use the set Phones\s*360, 430, 390$/])
})

test('a set is renamed and removed, and says why it can not be', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.RenameSet': (_: string, to: string) => {
      if (to === 'Bakery') throw new Error('there is a set called Bakery already')
      return [{ ...phones, name: to }]
    },
    'panes.RemoveSet': [],
  })
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  await page.getByRole('button', { name: 'Sets', exact: true }).click()
  const menu = page.getByRole('dialog', { name: 'Sets of panes' })
  await menu.getByRole('button', { name: 'Rename Phones' }).click()
  const name = menu.getByRole('textbox', { name: 'New name for Phones' })
  await expect(name).toBeFocused()
  await name.fill('Bakery')
  await page.keyboard.press('Enter')
  await expect(menu.getByRole('alert')).toContainText('here is a set called Bakery already.')
  await name.fill('Handsets')
  await page.keyboard.press('Enter')
  await expect(menu.getByRole('button', { name: /^Handsets/ })).toBeVisible()
  await expect(menu.getByRole('alert')).toHaveCount(0)
  await menu.getByRole('button', { name: 'Remove Handsets' }).click()
  await expect(menu.getByText('None yet.')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(menu).toHaveCount(0)
})

test('a set is saved to a file, and those of a file join the others', async ({ page, open }) => {
  let chosen = false
  const theirs = { ...phones, name: 'Theirs' }
  const backend = await open({
    ...answers,
    'panes.PassSet': true,
    'panes.TakeSets': () => {
      if (!chosen) throw new Error('there is no set of panes in that file')
      return { sets: [phones, theirs], added: ['Theirs'] }
    },
  })
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  await page.getByRole('button', { name: 'Sets', exact: true }).click()
  const menu = page.getByRole('dialog', { name: 'Sets of panes' })
  await menu.getByRole('button', { name: 'Save Phones to a file' }).click()
  await expect(page.getByText('Saved Phones to a file.')).toBeVisible()
  await menu.getByRole('button', { name: 'Open a file' }).click()
  await expect(menu.getByRole('alert')).toContainText('here is no set of panes in that file.')
  chosen = true
  await menu.getByRole('button', { name: 'Open a file' }).click()
  await expect(menu.getByRole('button', { name: /^Theirs 360/ })).toBeVisible()
  await expect(menu.getByRole('alert')).toHaveCount(0)
  // They are there to be used, and nothing used them.
  expect(backend.calls.map(([name]) => name)).not.toContain('panes.UseSet')
  expect(backend.calls.map(([name]) => name)).not.toContain('panes.Open')
})
