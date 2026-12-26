import { say } from './backend'
import { expect, test } from './support'

const pane = { id: 1, width: 390, height: 300, touch: false, scheme: '', motion: '', agent: '' }
const answers = { 'panes.Panes': [pane], 'panes.Show': null, 'panes.Input': null, 'panes.Answer': null }
const asked = { id: 7, kind: 'confirm', site: 'localhost:5173', message: 'Delete it?\nReally?', value: '', again: false, panes: [1, 2, 3] }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('a question is asked once, and says who asks and for how many panes', async ({ page, open }) => {
  const backend = await open(answers)
  const given = () => backend.calls.filter(([name]) => name === 'panes.Answer').map(([, ...rest]) => rest)
  await page.getByLabel('Typing for the 390 by 300 pane').focus()
  await say(page, 'questioned', asked)
  const dialog = page.getByRole('dialog', { name: 'localhost:5173 asks' })
  await expect(dialog).toContainText('Delete it?')
  await expect(dialog).toContainText('Asked in 3 panes')
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await expect.poll(given).toEqual([[7, { ok: false, text: '', password: '' }]])
  await say(page, 'questioned', { ...asked, id: 0, kind: '' })
  await expect(dialog).toBeHidden()
  await expect(page.getByLabel('Typing for the 390 by 300 pane')).toBeFocused()

  await say(page, 'questioned', { ...asked, id: 8 })
  await page.keyboard.press('Enter')
  await expect.poll(() => given().at(-1)).toEqual([8, { ok: true, text: '', password: '' }])
  await say(page, 'questioned', { ...asked, id: 9 })
  await page.keyboard.press('Escape')
  await expect.poll(() => given().at(-1)).toEqual([9, { ok: false, text: '', password: '' }])
})

test('a prompt begins with the value the page gives', async ({ page, open }) => {
  const backend = await open(answers)
  await say(page, 'questioned', { ...asked, kind: 'prompt', message: 'Your name?', value: 'Ann' })
  const field = page.getByLabel('Answer')
  await expect(field).toHaveValue('Ann')
  await expect(field).toBeFocused()
  await field.fill('Bea')
  await page.keyboard.press('Enter')
  await expect.poll(() => backend.calls.findLast(([name]) => name === 'panes.Answer')).toEqual(['panes.Answer', 7, { ok: true, text: 'Bea', password: '' }])
})

test('signing in says when the last try was wrong, and keeps no password', async ({ page, open }) => {
  const backend = await open(answers)
  const signIn = { ...asked, kind: 'sign-in', message: 'The staging site' }
  await say(page, 'questioned', signIn)
  const dialog = page.getByRole('dialog', { name: 'Sign in to localhost:5173' })
  await expect(dialog.getByRole('alert')).toBeHidden()
  await dialog.getByLabel('Name').fill('reader')
  await dialog.getByLabel('Password').fill('wrong')
  await dialog.getByRole('button', { name: 'Sign in' }).click()
  await expect.poll(() => backend.calls.findLast(([name]) => name === 'panes.Answer')).toEqual(['panes.Answer', 7, { ok: true, text: 'reader', password: 'wrong' }])
  await say(page, 'questioned', { ...signIn, id: 8, again: true })
  await expect(dialog.getByRole('alert')).toHaveText("That name or password wasn't right.")
  await expect(dialog.getByLabel('Password')).toHaveValue('')
})

test('an alert has one answer, whichever way it is closed', async ({ page, open }) => {
  const backend = await open(answers)
  await say(page, 'questioned', { ...asked, kind: 'alert', message: 'Saved' })
  await expect(page.getByRole('dialog', { name: 'localhost:5173 says' }).getByRole('button')).toHaveText(['OK'])
  await page.keyboard.press('Escape')
  await expect.poll(() => backend.calls.findLast(([name]) => name === 'panes.Answer')).toEqual(['panes.Answer', 7, { ok: true, text: '', password: '' }])
})

test('a certificate that nobody trusts is asked about, and Enter alone trusts nothing', async ({ page, open }) => {
  const backend = await open(answers)
  const given = () => backend.calls.filter(([name]) => name === 'panes.Answer').map(([, ...rest]) => rest)
  const doubted = { ...asked, kind: 'certificate', site: 'localhost:8443', message: 'ERR_CERT_AUTHORITY_INVALID' }
  await say(page, 'questioned', doubted)
  const dialog = page.getByRole('dialog', { name: 'Trust localhost:8443?' })
  await expect(dialog).toContainText('as is usual for one that was made for testing')
  // Neither answer stands out.
  const looks = (name: string) => dialog.getByRole('button', { name }).evaluate((button) => getComputedStyle(button).backgroundColor)
  expect(await looks('Trust it')).toBe(await looks("Don't"))
  await page.keyboard.press('Enter')
  await expect.poll(given).toEqual([[7, { ok: false, text: '', password: '' }]])
  await say(page, 'questioned', { ...doubted, id: 8, message: 'ERR_CERT_WEAK_KEY' })
  await expect(dialog).toContainText('Something is wrong with its certificate (ERR_CERT_WEAK_KEY).')
  await dialog.getByRole('button', { name: 'Trust it' }).click()
  await expect.poll(() => given().at(-1)).toEqual([8, { ok: true, text: '', password: '' }])
})
