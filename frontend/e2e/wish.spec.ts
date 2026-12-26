import { say } from './backend'
import { expect, test } from './support'

const pane = { id: 1, width: 390, height: 844, touch: false, scheme: '', motion: '', agent: '' }
const none = { id: 0, address: '', ask: false }
const answers = { 'panes.Panes': [pane], 'panes.Show': null, 'panes.Input': null }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined) // Left waiting, as Go leaves it.
})

test('what the command line asked for opens at the start, and later', async ({ page, open }) => {
  let wish = { id: 1, address: 'localhost:5173', ask: false }
  const backend = await open({
    ...answers,
    'panes.Wished': () => wish,
    'panes.Grant': () => {
      const { address } = wish
      wish = none
      return `http://${address}/`
    },
  })
  const field = page.getByLabel('Address', { exact: true })
  await expect(field).toHaveValue('http://localhost:5173/')
  wish = { id: 2, address: 'localhost:4000', ask: false }
  await say(page, 'wished', true)
  await expect(field).toHaveValue('http://localhost:4000/')
  expect(backend.calls.filter(([name]) => name === 'panes.Grant')).toEqual([['panes.Grant', 1, true], ['panes.Grant', 2, true]])
})

test('a link to another site opens only if it may', async ({ page, open }) => {
  let wish = { id: 1, address: 'https://shop.example/menu', ask: true }
  const backend = await open({
    ...answers,
    'panes.Wished': () => wish,
    'panes.Grant': (_: number, yes: boolean) => {
      const { address } = wish
      wish = none
      return yes ? address : ''
    },
  })
  const asked = page.getByRole('alert').filter({ hasText: 'A link wants to open shop.example' })
  await expect(asked).toContainText('https://shop.example/menu')
  await asked.getByRole('button', { name: "Don't open it" }).click()
  await expect(asked).toHaveCount(0)
  await expect(page.getByLabel('Address', { exact: true })).toHaveValue('')

  wish = { id: 2, address: 'https://other.example/', ask: true }
  await say(page, 'wished', true)
  const again = page.getByRole('alert').filter({ hasText: 'other.example' })
  await expect(again.getByRole('button', { name: 'Open it', exact: true })).toBeDisabled() // For a moment.
  await again.getByRole('button', { name: 'Open it', exact: true }).click()
  await expect(page.getByLabel('Address', { exact: true })).toHaveValue('https://other.example/')
  expect(backend.calls.filter(([name]) => name === 'panes.Grant')).toEqual([['panes.Grant', 1, false], ['panes.Grant', 2, true]])
})

test('a link that says nothing says so', async ({ page, open }) => {
  await open({
    ...answers,
    'panes.Wished': { id: 1, address: '', ask: false },
    'panes.Grant': () => {
      throw new Error("that link doesn't say which page to open")
    },
  })
  await expect(page.getByRole('alert')).toContainText("that link doesn't say which page to open")
})
