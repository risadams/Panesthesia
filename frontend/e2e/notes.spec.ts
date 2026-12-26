import { say } from './backend'
import { expect, test } from './support'

const plain = { touch: false, scheme: '', motion: '', agent: '' }
const panes = [{ ...plain, id: 1, width: 390, height: 844 }, { ...plain, id: 2, width: 1280, height: 800 }]
const shape = (pane: number) => ({
  pane, problem: '', box: { x: 20, y: 40, width: 350, height: 72 }, margin: [0, 0, 0, 0], border: [0, 0, 0, 0], padding: [0, 0, 0, 0], scale: 1, styles: [{ name: 'display', value: 'block' }],
})
const shelf = { name: 'div.shelf', path: ['html', 'body'], shapes: [shape(1), shape(2)] }
const site = 'http://localhost:5173'
const note = (id: number, path: string, said: object[], done = false) => ({ id, site, path, name: 'div.shelf', in: ['html', 'body'], words: 'Bread', said, done, at: '2026-12-26T12:00:00Z' })
const place = (pane: number) => ({ pane, address: `${site}/shop?a=1`, title: 'Shop', back: false, forward: false, loading: false, crashed: false, turn: 1 })
const answers = {
  'panes.Panes': panes, 'panes.Show': null, 'panes.Input': null, 'panes.Places': [place(1), place(2)], 'panes.Point': shelf, 'panes.PickNoted': shelf, 'panes.Open': `${site}/about`,
  'panes.Notes': [note(1, '/shop', [{ by: '', text: 'Make this fit' }]), note(2, '/about', [{ by: '', text: 'Too long' }])],
  'panes.LeaveNote': null, 'panes.AddToNote': null, 'panes.RemoveNote': null,
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a note is left on what is picked, answered, and removed', async ({ page, open }) => {
  const backend = await open(answers)
  const last = (name: string) => backend.calls.filter(([one]) => one === name).at(-1)?.slice(1)
  await page.getByRole('button', { name: 'Build' }).click()
  await page.getByRole('button', { name: 'Notes', exact: true }).click()
  const notes = page.getByRole('region', { name: 'Notes' })
  const first = notes.getByRole('article', { name: 'Note 1' })
  await expect(first).toContainText('Make this fit')
  await expect(notes.getByRole('textbox', { name: 'On div.shelf' })).toBeHidden() // Nothing is picked.

  await first.getByRole('button', { name: 'Pick div.shelf, which note 1 is on' }).click()
  expect(last('panes.PickNoted')).toEqual([1, 1])
  await expect(page.locator('main .outline')).toHaveCount(2)

  const draft = notes.getByRole('textbox', { name: 'On div.shelf' })
  await draft.fill('Bigger, please')
  await notes.getByRole('button', { name: 'Leave the note' }).click()
  await expect(draft).toHaveValue('')
  expect(last('panes.LeaveNote')).toEqual([1, 'Bigger, please'])

  // An agent answers, and what it says is only ever text.
  await say(page, 'noted', [note(1, '/shop', [{ by: '', text: 'Make this fit' }, { by: 'Claude Code', text: 'It is <b>100%</b> now' }], true)])
  await expect(first).toContainText('Claude Code')
  await expect(first).toContainText('It is <b>100%</b> now')
  await expect(first).toContainText("The agent says that it's done.")
  await expect(notes.getByText('On other pages')).toBeHidden()
  await first.getByRole('textbox', { name: 'Add to note 1' }).fill('Not yet')
  await page.keyboard.press('Enter')
  await expect.poll(() => last('panes.AddToNote')).toEqual([1, 'Not yet'])
  await first.getByRole('button', { name: 'Remove note 1' }).click()
  await expect.poll(() => last('panes.RemoveNote')).toEqual([1])
})

test('a note on another page opens that page', async ({ page, open }) => {
  const backend = await open(answers)
  await page.getByRole('button', { name: 'Build' }).click()
  await page.getByRole('button', { name: 'Notes', exact: true }).click()
  const notes = page.getByRole('region', { name: 'Notes' })
  await notes.getByText('On other pages').click()
  await notes.getByRole('button', { name: 'Open /about, which note 2 is on' }).click()
  await expect.poll(() => backend.calls.filter(([name]) => name === 'panes.Open').at(-1)?.[1]).toBe(`${site}/about`)
})
