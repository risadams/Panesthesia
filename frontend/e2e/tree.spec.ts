import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
]
const shape = (pane: number) => ({ pane, problem: '', box: { x: 20, y: 40, width: 300, height: 72 }, margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 1, styles: [] })
const row = (id: number, depth: number, tag: string, more = {}) => ({ id, depth, tag, name: '', text: '', kids: false, open: false, picked: false, hidden: false, ...more })

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

/** A page with a list in it, that opens, closes and is picked from as Go has it. */
function site() {
  let [open, picked] = [false, 0]
  const rows = () =>
    [
      row(1, 0, 'html', { kids: true, open: true }),
      row(2, 1, 'body', { kids: true, open: true }),
      row(3, 2, 'ul', { name: '.shelf', kids: true, open }),
      ...(open ? [row(4, 3, 'li', { text: 'Rye' }), row(5, 3, 'li', { text: '<b>Brioche</b>', hidden: true })] : []),
      row(6, 2, 'footer', { text: 'Bye' }),
    ].map((one) => ({ ...one, picked: one.id === picked }))
  return {
    'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null,
    'panes.Point': () => {
      ;[open, picked] = [true, 4]
      return { name: 'li', path: ['html', 'body', 'ul.shelf'], shapes: [shape(1), shape(2)] }
    },
    'panes.PointLayer': (_: number, id: number, pick: boolean) => {
      if (pick) picked = id
      return { name: rows().find((one) => one.id === id)?.tag, path: ['html'], shapes: [shape(1), shape(2)] }
    },
    'panes.Layers': (_: number, flip: number) => {
      if (flip === 3) open = !open
      return { rows: rows(), left: 0 }
    },
  }
}

test('the elements are a tree, which shows and picks what is in it', async ({ page, open }) => {
  const backend = await open(site())
  await page.getByRole('button', { name: 'Build' }).click()
  const items = page.getByRole('tree').getByRole('treeitem')
  await expect(items).toHaveCount(4)
  await items.nth(2).locator('.turn').click()
  await expect(items).toHaveText([/html/, /body/, /ul\.shelf/, /li\s*Rye/, /li\s*<b>Brioche<\/b>/, /footer\s*Bye/])
  await expect(items.nth(4)).toHaveAttribute('title', 'Not shown on the page')
  await items.nth(5).hover()
  await expect(page.locator('main .outline').first()).toContainText('footer')
  expect(backend.calls.filter(([name]) => name === 'panes.PointLayer').at(-1)).toEqual(['panes.PointLayer', 1, 6, false])
  await items.nth(5).click()
  await expect(items.nth(5)).toHaveAttribute('aria-selected', 'true')
  await expect(page.getByRole('complementary', { name: 'Inspector' }).getByRole('heading', { name: 'footer' })).toBeVisible()
  await page.mouse.move(700, 500)
  await expect(page.locator('main .outline b')).toHaveCount(0)
})

test('what is picked in a pane is picked in the tree', async ({ page, open }) => {
  await open(site())
  await page.getByRole('button', { name: 'Build' }).click()
  await expect(page.getByRole('treeitem')).toHaveCount(4)
  await page.locator('main canvas').first().click()
  await expect(page.getByRole('treeitem', { selected: true })).toHaveText(/li\s*Rye/)
})

test('the keys go through it as in any tree', async ({ page, open }) => {
  await open(site())
  await page.getByRole('button', { name: 'Build' }).click()
  const at = (name: string) => expect(page.getByRole('treeitem', { name })).toBeFocused()
  await page.getByRole('treeitem', { name: 'html' }).focus()
  await page.keyboard.press('ArrowDown')
  await at('body')
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('ArrowRight')
  await expect(page.getByRole('treeitem')).toHaveCount(6)
  await at('ul.shelf')
  await page.keyboard.press('ArrowRight')
  await at('Rye')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('treeitem', { selected: true })).toHaveText(/Rye/)
  await at('Rye')
  await page.keyboard.press('ArrowLeft')
  await at('ul.shelf')
  await page.keyboard.press('ArrowLeft')
  await expect(page.getByRole('treeitem')).toHaveCount(4)
  await page.keyboard.press('End')
  await at('footer')
})

test('it is asked for again when the page says so, and not when the element moves', async ({ page, open }) => {
  const backend = await open(site())
  const asked = () => backend.calls.filter(([name]) => name === 'panes.Layers').length
  await page.getByRole('button', { name: 'Build' }).click()
  await page.locator('main canvas').first().click()
  await expect(page.getByRole('treeitem', { selected: true })).toHaveCount(1)
  const before = asked()
  await say(page, 'shaped', { ...shape(1), box: { x: 0, y: 0, width: 300, height: 72 } })
  await say(page, 'grown', 2) // That is another pane.
  await say(page, 'grown', 1)
  await expect.poll(asked).toBe(before + 1)
})

test('it stays closed once it was closed', async ({ page, open }) => {
  await open(site())
  await page.getByRole('button', { name: 'Build' }).click()
  await page.getByRole('button', { name: 'Close the layers' }).click()
  await page.reload()
  await page.getByRole('button', { name: 'Build' }).click()
  await expect(page.getByRole('tree')).toHaveCount(0)
  await page.getByRole('button', { name: 'Layers', exact: true }).click()
  await expect(page.getByRole('tree')).toBeVisible()
})
