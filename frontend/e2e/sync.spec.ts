import type { Page } from '@playwright/test'
import { expect, test } from './support'

const answers = {
  'panes.Panes': [
    { id: 1, width: 390, height: 300 },
    { id: 2, width: 800, height: 500 },
    { id: 3, width: 900, height: 500 },
  ],
  'panes.Show': null,
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

/** Has Go say something, as Wails passes it on. */
function say(page: Page, name: string, data: unknown) {
  return page.evaluate((event) => {
    ;(window as unknown as { _wails: { dispatchWailsEvent: (event: unknown) => void } })._wails.dispatchWailsEvent(event)
  }, { name, data })
}

test('panes are synced unless they are set apart', async ({ page, open }) => {
  const backend = await open(answers)
  const last = () => backend.calls.filter(([name]) => name === 'panes.Together').at(-1)?.[1]
  await expect.poll(last).toEqual([1, 2, 3])
  const second = page.getByLabel('Sync the 800 by 500 pane')
  await second.uncheck()
  await expect.poll(last).toEqual([1, 3])

  // Turning it all off and on again keeps the one that was set apart.
  await page.getByLabel('Sync panes').uncheck()
  await expect.poll(last).toEqual([])
  await expect(second).toBeDisabled()
  await page.getByLabel('Sync panes').check()
  await expect.poll(last).toEqual([1, 3])
  await second.check()
  await expect.poll(last).toEqual([1, 2, 3])
})

test('a pane says when it has not followed', async ({ page, open }) => {
  await open(answers)
  const pane = page.getByRole('figure').filter({ hasText: '390 × 300' })
  const canvas = page.getByLabel('The page at 390 by 300')
  await expect(canvas).toBeVisible()
  const before = await canvas.boundingBox()
  await say(page, 'followed', { pane: 1, problem: 'hidden' })
  await expect(pane.getByRole('status')).toHaveText('Hidden at this size')
  // There is room for all of it, even in a phone's pane at half its size.
  expect(await pane.getByRole('status').evaluate((note) => note.scrollWidth <= note.clientWidth)).toBe(true)
  await expect(page.getByText('Hidden at this size')).toHaveCount(1)
  expect(await canvas.boundingBox()).toEqual(before) // Nothing moves under the pointer.
  await say(page, 'followed', { pane: 1, problem: '' })
  await expect(pane.getByRole('status')).toHaveText('')
})
