import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
  { ...plain, id: 3, width: 1920, height: 1080 },
]
const every = (times = 1) => panes.map(({ id }) => ({ pane: id, times }))
const line = (id: number, kind: string, text: string, said: object[], where = '') => ({ id, kind, text, said, where, address: where && `http://localhost:5173/js/${where}` })
const lines = [
  line(1, 'log', 'three loaves', every(2), 'shop.js:1'),
  line(2, 'warning', 'the shelf is <b>wide</b>', [{ pane: 1, times: 4 }], 'shop.js:7'),
  line(3, 'error', 'Uncaught ReferenceError: basket is not defined', every().slice(1), 'shop.js:14'),
]
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Console': lines, 'panes.Run': null, 'panes.ClearConsole': null }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('what the pages say is one list, with who said it', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: 'Debug, 1 error' }).click()
  const log = page.getByRole('log')
  const all = log.locator('.line')
  await expect(all).toHaveCount(3)
  await expect(all.nth(0)).toContainText('three loaves')
  await expect(all.nth(0)).toContainText('Every pane ×2')
  // A page's words are only words.
  await expect(all.nth(1)).toContainText('the shelf is <b>wide</b>')
  await expect(all.nth(1).getByRole('button')).toHaveText(['390 ×4'])
  await expect(all.nth(2).getByRole('button')).toHaveText(['1280', '1920'])
  await expect(all.nth(2).getByText('shop.js:14')).toHaveAttribute('title', 'http://localhost:5173/js/shop.js:14')
  await all.nth(2).getByRole('button', { name: 'Pick Wide' }).click()
  await expect(page.getByRole('figure').nth(2)).toHaveClass(/picked/)
  await page.getByLabel('Console shows').selectOption('Errors')
  await expect(all).toHaveCount(1)
  await page.getByLabel('Console shows').selectOption('Everything')
  await page.getByLabel('Find a line').fill('SHOP.js wide')
  await expect(all).toHaveText([/the shelf is/])
  await page.getByLabel('Find a line').fill('rye')
  await expect(page.getByText('No line is like that.')).toBeVisible()
  await page.getByRole('button', { name: 'Close' }).click()
  await expect(log).toHaveCount(0)
})

test('it is asked for again when it changes, and only while it shows', async ({ page, open }) => {
  let now: object[] = []
  const backend = await open({ ...answers, 'panes.Console': () => now })
  const asked = () => backend.calls.filter(([name]) => name === 'panes.Console').length
  await expect.poll(asked).toBe(1)
  await say(page, 'logged', { lines: 2, panes: { 1: 2, 2: 1 } })
  await expect(page.getByRole('button', { name: 'Debug, 2 errors' })).toBeVisible()
  expect(asked()).toBe(1)
  await page.getByRole('button', { name: /^Debug/ }).click()
  await expect(page.getByText('The pages have said nothing yet.')).toBeVisible()
  now = Array.from({ length: 80 }, (_, i) => line(i + 1, 'log', `line ${i}`, every()))
  await say(page, 'logged', { lines: 0, panes: {} })
  // The newest is in sight, unless someone has scrolled up to read.
  await expect(page.getByText('line 79')).toBeInViewport()
  await page.getByRole('log').evaluate((log) => (log.scrollTop = 0))
  now = [...now, line(81, 'log', 'line 80', every())]
  await say(page, 'logged', { lines: 0, panes: {} })
  await expect(page.getByText('line 80')).toBeAttached()
  await expect(page.getByText('line 0')).toBeInViewport()
  await expect(page.getByRole('button', { name: 'Debug', exact: true })).toBeVisible()
})

test('someone who has just scrolled up stays there, and a bench made smaller stays at the end', async ({ page, open }) => {
  let now = Array.from({ length: 80 }, (_, i) => line(i + 1, 'log', `line ${i}`, every()))
  await open({ ...answers, 'panes.Console': () => now })
  await page.getByRole('button', { name: /^Debug/ }).click()
  await expect(page.getByText('line 79')).toBeInViewport()
  for (let i = 0; i < 4; i++) await page.getByRole('separator', { name: 'How tall' }).press('ArrowDown')
  await expect(page.getByText('line 79')).toBeInViewport({ ratio: 1 })
  now = [...now, line(81, 'log', 'line 80', every())]
  await say(page, 'logged', { lines: 0, panes: {} })
  await expect(page.getByText('line 80')).toBeInViewport()
  // More can come before the browser has said that it was scrolled.
  await page.getByRole('log').evaluate((log) => {
    addEventListener('scroll', (event) => event.stopImmediatePropagation(), true)
    log.scrollTop = 0
  })
  now = [...now, line(82, 'log', 'line 81', every())]
  await say(page, 'logged', { lines: 0, panes: {} })
  await expect(page.getByText('line 81')).toBeAttached()
  await expect(page.getByText('line 0')).toBeInViewport()
})

