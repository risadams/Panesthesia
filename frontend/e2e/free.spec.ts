import type { Page } from '@playwright/test'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 400, height: 500 }, { ...plain, id: 2, width: 600, height: 500 }, { ...plain, id: 3, width: 800, height: 500 }]
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Change': null }

/** Where a pane is, once it stands still. The zoom takes a moment to fit them all. */
const box = async (page: Page, id: number) => {
  for (let last = ''; ; ) {
    const found = await page.locator(`#pane-${id}`).boundingBox()
    if (!found) throw new Error(`pane ${id} isn't there`)
    if (JSON.stringify(found) === last) return found
    last = JSON.stringify(found)
    await page.waitForTimeout(100)
  }
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a pane is put anywhere, and stays there', async ({ page, open }) => {
  const backend = await open(answers)
  const spots = () => {
    const last: Record<number, string> = {}
    for (const [name, pane] of backend.calls) if (name === 'panes.Change') last[(pane as { id: number }).id] = (pane as { spot: string }).spot
    return last
  }
  await expect(page.getByRole('figure')).toHaveCount(3)
  const before = await Promise.all([1, 2, 3].map((id) => box(page, id)))
  await page.getByRole('button', { name: 'Free', exact: true }).click()
  await expect.poll(() => Object.keys(spots())).toEqual(['1', '2', '3'])
  // They begin beside each other as they were.
  const after = await Promise.all([1, 2, 3].map((id) => box(page, id)))
  for (const i of [1, 2]) expect(Math.abs(after[i].x - after[0].x - (before[i].x - before[0].x))).toBeLessThanOrEqual(4)

  const name = page.locator('#pane-1 figcaption strong')
  await name.hover()
  await page.mouse.down()
  const { x, y } = await box(page, 1)
  await page.mouse.move(x + 200, y + 120, { steps: 4 })
  await page.mouse.up()
  await expect.poll(async () => (await box(page, 1)).x).toBeGreaterThan(x + 80)
  await expect.poll(() => spots()[1]).not.toBe('0,0')
  await expect(page.getByRole('status').filter({ hasText: ' is at ' })).toBeVisible()

  // The next launch has them there.
  const spot = spots()[1]
  await open({ ...answers, 'panes.Panes': panes.map((pane) => ({ ...pane, spot: spots()[pane.id] })) })
  await expect(page.getByRole('button', { name: 'Free', exact: true })).toHaveAttribute('aria-pressed', 'true')
  expect(spot).toMatch(/^\d+,\d+$/)
  const again = await box(page, 1)
  expect(again.y).toBeGreaterThan((await box(page, 2)).y)

  await page.getByRole('button', { name: 'Tidy up' }).click()
  await expect.poll(async () => (await box(page, 1)).y - (await box(page, 2)).y).toBeLessThanOrEqual(0)
})

test('the arrow keys move a pane, and the canvas', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.Panes': panes.map((pane, i) => ({ ...pane, spot: `${i * 1000},0` })) })
  await page.getByRole('button', { name: 'Free', exact: true }).click()
  for (let i = 0; i < 12; i++) {
    const larger = page.getByRole('button', { name: 'Larger' })
    if (await larger.isEnabled()) await larger.click()
  }
  const mover = page.getByRole('button', { name: 'Move the 400 by 500 pane with the arrow keys' })
  await mover.focus()
  const before = await box(page, 1)
  await page.keyboard.press('ArrowRight')
  await page.keyboard.press('ArrowDown')
  await expect(mover).toBeFocused()
  await expect.poll(async () => (await box(page, 1)).x - before.x).toBeGreaterThanOrEqual(16)
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Change').at(-1)?.[1]).toMatchObject({ id: 1, width: 400 })

  const canvas = page.getByRole('main', { name: 'Canvas' })
  await canvas.focus()
  await page.keyboard.press('ArrowRight')
  await expect.poll(() => canvas.evaluate((main) => main.scrollLeft)).toBeGreaterThan(0)
  await box(page, 2) // The browser eases into place after a key.
  await canvas.evaluate((main) => main.scrollTo(0, 0))
  const at = await canvas.boundingBox()
  if (!at) throw new Error('there is no canvas')
  await page.mouse.move(at.x + 400, at.y + 8)
  await page.mouse.down()
  await page.mouse.move(at.x + 200, at.y + 8, { steps: 3 })
  await page.mouse.up()
  await expect.poll(() => canvas.evaluate((main) => main.scrollLeft)).toBe(200)
})

test('a set is saved with where its panes are', async ({ page, open }) => {
  const put = panes.map((pane, i) => ({ ...pane, spot: `${i * 900},${i * 100}` }))
  const set = { name: 'Beside', row: false, free: true, address: '', panes: put }
  const backend = await open({ ...answers, 'panes.Sets': [set], 'panes.UseSet': put, 'panes.SaveSet': [set] })
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  await page.getByRole('button', { name: 'Sets', exact: true }).click()
  await page.getByRole('button', { name: /^Beside/ }).click()
  await expect(page.getByRole('button', { name: 'Free', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await expect.poll(async () => (await box(page, 3)).y > (await box(page, 2)).y).toBe(true)
  await page.getByRole('button', { name: 'Panes', exact: true }).click()
  await page.getByRole('button', { name: 'Sets', exact: true }).click()
  await page.getByRole('button', { name: 'Replace' }).click()
  await expect.poll(() => backend.calls.find(([name]) => name === 'panes.SaveSet')).toEqual(['panes.SaveSet', 'Beside', 'free', false])
})

test('what is on a caption can still be pressed where the caption is what moves the pane', async ({ page, open }) => {
  await open({ ...answers, 'panes.Panes': panes.map((pane) => ({ ...pane, spot: `${pane.id * 900},0` })), 'panes.Console': [{ id: 1, kind: 'error', text: 'It broke', said: [{ pane: 2, times: 1 }], where: '', address: '' }] })
  await page.getByRole('button', { name: 'Free', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Tidy up' })).toBeVisible()
  await page.getByRole('button', { name: '1 error in the 600 by 500 pane' }).click()
  await expect(page.getByText('It broke')).toBeVisible()
})
