import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 400, height: 600 }, { ...plain, id: 2, width: 1200, height: 800 }]
const box = (x: number, y: number, width: number, height: number) => ({ x, y, width, height })
const plate = (layer: number, name: string, why: string, z: string, at: ReturnType<typeof box>, more = {}) => ({ layer, name, text: '', why, z, box: at, within: 1, parts: [at], ...more })
const [page400, card, note, bar] = [
  plate(1, 'html', 'page', '', box(0, 0, 400, 600)),
  plate(2, 'div.card', 'opacity', '', box(20, 100, 200, 200)),
  plate(3, 'p.note', 'z-index', '9999', box(20, 140, 100, 100)),
  plate(4, 'nav', 'position', '5', box(0, 0, 400, 160)),
]
const shape = (pane: number) => ({ pane, problem: '', box: box(20, 140, 100, 100), margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 1, styles: [] })
const answers = {
  'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Check': [],
  'panes.Stack': { problem: '', plates: [page400, card, note, bar], left: 0 },
  'panes.Over': { problem: '', sheets: [page400, card, note], own: true, over: [{ ...bar, share: 0.2, clear: false }, { ...plate(9, 'div.veil', 'z-index', '3', box(0, 0, 400, 600)), share: 1, clear: true }], left: 0 },
  'panes.Point': { name: 'p.note', path: ['html', 'div.card'], shapes: [shape(1), shape(2)] },
  'panes.PointLayer': (_: number, layer: number) => ({ name: `e${layer}`, path: ['html'], shapes: [shape(1), shape(2)] }),
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a page is pulled apart in its sheets, and each keeps only what is seen of it', async ({ page, open }) => {
  const backend = await open(answers)
  await expect(page.locator('#pane-1 canvas')).toBeVisible()
  await page.evaluate(() => {
    const canvas = document.querySelector<HTMLCanvasElement>('#pane-1 canvas')!
    Object.assign(canvas, { width: 400, height: 600 })
    const pen = canvas.getContext('2d')!
    pen.fillStyle = '#c4005f'
    pen.fillRect(0, 0, 400, 600)
  })
  await page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Check' }).click()
  await page.getByRole('group', { name: 'Check shows' }).getByRole('button', { name: 'Depth' }).click()
  const list = page.getByRole('region', { name: 'Its sheets' })
  await expect(list.getByRole('listitem')).toHaveText(['nav fixed or sticky, z-index 5', 'p.note z-index 9999', 'div.card by its opacity', 'html the page as a whole'])

  // The note is covered by the bar at its top, and is seen below that.
  const sheets = page.locator('.sheet canvas')
  await expect(sheets).toHaveCount(4)
  const seen = (x: number, y: number) => sheets.nth(2).evaluate((canvas: HTMLCanvasElement, [x, y]) => canvas.getContext('2d')!.getImageData(x * canvas.width, y * canvas.height, 1, 1).data[3], [x, y])
  await expect.poll(() => seen(0.5, 0.6)).toBe(255)
  expect(await seen(0.5, 0.1)).toBe(0)

  const turned = () => page.locator('.page').getAttribute('style')
  const before = await turned()
  await page.getByRole('group', { name: /^The page, pulled apart/ }).press('ArrowLeft')
  await expect.poll(turned).not.toBe(before)

  await list.getByRole('button', { name: /^p\.note/ }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.PointLayer').map(([, ...given]) => given)).toEqual([[1, 3, true]])
  await expect(page.locator('main .outline')).toHaveCount(2)
})

test('the inspector says what lies over an element, and why nothing gets it out', async ({ page, open }) => {
  const backend = await open(answers)
  await page.getByRole('button', { name: 'Build', exact: true }).click()
  await page.locator('main canvas').first().click()
  const over = page.getByRole('region', { name: 'What lies over it' })
  await expect(over.locator('summary')).toContainText('2 things')
  await over.locator('summary').click()
  await expect(over).toContainText('It is a sheet of its own, with z-index 9999.')
  await expect(over).toContainText('Nothing gets it off the sheet it is on: div.card, by its opacity.')
  await expect(over.getByRole('listitem')).toHaveText(['nav 20% of it, fixed or sticky, z-index 5', "div.veil All of it, z-index 3. It can't be seen, but takes the presses"])
  await over.getByRole('button', { name: 'nav' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.PointLayer').map(([, ...given]) => given)).toContainEqual([1, 4, true])
  await over.getByRole('button', { name: 'Pull the page apart' }).click()
  await expect(page.getByRole('region', { name: 'Its sheets' })).toBeVisible()
})
