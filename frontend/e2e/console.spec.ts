import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [
  { ...plain, id: 1, width: 390, height: 844 },
  { ...plain, id: 2, width: 1280, height: 800 },
  { ...plain, id: 3, width: 1920, height: 1080 },
]
const every = (times = 1) => panes.map(({ id }) => ({ pane: id, times }))
const line = (id: number, kind: string, text: string, said: object[], where = '', more = {}) => ({ id, kind, text, said, where, address: where && `http://localhost:5173/js/${where}`, given: null, calls: [], group: '', in: 0, time: 1767225600123, ...more })
const lines = [
  line(1, 'log', 'three loaves', every(2), 'shop.js:1'),
  line(2, 'warning', 'the shelf is <b>wide</b>', [{ pane: 1, times: 4 }], 'shop.js:7'),
  line(3, 'error', 'Uncaught ReferenceError: basket is not defined', every().slice(1), 'shop.js:14'),
]
const answers = { 'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Console': lines, 'panes.Run': null, 'panes.ClearConsole': null, 'panes.KeepLines': null, 'panes.Names': [], 'panes.Ahead': [], 'panes.Inside': [] }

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
  await expect(all.nth(0)).toContainText('×2')
  // A page's words are only words.
  await expect(all.nth(1)).toContainText('the shelf is <b>wide</b>')
  await expect(all.nth(1).getByRole('button')).toHaveText(['390 ×4'])
  await expect(all.nth(2).getByRole('button')).toHaveText(['1280', '1920'])
  await expect(all.nth(2).getByText('shop.js:14')).toHaveAttribute('title', 'http://localhost:5173/js/shop.js:14')
  await all.nth(2).getByRole('button', { name: 'Pick Wide' }).click()
  await expect(page.getByRole('figure').nth(2)).toHaveClass(/picked/)
  const shows = page.getByRole('group', { name: 'Console shows' })
  await expect(shows.getByRole('button')).toHaveText(['All 3', 'Errors 1', 'Warnings 1', 'Logs 1', 'Scripts 0'])
  await shows.getByRole('button', { name: 'Errors' }).click()
  await expect(all).toHaveCount(1)
  await shows.getByRole('button', { name: 'All' }).click()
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

type Fields = Record<string, object>
const value = (kind: string, text: string, inside: Fields = {}, more = {}) => ({ kind, text, style: '', inside: Object.entries(inside).map(([name, of]) => ({ name, key: null, value: of, quiet: false, print: '' })), more: false, held: 0, ...more })
const number = (n: number) => value('number', String(n))
const words = (text: string, style = '') => value('words', text, {}, { style })
/** What a pane said, if it isn't what the first one did. */
const differs = (pane: number, text: string, given: object[], held: number[]) => ({ pane, times: 1, text, given, held })
const state = (wide: number) => value('object', 'Object', { wide: number(wide), gap: number(16) })

