import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 400, height: 600 }, { ...plain, id: 2, width: 1200, height: 800 }]
const flash = { layer: 7, name: 'div.sale', text: 'Sale', box: { x: 0, y: 40, width: 400, height: 300 }, often: 5, red: false, bad: true }

test('a pane is watched for what flashes, and it says what it is not sure of', async ({ page, open }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
  let answer: (found: unknown) => void = () => undefined
  const backend = await open({
    'panes.Panes': panes, 'panes.Show': null, 'panes.Check': [],
    'panes.Flashes': () => new Promise((done) => (answer = done)),
    'panes.PointLayer': { problem: 'missing', name: '', path: [], shapes: [] },
  })
  await say(page, 'went', { pane: 1, address: 'https://shop.example/', loading: false, back: false, forward: false, crashed: false, turn: 1 })
  await page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Check' }).click()
  await page.getByRole('group', { name: 'Check shows' }).getByRole('button', { name: 'Flashing' }).click()
  const bench = page.getByRole('region', { name: 'Flashing' })
  await bench.getByRole('button', { name: 'Watch for 5 seconds' }).click()
  await expect(bench.getByRole('status')).toContainText('Watching the pane at 400')
  await expect(bench.getByRole('button', { name: /^Watch/ })).toBeDisabled()

  answer({ problem: '', seconds: 5, rate: 40, flashes: [flash, { ...flash, layer: 0, name: '', text: '', bad: false, often: 2 }] })
  await expect(bench.getByRole('status')).toContainText('Something flashes too often.')
  await expect(bench).toContainText('it can miss what flashes more than 20 times')
  await bench.getByRole('button', { name: /^Too often div\.sale/ }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.PointLayer').map(([, ...given]) => given)).toEqual([[1, 7, true]])

  await bench.getByRole('button', { name: 'Watch again' }).click()
  await expect(bench.getByRole('status')).toContainText('Watching')
  answer({ problem: 'unseen', seconds: 0, rate: 0, flashes: [] })
  await expect(bench.getByRole('status')).toContainText('Bring it into sight')
})
