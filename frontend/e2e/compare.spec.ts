import type { Page } from '@playwright/test'
import { say } from './backend'
import { expect, test } from './support'

const pane = (id: number, width: number) => ({ id, width, height: 800, touch: false, scheme: '', motion: '', agent: '' })
const answers = { 'panes.Panes': [pane(1, 400), pane(2, 1000)], 'panes.Places': [], 'panes.Show': null, 'panes.Input': null, 'panes.FollowScrolling': null }

test.beforeEach(async ({ page }) => {
  await page.route('**/frames?*', () => undefined)
})

const show = (page: Page) => page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Compare' }).click()
const over = (page: Page, id: number) => page.locator(`#pane-${id} .over`)
const drawing = (page: Page, colour: string) =>
  page.evaluate((colour) => {
    const canvas = document.createElement('canvas')
    canvas.width = 200
    canvas.height = 100
    const context = canvas.getContext('2d')
    if (context) context.fillStyle = colour
    context?.fillRect(0, 0, 200, 100)
    return canvas.toDataURL('image/png').split(',')[1]
  }, colour)

test('a design lies over the panes, goes along with the page, and is read by nobody else', async ({ page, open, stopped }) => {
  const backend = await open(answers)
  await show(page)
  await page.getByLabel('Choose a picture').setInputFiles({ name: 'home.png', mimeType: 'image/png', buffer: Buffer.from(await drawing(page, '#ffffff'), 'base64') })
  await expect(page.getByRole('region', { name: 'Design' })).toContainText('home.png 200 × 100')
  const [phone, desk] = [over(page, 1).locator('canvas'), over(page, 2).locator('canvas')]
  await expect(phone).toBeVisible()
  // It's as wide as each pane is.
  const widths = async () => [phone, desk].map((one) => one.evaluate((canvas) => canvas.getBoundingClientRect().width / (canvas.parentElement?.getBoundingClientRect().width ?? 0)))
  for (const width of await Promise.all(await widths())) expect(width).toBeCloseTo(1, 2)
  await expect(phone).toHaveCSS('opacity', '0.5')

  const top = () => phone.evaluate((canvas) => canvas.getBoundingClientRect().top - (canvas.parentElement?.getBoundingClientRect().top ?? 0))
  expect(await top()).toBeCloseTo(0, 0)
  await say(page, 'scrolled', { pane: 1, x: 0, y: 200, scale: 1 })
  await expect.poll(top).toBeLessThan(-20)

  await page.getByRole('combobox', { name: 'Over' }).selectOption('1')
  await page.getByRole('checkbox', { name: /Show only what differs/ }).check()
  await expect(phone).toHaveCSS('mix-blend-mode', 'difference')
  await expect(phone).toHaveCSS('opacity', '1')
  await expect(desk).toHaveCSS('mix-blend-mode', 'normal')
  await page.getByRole('spinbutton', { name: 'From the left' }).fill('40')
  await expect(phone).not.toHaveCSS('left', '0px')

  await page.getByRole('button', { name: 'Clear', exact: true }).click()
  await expect(phone).toHaveCount(0)
  await expect(desk).toBeVisible()
  await page.getByRole('button', { name: 'Stop showing: What Compare lays over' }).click()
  await expect(desk).toHaveCount(0)
  // The picture went nowhere: the window only asked to hear of scrolling, and stopped.
  const calls = backend.calls.filter(([name]) => name === 'panes.FollowScrolling').map(([, on]) => on)
  expect(calls).toEqual([true, false])
  expect(JSON.stringify(backend.calls)).not.toContain('home.png')
  expect(stopped).toEqual([])
})

test('what is the same as the design is black', async ({ page, open }) => {
  await open(answers)
  await show(page)
  // A pane is white until its first picture.
  await page.getByLabel('Choose a picture').setInputFiles({ name: 'home.png', mimeType: 'image/png', buffer: Buffer.from(await drawing(page, '#ffffff'), 'base64') })
  await page.getByRole('checkbox', { name: /Show only what differs/ }).check()
  const box = await over(page, 2).locator('canvas').boundingBox()
  if (!box) throw new Error('there is no design')
  const shot = (await page.screenshot({ clip: { x: box.x + 10, y: box.y + 5, width: 4, height: 4 } })).toString('base64')
  const colour = await page.evaluate(async (shot) => {
    const bytes = Uint8Array.from(atob(shot), (letter) => letter.charCodeAt(0))
    const picture = await createImageBitmap(new Blob([bytes], { type: 'image/png' }))
    const context = Object.assign(document.createElement('canvas'), { width: 4, height: 4 }).getContext('2d')
    context?.drawImage(picture, 0, 0)
    return [...(context?.getImageData(1, 1, 1, 1).data ?? [])]
  }, shot)
  for (const part of colour.slice(0, 3)) expect(part).toBeLessThan(12)
})

test('a file that is no picture is refused', async ({ page, open }) => {
  await open(answers)
  await show(page)
  await page.getByLabel('Choose a picture').setInputFiles({ name: 'a.png', mimeType: 'image/png', buffer: Buffer.from('words') })
  await expect(page.getByRole('alert')).toContainText("isn't a picture that can be read")
})

test('columns suit each pane, and guides go where they are put', async ({ page, open }) => {
  await open(answers)
  await page.keyboard.press('Control+k')
  await page.keyboard.type('grid of columns')
  await page.keyboard.press('Enter')
  await expect(over(page, 1).locator('.column')).toHaveCount(4)
  await expect(over(page, 2).locator('.column')).toHaveCount(12)
  await page.getByRole('spinbutton', { name: 'Columns' }).fill('6')
  await expect(over(page, 1).locator('.column')).toHaveCount(6)

  await page.getByRole('button', { name: 'Down the page' }).click()
  await page.getByRole('region', { name: 'Guides' }).getByRole('spinbutton', { name: 'From the left' }).fill('100')
  const at = await over(page, 1)
    .locator('.guide')
    .evaluate((guide) => (guide.getBoundingClientRect().left - (guide.parentElement?.getBoundingClientRect().left ?? 0)) / (guide.parentElement?.getBoundingClientRect().width ?? 1))
  expect(at).toBeCloseTo(0.25, 1)
  await page.getByRole('button', { name: 'Remove the guide at 100 from the left' }).click()
  await expect(page.locator('.guide')).toHaveCount(0)
})
