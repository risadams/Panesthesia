import { say } from './backend'
import { expect, test } from './support'

const pane = { id: 1, width: 390, height: 300, touch: false, scheme: '', motion: '', agent: '' }
const types = [
  { ending: 'png', name: 'PNG picture', real: true },
  { ending: 'heic', name: 'HEIC picture', real: false },
]
const asked = { id: 7, kind: 'files', site: 'localhost:5173', message: '', value: '', again: false, panes: [1, 2], files: { types, wrong: 'txt', several: true, folder: false, drop: false } }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a page that asks for files is offered samples', async ({ page, open }) => {
  let fails = true
  const backend = await open({
    'panes.Panes': [pane],
    'panes.Show': null,
    'panes.Answer': () => {
      if (fails) throw new Error('making a sample: the disk is full')
      return null
    },
  })
  const given = () => backend.calls.filter(([name]) => name === 'panes.Answer').map(([, ...rest]) => rest)
  await say(page, 'questioned', asked)
  const dialog = page.getByRole('dialog', { name: 'localhost:5173 asks for files' })
  await expect(dialog).toContainText('never a file of yours')
  await expect(dialog.getByRole('radio')).toHaveCount(6)
  await expect(dialog.getByRole('radio', { name: 'One that is fine' })).toBeChecked()
  await dialog.getByRole('combobox', { name: 'Type' }).selectOption('heic')
  await expect(dialog).toContainText('Only the name of a .heic sample is right')
  await dialog.getByLabel('Megabytes').fill('35')
  await expect(dialog.getByRole('radio', { name: 'A large one' })).toBeChecked()
  await dialog.getByRole('button', { name: 'Give it' }).click()
  await expect(dialog.getByRole('alert')).toContainText('the disk is full')
  fails = false
  await dialog.getByRole('radio', { name: "One of a type it doesn't take" }).check()
  await dialog.getByRole('button', { name: 'Give it' }).click()
  await expect.poll(given).toEqual([
    [7, { ok: true, text: '', password: '', sample: { kind: 'large', ending: 'heic', size: 35 } }],
    [7, { ok: true, text: '', password: '', sample: { kind: 'wrong', ending: 'heic', size: 35 } }],
  ])

  await say(page, 'questioned', { ...asked, id: 8, files: { types: [types[0]], wrong: '', several: false, folder: false, drop: false } })
  const one = page.getByRole('dialog', { name: 'localhost:5173 asks for a file' })
  await expect(one.getByRole('radio')).toHaveCount(4)
  await expect(one.getByRole('combobox', { name: 'Type' })).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect.poll(() => given().at(-1)).toEqual([8, { ok: false, text: '', password: '' }])
})

test('a sample is dropped where the next press is', async ({ page, open }) => {
  const backend = await open({ 'panes.Panes': [pane], 'panes.Show': null, 'panes.Input': null, 'panes.Drop': null, 'panes.Point': { name: 'div', path: [], shapes: [] } })
  await say(page, 'went', { pane: 1, address: 'http://localhost:5173/', title: '', loading: false, back: false, forward: false })
  const begin = async () => {
    await page.keyboard.press('Control+k')
    await page.keyboard.type('drop sample')
    await page.keyboard.press('Enter')
  }
  const notice = page.getByText('Press where the sample file is to be dropped.')
  await begin()
  await expect(notice).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(notice).toBeHidden()
  await begin()
  await page.locator('main canvas').click({ position: { x: 20, y: 30 } })
  await expect(notice).toBeHidden()
  const drops = () => backend.calls.filter(([name]) => name === 'panes.Drop')
  await expect.poll(drops).toHaveLength(1)
  expect(drops()[0][1]).toBe(1)
  // The page hears nothing of that press, and nothing is picked by it.
  expect(backend.calls.filter(([name, , events]) => name === 'panes.Input' && JSON.stringify(events).includes('press'))).toEqual([])
  expect(backend.calls.filter(([name, , , , pick]) => name === 'panes.Point' && pick)).toEqual([])
  await expect(page.getByText('Nothing is picked')).toHaveCount(0)
})

test('a pane says what it did not download', async ({ page, open }) => {
  await open({ 'panes.Panes': [pane], 'panes.Show': null })
  await say(page, 'followed', { pane: 1, problem: 'download', name: 'report.txt' })
  await expect(page.getByText('Not downloaded: report.txt')).toBeVisible()
  await say(page, 'followed', { pane: 1, problem: 'picker', name: '' })
  await expect(page.getByText("Panes don't open or save files this way")).toBeVisible()
})