test('a script is run in every pane, and the ones before are an arrow away', async ({ page, open }) => {
  const backend = await open(answers)
  await page.getByRole('button', { name: /^Debug/ }).click()
  const field = page.getByLabel('Script')
  for (const script of ['document.title', 'innerWidth']) {
    await field.fill(script)
    await field.press('Enter')
    await expect(field).toHaveValue('')
  }
  await field.press('ArrowUp')
  await expect(field).toHaveValue('innerWidth')
  await field.press('ArrowUp')
  await expect(field).toHaveValue('document.title')
  await page.getByRole('button', { name: 'Run in every pane' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Run').map(([, script]) => script)).toEqual(['document.title', 'innerWidth', 'document.title'])
  await field.press('ArrowUp')
  await field.press('ArrowDown')
  await expect(field).toHaveValue('')
  await page.getByRole('button', { name: 'Clear' }).click()
  await expect.poll(() => backend.calls.map(([name]) => name)).toContain('panes.ClearConsole')
})

test('each pane says how many errors it had, and shows them', async ({ page, open }) => {
  await open(answers)
  await expect(page.getByRole('figure').nth(0).getByRole('button', { name: /error/ })).toHaveCount(0)
  await page.getByRole('button', { name: '1 error in the 1280 by 800 pane' }).click()
  const all = page.getByRole('log').locator('.line')
  await expect(page.getByLabel('Lines of')).toHaveValue('2')
  await expect(all).toHaveText([/three loaves/, /basket is not defined/])
  await page.getByLabel('Lines of').selectOption('Every pane')
  await expect(all).toHaveCount(3)
  await say(page, 'logged', { lines: 120, panes: { 1: 120 } })
  await expect(page.getByRole('button', { name: '120 errors in the 390 by 844 pane' })).toHaveText('99+')
  await expect(page.getByRole('button', { name: /in the 1280 by 800 pane/ }).filter({ hasText: /^\d/ })).toHaveCount(0)
  // A pane that was chosen and has gone leaves every pane's lines.
  await page.getByLabel('Lines of').selectOption('1')
  await expect(all).toHaveCount(2)
  await say(page, 'arranged', panes.slice(1))
  await expect(all).toHaveCount(3)
})

test('only one bench is open at a time', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: /^Debug/ }).click()
  await page.getByRole('button', { name: 'Agent', exact: true }).click()
  await expect(page.getByRole('region', { name: 'Agent' })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Console' })).toHaveCount(0)
})

test('the bench is as tall as it was dragged, and leaves room for the panes', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: /^Debug/ }).click()
  const bench = page.getByRole('region', { name: 'Console' })
  const edge = page.getByRole('separator', { name: 'How tall' })
  const tall = async () => (await bench.boundingBox())!.height
  const [before, at] = [await tall(), (await edge.boundingBox())!]
  await page.mouse.move(400, at.y + 4)
  await page.mouse.down()
  await page.mouse.move(400, at.y + 104, { steps: 4 })
  await page.mouse.up()
  await expect.poll(tall).toBe(before - 100)
  await edge.press('ArrowUp')
  await expect.poll(tall).toBe(before - 80)
  // So are its other parts, after a reload too.
  await page.reload()
  await page.getByRole('button', { name: 'Network', exact: true }).click()
  expect((await page.getByRole('region', { name: 'Network' }).boundingBox())!.height).toBe(before - 80)
  for (let i = 0; i < 40; i++) await edge.press('ArrowUp')
  expect((await page.locator('main').boundingBox())!.height).toBeGreaterThan(100)
  await expect(page.getByRole('contentinfo')).toBeInViewport({ ratio: 1 })
})

