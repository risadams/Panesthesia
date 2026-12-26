import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const pane = (id: number, width: number) => ({ id, width, height: 800, touch: false, scheme: '', motion: '', agent: '' })
const place = { pane: 1, address: 'https://bakery.example/', loading: false, back: false, forward: false, crashed: false }
const answers = {
  'panes.Panes': [pane(1, 400), pane(2, 1000)], 'panes.Places': [place], 'panes.Show': null, 'panes.Input': null, 'panes.Head': { address: place.address, title: 'Bakery', lang: 'en', canonical: '', metas: [], picture: '', rest: '' },
  'panes.Record': null, 'panes.StopRecording': null, 'panes.SaveRecording': true, 'panes.DropRecording': null,
}

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined)
})

const strip = (page: Page) => page.getByRole('contentinfo')
const begin = async (page: Page, name: string) => {
  await page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Share' }).click()
  await page.getByRole('group', { name: 'Share shows' }).getByRole('button', { name: 'Pictures' }).click()
  await page.getByRole('group', { name: 'Record', exact: true }).getByRole('button', { name }).click()
}

const film = (page: Page) => page.getByRole('group', { name: 'Recording' })

test('a recording shows its time above the panes, and Stop ends it', async ({ page, open }) => {
  const backend = await open(answers)
  await begin(page, 'Every pane')
  await expect(film(page)).toContainText(/Recording\s*0:0\d/)
  await expect(film(page)).toContainText('0:02')
  await expect(page.getByRole('group', { name: 'Record', exact: true }).getByRole('button').first()).toBeDisabled()
  await film(page).getByRole('button', { name: 'Stop recording' }).click()
  await expect(strip(page)).toContainText('Saved the recording')
  await expect(film(page)).toHaveCount(0)
  expect(backend.calls.map(([name]) => name).filter((name) => name.endsWith('Recording') || name === 'panes.Record')).toEqual(['panes.Record', 'panes.StopRecording', 'panes.SaveRecording'])
})

test('a recording that is saved nowhere waits for a word', async ({ page, open }) => {
  let wanted = false
  const backend = await open({ ...answers, 'panes.SaveRecording': () => wanted })
  await begin(page, '400')
  await expect(film(page).getByRole('button', { name: 'Stop recording' })).toBeVisible()
  await say(page, 'ended', true) // It ends by itself after ten minutes.
  const save = film(page).getByRole('button', { name: 'Save the recording' })
  await expect(save).toBeEnabled()
  wanted = true
  await save.click()
  await expect(strip(page)).toContainText('Saved the recording')

  wanted = false
  await page.getByRole('group', { name: 'Record', exact: true }).getByRole('button', { name: '400' }).click()
  await film(page).getByRole('button', { name: 'Stop recording' }).click()
  await film(page).getByRole('button', { name: 'Throw it away' }).click()
  await expect(save).toHaveCount(0)
  expect(backend.calls.filter(([name]) => name === 'panes.DropRecording')).toHaveLength(1)
})
