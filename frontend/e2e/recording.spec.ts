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
  await page.getByRole('group', { name: 'Record' }).getByRole('button', { name }).click()
}

test('the strip says that the panes are recorded, and a press ends it', async ({ page, open }) => {
  const backend = await open(answers)
  await begin(page, 'Every pane')
  const stop = strip(page).getByRole('button', { name: /^Recording, 0:0\d\. Stop$/ })
  await expect(stop).toBeVisible()
  await expect(strip(page).getByRole('button', { name: 'Recording, 0:02. Stop' })).toBeVisible()
  await expect(page.getByRole('group', { name: 'Record' }).getByRole('button').first()).toBeDisabled()
  await stop.click()
  await expect(strip(page)).toContainText('Saved the recording')
  await expect(stop).toHaveCount(0)
  expect(backend.calls.map(([name]) => name).filter((name) => name.endsWith('Recording') || name === 'panes.Record')).toEqual(['panes.Record', 'panes.StopRecording', 'panes.SaveRecording'])
})

test('a recording that is saved nowhere waits for a word', async ({ page, open }) => {
  let wanted = false
  const backend = await open({ ...answers, 'panes.SaveRecording': () => wanted })
  await begin(page, '400')
  await expect(strip(page).getByRole('button', { name: /^Recording/ })).toBeVisible()
  await say(page, 'ended', true) // It ends by itself after ten minutes.
  const save = strip(page).getByRole('button', { name: 'Save the recording' })
  await expect(save).toBeEnabled()
  wanted = true
  await save.click()
  await expect(strip(page)).toContainText('Saved the recording')

  wanted = false
  await page.getByRole('group', { name: 'Record' }).getByRole('button', { name: '400' }).click()
  await strip(page).getByRole('button', { name: /^Recording/ }).click()
  await strip(page).getByRole('button', { name: 'Throw it away' }).click()
  await expect(save).toHaveCount(0)
  expect(backend.calls.filter(([name]) => name === 'panes.DropRecording')).toHaveLength(1)
})