test('an object is opened in every pane at once, and what differs is marked', async ({ page, open }) => {
  const asked: number[][] = []
  const field = (name: string, of: object, print: string) => ({ name, key: null, value: of, quiet: false, print })
  const inside: Record<number, object[]> = Object.fromEntries(
    panes.map(({ id, width }) => [
      id,
      [field('wide', number(width), `${width}`), field('gap', number(16), 'a'), field('constructor', value('object', 'Object', {}, { held: 10 + id }), 'b'), field('cost', value('getter', ''), 'getter'), ...(id === 1 ? [field('swipe', value('boolean', 'true'), 'c')] : [])],
    ]),
  )
  const backend = await open({
    ...answers,
    'panes.Console': [line(1, 'log', 'state {wide: 390, gap: 16}', panes.map(({ id, width }) => differs(id, id === 1 ? '' : `state ${width}`, [words('state '), state(width)], [0, id])), 'shop.js:9', { given: [words('state '), state(390)] })],
    'panes.Inside': (held: unknown) => {
      asked.push(held as number[])
      return (held as number[]).map((one) => ({ pane: one % 10, held: one, fields: inside[one] ?? [field('<b>deep</b>', value('string', 'x'), 'd')], left: 0, problem: '' }))
    },
    'panes.ReadField': (held: unknown) => number((held as number) * 3),
    'panes.InWords': (held: unknown) => `{"pane": ${held}}`,
  })
  await page.getByRole('button', { name: /^Debug/ }).click()
  const log = page.getByRole('log')
  await expect(log.locator('.line')).toContainText('state {wide: differs, gap: 16}')
  await log.getByRole('button', { name: /^Open state/ }).click()
  const row = (name: string) => log.locator('.row').filter({ hasText: new RegExp(`^\\s*${name}:`) })
  await expect(row('wide')).toHaveText('wide: differs 390 390 1280 1280 1920 1920')
  await expect(row('gap')).toHaveText('gap: 16')
  await expect(row('swipe')).toHaveText('swipe: differs true 390 not there 1280 1920')
  await expect(log.locator('.row.differs')).toHaveCount(2)
  // A name of the page's can be one that every object has.
  await log.getByRole('button', { name: 'Open constructor' }).click()
  await expect(log.getByText('<b>deep</b>')).toBeVisible()
  expect(asked).toEqual([[1, 2, 3], [11, 12, 13]])
  await row('cost').getByRole('button', { name: 'Read it' }).click()
  await expect(row('cost')).toHaveText('cost: 3 390 6 1280 9 1920')
  await log.getByLabel('Only what differs between the panes').check()
  await expect(log.locator('.row')).toHaveText([/wide: differs/, /swipe: differs/])
  await log.getByRole('button', { name: /^Close state/ }).click()
  await expect(log.locator('.row')).toHaveCount(0)
  expect(backend.calls.filter(([name]) => name === 'panes.ReadField')).toHaveLength(3)
})

test('groups fold, a table is sorted, and an error shows the calls that led to it', async ({ page, open }) => {
  const kite = (name: string, wide: number) => value('object', 'Object', { name: value('string', name), wide: number(wide) })
  const table = (wide: number) => value('table', 'Array(3)', { 0: kite('Delta', wide), 1: kite('Box', 9), 2: kite('Sled', 80) })
  const call = (name: string, where: string, library = false) => ({ name, where, address: `http://localhost:5173/${where}`, library })
  await open({
    ...answers,
    'panes.Console': [
      line(1, 'log', 'Starting', every(), '', { group: 'open' }),
      line(2, 'log', 'in it', every(), '', { in: 1 }),
      line(3, 'log', 'Closed', every(), '', { in: 1, group: 'closed' }),
      line(4, 'log', 'deeper', every(), '', { in: 3 }),
      line(5, 'log', 'a table', panes.map(({ id, width }) => differs(id, id === 1 ? '' : `${width}`, [table(width)], [id])), '', { given: [table(390)] }),
      line(6, 'error', 'Uncaught Error: no', every(), 'order.js:52', { calls: [call('openOrder', 'order.js:52'), call('dispatch', 'jquery.min.js:2', true), call('', 'shop.js:3')] }),
    ],
  })
  await page.getByRole('button', { name: /^Debug/ }).click()
  const log = page.getByRole('log')
  await expect(log.locator('.line')).toHaveCount(5)
  await expect(log.getByText('Closed 1 line')).toBeVisible()
  await log.getByRole('button', { name: 'Open Closed' }).click()
  await expect(log.getByText('deeper')).toBeVisible()
  await log.getByRole('button', { name: 'Close Starting' }).click()
  await expect(log.getByText('Starting 3 lines')).toBeVisible()
  await expect(log.getByText('deeper')).toHaveCount(0)
  // One that is looked for is found wherever it is.
  await page.getByLabel('Find a line').fill('deeper')
  await expect(log.getByText('deeper')).toBeVisible()
  await page.getByLabel('Find a line').fill('')

  const names = () => log.locator('tbody tr td:nth-child(2)')
  await expect(names()).toHaveText(['"Delta"', '"Box"', '"Sled"'])
  await log.getByRole('columnheader', { name: 'wide' }).getByRole('button').click()
  await expect(names()).toHaveText(['"Box"', '"Sled"', '"Delta"'])
  await expect(log.getByRole('columnheader', { name: 'wide' })).toHaveAttribute('aria-sort', 'ascending')
  await log.getByRole('columnheader', { name: 'wide' }).getByRole('button').click()
  await expect(names()).toHaveText(['"Delta"', '"Sled"', '"Box"'])
  await expect(log.locator('tbody tr').first()).toContainText('1920')

  await log.getByRole('button', { name: 'Open Uncaught' }).click()
  await expect(log.locator('li')).toHaveText([/at openOrder order\.js:52/, /at \(no name\) shop\.js:3/])
  await log.getByRole('button', { name: 'Show 1 more, from jquery.min.js' }).click()
  await expect(log.locator('li')).toHaveCount(3)
})

