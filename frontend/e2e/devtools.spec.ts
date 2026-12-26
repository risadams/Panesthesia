import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
]
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Tools': null, 'panes.CloseTools': null, 'panes.ShowTools': null, 'panes.UseTools': null }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

const debug = (page: Page) => page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: /^Debug/ }).click()
const show = async (page: Page) => {
  await debug(page)
  await page.getByRole('button', { name: 'DevTools', exact: true }).click()
}

test('DevTools fill the bench, and are used like a page', async ({ page, open }) => {
  const backend = await open(answers)
  const called = (name: string) => backend.calls.filter(([one]) => one === name).map(([, ...given]) => given)
  await page.getByLabel('The page at 1280 by 800').click()
  await show(page)
  const tools = page.getByLabel('DevTools for the 1280 by 800 pane')
  await expect(tools).toBeVisible()
  const box = (await tools.boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 }
  expect(called('panes.Tools')).toEqual([[2, box.width, box.height, false]])
  await expect.poll(() => called('panes.ShowTools').at(-1)).toEqual([box.width, box.height, 1])

  // One that is pressed takes the keys, and those that are the window's own elsewhere.
  await tools.click({ position: { x: 30, y: 12 } })
  await page.keyboard.press('Control+k')
  await expect.poll(() => called('panes.UseTools').flat(2)).toContainEqual(expect.objectContaining({ kind: 'press', x: expect.closeTo(30) as unknown, y: expect.closeTo(12) as unknown }))
  await expect.poll(() => called('panes.UseTools').flat(2)).toContainEqual(expect.objectContaining({ kind: 'keydown', key: 'k' }))
  await expect(page.getByRole('dialog')).toHaveCount(0)

  // What opens outside the page is shown over it, and not over a pane.
  await say(page, 'asked', { pane: 0, kind: 'suggestions', x: 10, y: 10, width: 100, height: 20, value: '', options: [{ label: 'top', group: '' }, { label: 'frame', group: '' }], selected: -1 })
  await page.getByRole('region', { name: 'DevTools' }).getByRole('option', { name: 'frame' }).click()
  await expect.poll(() => called('panes.UseTools').flat(2)).toContainEqual({ kind: 'choose', text: 'frame' })
})

test('DevTools stay with their pane until they are given another', async ({ page, open }) => {
  const backend = await open(answers)
  const opened = () => backend.calls.filter(([one]) => one === 'panes.Tools' || one === 'panes.CloseTools').map(([name, id]) => (name === 'panes.Tools' ? id : 'closed'))
  await show(page)
  await expect.poll(opened).toEqual([1])
  await page.getByLabel('The page at 1280 by 800').click()
  await expect(page.getByLabel('DevTools for the 390 by 844 pane')).toBeVisible()
  await page.getByRole('button', { name: 'The 1280 by 800 pane', exact: true }).click()
  await expect(page.getByLabel('DevTools for the 1280 by 800 pane')).toBeVisible()
  await expect.poll(opened).toEqual([1, 2])
  await debug(page)
  await expect.poll(opened).toEqual([1, 2, 'closed'])

  // They can close by themselves.
  await debug(page)
  await expect.poll(opened).toHaveLength(4)
  await say(page, 'untooled', true)
  await expect(page.getByRole('region', { name: 'DevTools' })).toHaveCount(0)
})

test('DevTools that fail to open say so', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Tools': () => {
      throw new Error('opening the browser’s tools: context deadline exceeded')
    },
  })
  await show(page)
  await expect(page.getByRole('region', { name: 'DevTools' })).toContainText("The browser didn't open them")
})

test('DevTools that are pinned to the right are the same ones, at another size', async ({ page, open }) => {
  const backend = await open(answers)
  const called = (name: string) => backend.calls.filter(([one]) => one === name).map(([, ...given]) => given)
  await show(page)
  const tools = page.getByLabel('DevTools for the 390 by 844 pane')
  await expect(tools).toBeVisible()
  await expect.poll(() => called('panes.ShowTools').length).toBeGreaterThan(0)
  const before = (await tools.boundingBox())!
  await page.getByRole('button', { name: 'Pin to the right' }).click()
  await expect.poll(async () => (await tools.boundingBox())!.height).toBeGreaterThan(before.height + 100)
  const after = (await tools.boundingBox())!
  await expect.poll(() => called('panes.ShowTools').at(-1)).toEqual([after.width, after.height, 1])
  expect(called('panes.Tools')).toHaveLength(1)
  expect(called('panes.CloseTools')).toHaveLength(0)
})
