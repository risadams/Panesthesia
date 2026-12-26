import type { Page } from '@playwright/test'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
]
const item = (kind: string, name: string, value: string, more = {}) => ({ kind, name, value, size: value.length, domain: '', path: '', covered: false, expires: 0, flags: [], ...more })
const session = item('cookie', 'session', '', { covered: true, size: 3, domain: 'localhost', path: '/', flags: ['HttpOnly'] })
const basket = item('local', 'basket', '["<b>rye</b>"]', { size: 5000 })
const stored = (...items: object[]) => ({ site: 'http://localhost', items, left: 0, sizes: [{ name: 'IndexedDB', size: 12_000 }] })
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Unstore': null, 'panes.ClearSite': null, 'panes.Stored': (id: number) => stored(session, basket, item('session', 'width', id === 1 ? '390' : '1280')) }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

async function show(page: Page) {
  await page.getByRole('button', { name: 'Debug' }).click()
  await page.getByRole('button', { name: 'Stored' }).click()
  return page.getByRole('region', { name: 'What the site has stored' })
}

test('what a site has stored is listed, of the pane in use', async ({ page, open }) => {
  await open(answers)
  const list = await show(page)
  const rows = list.locator('tbody tr')
  await expect(rows).toHaveCount(3)
  await expect(rows.nth(0)).toContainText('until the browser quits, localhost/, HttpOnly')
  await expect(rows.nth(1)).toContainText('["<b>rye</b>"]') // The site's words are only words.
  await rows.nth(1).getByRole('button', { name: 'rye' }).click()
  await expect(rows.nth(1)).toContainText('5000 characters in all')
  await expect(rows.nth(2)).toContainText('390')
  await expect(list).toContainText('IndexedDB (12 kB)')
  await page.locator('main canvas').nth(1).click()
  await expect(rows.nth(2)).toContainText('1280')
})

test('one thing is removed at once, and all of it once that was meant', async ({ page, open }) => {
  const backend = await open(answers)
  const called = (name: string) => backend.calls.filter(([one]) => one === name).map(([, ...given]) => given)
  const list = await show(page)
  await list.getByRole('button', { name: 'Remove basket' }).click()
  await expect.poll(() => called('panes.Unstore')).toEqual([[1, basket]])
  await page.getByRole('button', { name: 'Remove all', exact: true }).click()
  await expect(page.getByText('It signs you out, too.')).toBeVisible()
  await page.getByRole('button', { name: 'Keep it' }).click()
  expect(called('panes.ClearSite')).toEqual([])
  // It isn't asked about another pane.
  await page.getByRole('button', { name: 'Remove all', exact: true }).click()
  await page.locator('main canvas').nth(1).click()
  await expect(page.getByRole('button', { name: 'Remove all of it' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Remove all', exact: true }).click()
  await page.getByRole('button', { name: 'Remove all of it' }).click()
  await expect.poll(() => called('panes.ClearSite')).toEqual([[2]])
})

test('a pane without a site says so', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Stored': () => {
      throw new Error('the pane has no site open that could store anything')
    },
  })
  await expect(await show(page)).toContainText('No site is open in this pane.')
  await expect(page.getByRole('button', { name: 'Remove all' })).toBeDisabled()
})

test('a cookie is covered until it is asked for', async ({ page, open }) => {
  await open({ ...answers, 'panes.StoredValue': 'abc' })
  const row = (await show(page)).locator('tbody tr').nth(0)
  await expect(row).not.toContainText('abc')
  await row.getByRole('button', { name: 'Show session' }).click()
  await expect(row).toContainText('abc')
  await row.getByRole('button', { name: 'Cover session' }).click()
  await expect(row).not.toContainText('abc')
  // It is covered again once another pane was looked at.
  await row.getByRole('button', { name: 'Show session' }).click()
  await page.locator('main canvas').nth(1).click()
  await expect(row).not.toContainText('abc')
})

test('a value is changed and another added', async ({ page, open }) => {
  const long = 'rye '.repeat(1000)
  const backend = await open({ ...answers, 'panes.StoredValue': long, 'panes.Store': null, 'panes.ClearCaches': null })
  const called = (name: string) => backend.calls.filter(([one]) => one === name).map(([, ...given]) => given)
  const list = await show(page)
  await list.getByRole('button', { name: 'Change basket' }).click()
  const field = list.getByLabel('Value of basket')
  await expect(field).toHaveValue(long) // All of it, and not as much as the list has.
  await field.press('Escape')
  await expect(field).toHaveCount(0)
  await list.getByRole('button', { name: 'Change basket' }).click()
  await field.fill('[]')
  await list.getByRole('button', { name: 'Store it' }).click()
  await expect.poll(() => called('panes.Store')).toEqual([[1, basket, '[]']])
  await expect(field).toHaveCount(0)

  await page.getByRole('button', { name: 'Add', exact: true }).click()
  const form = page.getByRole('form', { name: 'Add something' })
  await form.getByLabel('Its kind').selectOption('Cookie')
  await expect(form.getByRole('button', { name: 'Store it' })).toBeDisabled()
  await form.getByLabel('Its name').fill('lang')
  await form.getByLabel('Its value').fill('de')
  await form.getByLabel('Its value').press('Enter')
  await expect.poll(() => called('panes.Store').at(-1)?.slice(1)).toEqual([expect.objectContaining({ kind: 'cookie', name: 'lang' }), 'de'])
  await expect(form).toHaveCount(0)

  await page.getByRole('button', { name: 'Clear the caches' }).click()
  await expect(page.getByRole('button', { name: 'The caches are empty' })).toBeVisible()
  expect(called('panes.ClearCaches')).toEqual([[1]])
  expect(called('panes.ClearSite')).toEqual([])
})