test("a page's own colours can be read in every theme, and fetch nothing", async ({ page, open, outside }) => {
  const styled = [words('shop', 'background: url(https://example.com/a.png) #24507f; color: #333; font-weight: bold; position: fixed'), words(' faint', 'color: #fffffe'), words(' dark', 'color: #000001')]
  await open({ ...answers, 'panes.Console': [line(1, 'log', 'shop faint dark', every(), '', { given: styled })] })
  await page.getByRole('button', { name: /^Debug/ }).click()
  const parts = page.getByRole('log').locator('.text > span')
  await expect(parts.nth(0)).toHaveCSS('background-color', 'rgb(36, 80, 127)')
  await expect(parts.nth(0)).toHaveCSS('position', 'static')
  const faint: string[] = []
  for (const look of ['Ink', 'Corporate', 'Phosphor', 'High Contrast'])
    for (const mode of ['Light', 'Dark']) {
      await page.getByRole('button', { name: 'Look', exact: true }).click()
      const menu = page.getByRole('dialog', { name: 'Look' })
      await menu.getByRole('button', { name: new RegExp(`^${look}`) }).click()
      await menu.getByRole('button', { name: mode, exact: true }).click()
      await page.keyboard.press('Escape')
      const found = await parts.evaluateAll((all) => {
        const bright = (colour: string) => {
          const [red, green, blue] = colour.match(/[\d.]+/g)!.map((part) => Number(part) / 255).map((part) => (part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4))
          return 0.2126 * red + 0.7152 * green + 0.0722 * blue
        }
        return all.map((part) => {
          const own = getComputedStyle(part).backgroundColor
          const ground = own === 'rgba(0, 0, 0, 0)' ? getComputedStyle(part.closest('.lines')!).backgroundColor : own
          const [low, high] = [bright(getComputedStyle(part).color), bright(ground)].sort((a, b) => a - b)
          return (high + 0.05) / (low + 0.05)
        })
      })
      found.forEach((ratio, i) => {
        if (ratio < (look === 'High Contrast' ? 7 : 4.5)) faint.push(`${i} in ${look}, ${mode}: ${ratio.toFixed(2)}`)
      })
    }
  expect(faint).toEqual([])
  expect(outside).toEqual([])
})

test('an element is picked in every pane', async ({ page, open }) => {
  const element = value('element', 'a#buy.button')
  const shape = (pane: number, problem = '') => ({ pane, problem, box: { x: 1, y: 1, width: 10, height: 10 }, margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 1, style: {} })
  let there = true
  const backend = await open({
    ...answers,
    'panes.Console': [line(1, 'log', 'button a#buy.button', every().map((said) => ({ ...said, text: '', given: null, held: [0, said.pane + 4] })), '', { given: [words('button '), element] })],
    'panes.PointLogged': () => (there ? { name: 'a#buy', path: [], shapes: panes.map(({ id }) => shape(id)) } : { name: '', path: [], shapes: [shape(1, 'missing')] }),
  })
  await page.getByRole('button', { name: /^Debug/ }).click()
  const press = () => page.getByRole('button', { name: 'Pick it in every pane' }).click()
  await press()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.PointLogged')).toEqual([['panes.PointLogged', 5, true]])
  await expect(page.getByRole('region', { name: 'Console' })).toBeVisible()
  there = false
  await press()
  await expect(page.getByText('It is no longer in the page.')).toBeVisible()
})

