import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 390, height: 600 }, { ...plain, id: 2, width: 1200, height: 800 }]
const finding = { kind: 'picture', layer: 3, name: 'img.logo', text: '', a: 0, b: 0, bad: true }
const checked = (pane: number) => ({ pane, problem: '', findings: [finding], headings: [], unsure: 0, apart: 0, left: 0 })
const page1 = { address: 'https://shop.example/', problem: '', status: 200, found: [checked(1), checked(2)], known: 3, done: false, why: '', refused: 0, left: 0 }

test('many pages of a site are looked at, and what they share is said once', async ({ page, open }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
  let finish: (nothing: null) => void = () => undefined
  const backend = await open({
    'panes.Panes': panes, 'panes.Show': null, 'panes.Check': [], 'panes.StopWalk': null, 'panes.SaveReport': true, 'panes.Open': 'https://shop.example/about',
    'panes.WalkSite': () => new Promise((done) => (finish = done)),
  })
  const calls = (which: string) => backend.calls.filter(([name]) => name === which).map(([, ...given]) => given)
  for (const pane of [1, 2]) await say(page, 'went', { pane, address: 'https://shop.example/', loading: false, back: false, forward: false, crashed: false, turn: 1 })
  await page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Check' }).click()
  await page.getByRole('group', { name: 'Check shows' }).getByRole('button', { name: 'Many pages' }).click()
  const bench = page.getByRole('region', { name: 'Many pages' })
  await bench.getByRole('button', { name: 'A list' }).click()
  await bench.getByRole('textbox', { name: 'An address on each line' }).fill('/\n/about')
  await bench.getByRole('spinbutton', { name: /^At most/ }).fill('3')
  await bench.getByRole('button', { name: 'Look at them' }).click()
  await expect.poll(() => calls('panes.WalkSite')).toEqual([[{ from: 'https://shop.example/', by: 'list', list: ['/', '/about'], most: 3 }]])

  // It goes on while something else is shown.
  await say(page, 'walked', page1)
  await expect(bench.getByRole('status')).toContainText('Looked at 1 of at most 3.')
  await page.getByRole('group', { name: 'Check shows' }).getByRole('button', { name: 'Depth' }).click()
  await say(page, 'walked', { ...page1, address: 'https://shop.example/about', found: [checked(2)] })
  await page.getByRole('group', { name: 'Check shows' }).getByRole('button', { name: 'Many pages' }).click()
  await bench.getByRole('button', { name: 'Stop' }).click()
  await expect.poll(() => calls('panes.StopWalk').length).toBeGreaterThan(0)
  await say(page, 'walked', { ...page1, address: '', found: [], known: 0, done: true, why: 'stopped', left: 1 })
  finish(null)
  await expect(bench.getByRole('status')).toContainText('Stopped after 2 pages. 1 more is known.')

  const fault = bench.getByRole('list', { name: 'What needs a look on the site' }).getByRole('listitem').first()
  await expect(fault).toContainText('The picture says nothing to a screen reader.')
  await fault.getByText('2 pages').click()
  await expect(fault).toContainText('/about at 1200')
  await bench.getByRole('button', { name: 'Save a report' }).click()
  await expect.poll(() => calls('panes.SaveReport').at(0)?.[1]).toContain('- On 2 pages:')
  await fault.getByRole('button', { name: '/about' }).click()
  await expect.poll(() => calls('panes.Open')).toEqual([['https://shop.example/about']])
  await expect(page.getByRole('region', { name: 'Many pages' })).toHaveCount(0)
})
