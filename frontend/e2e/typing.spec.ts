import type { Page } from '@playwright/test'
import type { Backend } from './backend'
import { expect, test } from './support'

type Sent = Record<string, unknown>

const answers = {
  'panes.Panes': [
    { id: 1, width: 400, height: 300 },
    { id: 2, width: 400, height: 500 },
  ],
  'panes.Show': null,
  'panes.Input': null,
}

/** What was sent to a pane, but for the pointer. */
function keys(backend: Backend, pane = 1): Sent[] {
  return backend.calls
    .filter(([name, id]) => name === 'panes.Input' && id === pane)
    .flatMap(([, , batch]) => batch as Sent[])
    .filter(({ kind }) => !['move', 'press', 'release', 'wheel'].includes(kind as string))
}

const downs = (backend: Backend) => keys(backend).filter(({ kind }) => kind === 'keydown')

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

const pane = (page: Page) => page.getByLabel('The page at 400 by 300')
const field = (page: Page) => page.getByLabel('Typing for the 400 by 300 pane')

test('sends what is typed to the pane that was pressed', async ({ page, open }) => {
  const backend = await open(answers)
  await pane(page).click()
  await expect(field(page)).toBeFocused()
  await page.keyboard.press('Shift+H')
  await page.keyboard.press('i')
  await page.keyboard.press('Enter')
  await page.keyboard.press('Tab')

  await expect.poll(() => downs(backend).length).toBe(5)
  expect(downs(backend)).toMatchObject([
    { key: 'Shift', keys: 8 },
    { key: 'H', code: 'KeyH', keyCode: 72, keys: 8, text: 'H' },
    { key: 'i', keys: 0, text: 'i' },
    { key: 'Enter', text: '\r' },
    { key: 'Tab', keyCode: 9 },
  ])
  // Tab goes to the page, so the typing stays where it was, and so does nothing in the field.
  await expect(field(page)).toBeFocused()
  await expect(field(page)).toHaveValue('')
  expect(keys(backend).filter(({ kind }) => kind === 'keyup')).toHaveLength(5)
  expect(keys(backend, 2)).toEqual([])
})

test('a shortcut types nothing', async ({ page, open }) => {
  const backend = await open(answers)
  await pane(page).click()
  await page.keyboard.press('Control+a')
  await expect.poll(() => downs(backend).length).toBe(2)
  expect(downs(backend)[1]).toMatchObject({ key: 'a', keys: 2 })
  expect(downs(backend)[1]).not.toHaveProperty('text')
})

test('lets go of the keys held when the typing moves elsewhere', async ({ page, open }) => {
  const backend = await open(answers)
  await pane(page).click()
  await page.keyboard.down('Alt')
  await page.getByLabel('Address').focus()
  await expect.poll(() => keys(backend).map(({ kind, key }) => [kind, key])).toEqual([
    ['keydown', 'Alt'],
    ['keyup', 'Alt'],
  ])
})

test('hands over what is pasted', async ({ page, open }) => {
  const backend = await open(answers)
  await pane(page).click()
  await field(page).evaluate((element) => {
    const clipboardData = new DataTransfer()
    clipboardData.setData('text/plain', 'one\ntwo')
    // WebKit ignores the clipboard given to the constructor.
    const event = new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true })
    if (!event.clipboardData?.getData('text/plain')) Object.defineProperty(event, 'clipboardData', { value: clipboardData })
    element.dispatchEvent(event)
  })
  await expect.poll(() => keys(backend)).toEqual([{ kind: 'paste', text: 'one\ntwo' }])
})

test('hands over text that comes without keys', async ({ page, open }) => {
  const backend = await open(answers)
  await pane(page).click()
  await page.keyboard.insertText('🙂')
  await expect.poll(() => keys(backend)).toEqual([{ kind: 'text', text: '🙂' }])
  await expect(field(page)).toHaveValue('')
})

test('passes on a word as an input method composes it', async ({ page, open, browserName }) => {
  test.skip(browserName !== 'chromium', 'only Chromium lets a test compose')
  const backend = await open(answers)
  await pane(page).click()
  const session = await page.context().newCDPSession(page)
  const compose = (text: string) => session.send('Input.imeSetComposition', { text, selectionStart: text.length, selectionEnd: text.length })
  await compose('に')
  await compose('にほ')
  await session.send('Input.insertText', { text: '日本' })
  await compose('ご')
  await compose('')

  await expect.poll(() => keys(backend).at(-1)).toEqual({ kind: 'compose', text: '' })
  const sent = keys(backend).map(({ kind, text }) => `${String(kind)} ${String(text)}`)
  expect(sent.filter((event, i) => event !== sent[i - 1])).toEqual(['compose に', 'compose にほ', 'compose 日本', 'text 日本', 'compose ご', 'compose '])
  await expect(field(page)).toHaveValue('')
})

test('F6 moves between the address and the panes', async ({ page, open }) => {
  const backend = await open(answers)
  const second = page.getByLabel('Typing for the 400 by 500 pane')
  await expect(second).toBeAttached()
  await page.getByLabel('Address').focus()
  await page.keyboard.press('F6')
  await expect(field(page)).toBeFocused()
  await page.keyboard.press('F6')
  await expect(second).toBeFocused()
  await page.keyboard.press('F6')
  await expect(page.getByLabel('Address')).toBeFocused()
  await page.keyboard.press('Shift+F6')
  await expect(second).toBeFocused()
  expect(keys(backend).filter(({ key }) => key === 'F6')).toEqual([])
})