test('names that could come next are offered, and taken with Tab', async ({ page, open }) => {
  const named = (name: string, some: number[] = [], values: object[] = []) => ({ name, panes: some, values })
  const backend = await open({
    ...answers,
    'panes.Names': (of: unknown, part: unknown) => (of === 'shop' ? [named('columns', [], panes.map(({ id }) => ({ pane: id, value: number(id) }))), named('swipe', [1], [{ pane: 1, value: value('boolean', 'true') }])].filter(({ name }) => name.includes(part as string)) : part ? [named('shop'), named('shopping')] : []),
  })
  await page.getByRole('button', { name: /^Debug/ }).click()
  const field = page.getByLabel('Script')
  const list = page.getByRole('listbox', { name: 'What could come next' })
  const all = list.getByRole('option')
  await field.pressSequentially('sho')
  await expect(all).toHaveText([/^shop/, /^shopping/])
  await field.press('Tab')
  await expect(field).toHaveValue('shop')
  await expect(field).toBeFocused()
  await expect(list).toHaveCount(0)
  await field.pressSequentially('.')
  await expect(all).toHaveText(['columns 1 390 2 1280 3 1920', 'swipe only 390 true'])
  await expect(field).toHaveAttribute('aria-activedescendant', 'name-0')
  // Enter runs what was typed, unless one was chosen.
  await field.press('ArrowDown')
  await field.press('Enter')
  await expect(field).toHaveValue('shop.swipe')
  await field.press('Enter')
  await expect(field).toHaveValue('')
  expect(backend.calls.filter(([name]) => name === 'panes.Run')).toEqual([['panes.Run', 'shop.swipe']])
  // Escape closes only the list, and what was run before is offered too.
  await field.pressSequentially('shop.sw')
  await expect(all).toHaveText([/^swipe/, /^shop\.swipe ran before/])
  await field.press('Escape')
  await expect(list).toHaveCount(0)
  await expect(field).toHaveValue('shop.sw')
  // Text and comments aren't names.
  await field.fill("'sho")
  await expect(list).toHaveCount(0)
})

test('a script can have several lines, and says what it comes to', async ({ page, open }) => {
  const backend = await open({
    ...answers,
    'panes.Ahead': (script: unknown) => panes.map(({ id }) => ((script as string).includes('reload') ? { pane: id, value: null, says: 'may change', text: '' } : { pane: id, value: number(id > 1 ? 4 : 1), says: '', text: '' })),
  })
  await page.getByRole('button', { name: /^Debug/ }).click()
  const field = page.getByLabel('Script')
  const comes = page.locator('.ahead')
  await expect(comes).toContainText('runs it')
  const tall = (await field.boundingBox())!.height
  await field.pressSequentially('const a = 1')
  await field.press('Shift+Enter')
  await field.pressSequentially('a + 1 // why')
  await expect(field).toHaveValue('const a = 1\na + 1 // why')
  expect((await field.boundingBox())!.height).toBe(tall + 20)
  await expect(comes).toHaveText('Comes to 1 390 4 1280 1920')
  await field.fill('location.reload()')
  await expect(comes).toHaveText('This may change the page, so it only runs when you press Enter.')
  expect(backend.calls.filter(([name]) => name === 'panes.Run')).toEqual([])

  await page.getByRole('button', { name: 'How the console works' }).click()
  await page.getByLabel('Show an answer while I type').uncheck()
  await expect(comes).toHaveText('')
  await page.getByLabel('Keep the lines when a page loads again').check()
  await page.getByLabel('Show the time of each line').check()
  await expect(page.getByRole('log').locator('time').first()).toHaveText(/^\d\d:\d\d:\d\d\.123$/)
  await page.keyboard.press('Escape')
  await expect(page.getByLabel('Show the time of each line')).toHaveCount(0)
  await expect(page.getByRole('region', { name: 'Console' })).toBeVisible()
  // It is as it was left, and Go is told so.
  await page.reload()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.KeepLines')).toEqual([['panes.KeepLines', true], ['panes.KeepLines', true]])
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