test('the panel is pinned to the right, is as wide as it was dragged, and stays there', async ({ page, open }) => {
  await open(answers)
  await page.getByRole('button', { name: /^Debug/ }).click()
  const bench = page.getByRole('region', { name: 'Console' })
  const box = async () => (await bench.boundingBox())!
  const canvas = async () => (await page.locator('main').boundingBox())!
  const tall = (await box()).height
  await page.getByLabel('Script').fill('document.title')
  await bench.getByRole('button', { name: 'Pin to the right' }).click()
  // It is the same one, so what is being written in it is still there.
  await expect(page.getByLabel('Script')).toHaveValue('document.title')
  const window = page.viewportSize()!
  await expect.poll(async () => (await box()).x + (await box()).width).toBe(window.width)
  expect((await canvas()).x + (await canvas()).width).toBeLessThanOrEqual((await box()).x)
  expect((await canvas()).y + (await canvas()).height).toBeCloseTo((await box()).y + (await box()).height, 0)

  const edge = page.getByRole('separator', { name: 'How wide' })
  const [before, at] = [(await box()).width, (await edge.boundingBox())!]
  await page.mouse.move(at.x + 4, 400)
  await page.mouse.down()
  await page.mouse.move(at.x + 64, 400, { steps: 4 })
  await page.mouse.up()
  await expect.poll(async () => (await box()).width).toBe(before - 60)
  await edge.press('ArrowLeft')
  await expect.poll(async () => (await box()).width).toBe(before - 40)

  // So is each of its parts, and after a reload.
  await page.reload()
  await page.getByRole('button', { name: 'Network', exact: true }).click()
  expect((await page.getByRole('region', { name: 'Network' }).boundingBox())!.width).toBe(before - 40)
  for (let i = 0; i < 60; i++) await edge.press('ArrowLeft')
  expect((await canvas()).width).toBeGreaterThan(300)
  await expect(page.getByRole('contentinfo')).toBeInViewport({ ratio: 1 })

  // At the bottom it is as tall as before.
  await page.keyboard.press('Control+k')
  await page.keyboard.type('pin debug')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('separator', { name: 'How tall' })).toBeVisible()
  expect((await page.getByRole('region', { name: 'Network' }).boundingBox())!.height).toBe(tall)
})

test('each tool opens where it was pinned, and at the bottom if there is no room beside the panes', async ({ page, open }) => {
  await open(answers)
  const [wide, tall] = ['How wide', 'How tall'].map((name) => page.getByRole('separator', { name }))
  const rail = page.getByRole('navigation', { name: 'Tools' })
  await rail.getByRole('button', { name: /^Debug/ }).click()
  await expect(tall).toBeVisible()
  await rail.getByRole('button', { name: 'Compare' }).click()
  await expect(wide).toBeVisible()
  await page.getByRole('button', { name: 'Pin to the bottom' }).click()
  await expect(tall).toBeVisible()
  await rail.getByRole('button', { name: 'Share' }).click()
  await expect(wide).toBeVisible()

  const before = page.viewportSize()!
  await page.setViewportSize({ width: 720, height: 700 })
  await expect(tall).toBeVisible()
  await expect(page.getByRole('button', { name: /^Pin to/ })).toHaveCount(0)
  await page.setViewportSize(before)
  await expect(wide).toBeVisible()
  await page.reload()
  await rail.getByRole('button', { name: 'Compare' }).click()
  await expect(tall).toBeVisible()
})

for (const tool of ['Debug', 'Build', 'Check', 'Compare', 'Share']) test(`${tool} can be closed however wide its panel is, in every theme`, async ({ page, open }) => {
  await open(answers)
  const rail = page.getByRole('navigation', { name: 'Tools' })
  const lost: string[] = []
  await rail.getByRole('button', { name: new RegExp(`^${tool}`) }).click()
  const down = page.getByRole('button', { name: 'Pin to the bottom' })
  await expect(page.getByRole('separator', { name: /^How/ })).toBeVisible()
  if (await down.isVisible()) await down.click()
  const parts = page.locator('header .parts button')
  for (let at = 0; at < (await parts.count()); at++) {
    await parts.nth(at).click()
    await expect(parts.nth(at)).toHaveAttribute('aria-pressed', 'true')
    const found = await parts.nth(at).evaluate((button) => {
      const [header, root] = [button.closest('header')!, document.documentElement]
      const panel = header.parentElement!
      const before = root.dataset.uiTheme
      const lost: string[] = []
      for (const look of ['ink', 'corporate', 'phosphor', 'contrast']) {
        root.dataset.uiTheme = look
        for (const width of [480, 560, 720, 960, 1040, 1080, 1090, 1120, 1160, 1208, 1280]) {
          panel.style.width = `${width}px`
          const over = header.querySelector('[aria-label="Close"]')!.getBoundingClientRect().right - panel.getBoundingClientRect().right
          if (over > 0) lost.push(`${button.textContent} in ${look} at ${width}: ${Math.round(over)} over`)
          const ends = header.querySelector('.ends')!.getBoundingClientRect()
          const under = [...header.querySelectorAll('.parts > *, .controls > *')].some((one) => {
            const box = one.getBoundingClientRect()
            return box.right > ends.left + 1 && box.left < ends.right && box.bottom > ends.top + 1 && box.top < ends.bottom - 1
          })
          if (under) lost.push(`${button.textContent} in ${look} at ${width}: under the buttons at the end`)
        }
      }
      if (before) root.dataset.uiTheme = before
      else delete root.dataset.uiTheme
      panel.style.width = ''
      return lost
    })
    lost.push(...found)
  }
  expect(lost).toEqual([])
})
