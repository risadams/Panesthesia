import type { Page } from '@playwright/test'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
]
const lines = (hours: string) => ['<!DOCTYPE html>', '<body>', ...Array.from({ length: 400 }, (_, i) => `<p>Loaf ${i + 1}</p>`), `<p id="hours">${hours}</p>`, '</body>'].join('\n')
const answers = {
  'panes.Panes': panes,
  'panes.Show': null,
  'panes.Input': null,
  'panes.Source': (id: number) => (id === 1 ? { sent: lines('Closed'), now: lines('<b>Open</b>'), cut: false } : { sent: lines('Closed'), now: lines('Closed'), cut: false }),
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

async function show(page: Page) {
  await page.getByRole('button', { name: 'Debug' }).click()
  await page.getByRole('button', { name: 'Source', exact: true }).click()
}

test('the source is there as it was sent and as it is', async ({ page, open }) => {
  await open(answers)
  await show(page)
  const sent = page.getByRole('region', { name: 'As it was sent' })
  const now = page.getByRole('region', { name: 'As it is now' })
  await expect(sent.locator('.row').first()).toContainText('<!DOCTYPE html>')
  expect(await sent.locator('.row').count()).toBeLessThan(100) // Those in sight, and not all of them.

  // What is found is brought to where it is seen, in both.
  const field = page.getByLabel('Find in the source')
  await field.fill('HOURS')
  await expect(page.getByRole('status').filter({ hasText: '1 of 1' })).toBeVisible()
  await expect(sent.locator('.here')).toContainText('<p id="hours">Closed</p>')
  await expect(now.locator('.here')).toContainText('<p id="hours"><b>Open</b></p>') // The page's HTML is only words.
  await expect(sent.locator('.here')).toBeInViewport()
  await expect(now.locator('.here')).toBeInViewport()
  await field.fill('Loaf 20')
  await expect(page.getByText('1 of 11')).toBeVisible()
  await field.press('Shift+Enter')
  await expect(page.getByText('11 of 11')).toBeVisible()
  await expect(now.locator('.here')).toContainText('Loaf 209')
  await field.press('Enter')
  await expect(now.locator('.here')).toContainText('Loaf 20')
  await field.fill('bagel')
  await expect(page.getByText('Not there')).toBeVisible()
})

test('only what differs is listed, of the pane in use', async ({ page, open }) => {
  await open(answers)
  await show(page)
  await page.getByRole('button', { name: 'What differs' }).click()
  const list = page.getByRole('region', { name: 'What differs' })
  await expect(list.locator('.row')).toHaveCount(7)
  await expect(list.locator('.left')).toContainText('399 lines are the same')
  await expect(list.locator('.gone')).toContainText('403')
  await expect(list.locator('.gone')).toContainText('<p id="hours">Closed</p>')
  await expect(list.locator('.new')).toContainText('<p id="hours"><b>Open</b></p>')
  await page.locator('main canvas').nth(1).click()
  await expect(page.getByText('It is as it was sent.')).toBeVisible()
})

test('a pane whose source is not known says why', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Source': () => {
      throw new Error('this page came from the browser and not from its server')
    },
  })
  await show(page)
  await expect(page.getByText('This page came from the browser and not from its server.')).toBeVisible()
})
