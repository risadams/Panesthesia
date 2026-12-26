import type { Page } from '@playwright/test'
import { expect, test } from './support'

const pane = (id: number, width: number) => ({ id, width, height: 800, touch: false, scheme: '', motion: '', agent: '' })
const kept = (id: string, at: number) => ({ id, at, address: `https://bakery.example/${id}`, sizes: [{ width: 400, height: 800 }], bytes: 20_000 })
const compared = { was: 5, now: 6, wasSize: { width: 400, height: 900 }, nowSize: { width: 400, height: 1000 }, boxes: [{ x: 80, y: 600, width: 40, height: 40 }, { x: 0, y: 900, width: 400, height: 100 }], more: false, part: 0.12, elsewhere: false }
const answers = {
  'panes.Panes': [pane(1, 400), pane(2, 1000)], 'panes.Places': [], 'panes.Show': null, 'panes.Input': null,
  'panes.Earliers': [kept('1', Date.now() - 1000)], 'panes.KeepEarlier': kept('2', Date.now()), 'panes.Compare': compared, 'panes.RemoveEarlier': null,
}

test.beforeEach(async ({ page }) => {
  const pictures = await page.evaluate(() =>
    ['#ff0000', '#0000ff'].map((colour, i) => {
      const canvas = document.createElement('canvas')
      canvas.width = 400
      canvas.height = 900 + i * 100
      const context = canvas.getContext('2d')
      if (context) context.fillStyle = colour
      context?.fillRect(0, 0, 400, 1000)
      return canvas.toDataURL('image/png').split(',')[1]
    }),
  )
  await page.route('**/frames?*', async (route) => {
    const at = ['?was=5', '?now=6'].findIndex((end) => route.request().url().endsWith(end))
    if (at >= 0) await route.fulfill({ contentType: 'image/png', body: Buffer.from(pictures[at], 'base64') })
  })
})

const show = async (page: Page) => {
  await page.getByRole('navigation', { name: 'Tools' }).getByRole('button', { name: 'Compare' }).click()
  await page.getByRole('button', { name: 'With how it was' }).click()
}

test('a page is kept, and compared with how it was', async ({ page, open, stopped }) => {
  const backend = await open(answers)
  await show(page)
  const list = page.getByRole('region', { name: 'What is kept' })
  await list.getByRole('button', { name: 'Keep how it is now' }).click()
  await expect(list.getByRole('listitem')).toHaveCount(2)
  const view = page.getByRole('region', { name: 'What differs' })
  const panes = view.getByRole('group', { name: 'Compare in' }).getByRole('button')
  await expect(panes.nth(1)).toBeDisabled() // It had another size then.
  await panes.first().click()
  await expect(view.getByRole('status')).toHaveText('2 parts differ, 12% of the page.')
  expect(backend.calls.find(([name]) => name === 'panes.Compare')).toEqual(['panes.Compare', '2', 1])
  await expect(view.locator('.mark')).toHaveCount(2)
  await expect(view.locator('.was')).toHaveCSS('clip-path', 'inset(0px 50% 0px 0px)')
  await view.getByRole('slider').fill('20')
  await expect(view.locator('.was')).toHaveCSS('clip-path', 'inset(0px 80% 0px 0px)')
  const colour = (canvas: HTMLCanvasElement) => [...(canvas.getContext('2d')?.getImageData(5, 5, 1, 1).data ?? [])]
  expect(await view.locator('.was canvas').evaluate(colour)).toEqual([255, 0, 0, 255])
  expect(await view.locator('canvas.now').evaluate(colour)).toEqual([0, 0, 255, 255])

  await view.getByRole('button', { name: 'Next' }).click()
  await view.getByRole('button', { name: 'Next' }).click()
  expect(await view.getByRole('region', { name: 'Both pictures' }).evaluate((region) => region.scrollTop)).toBeGreaterThan(300)
  await view.getByRole('checkbox', { name: 'Mark them' }).uncheck()
  await expect(view.locator('.mark')).toHaveCount(0)
  expect(stopped).toEqual([])
})

test('what is kept can be removed, one at a time or all at once', async ({ page, open }) => {
  const backend = await open({ ...answers, 'panes.Earliers': [kept('3', 2000), kept('2', 1000), kept('1', 0)] })
  await show(page)
  const list = page.getByRole('region', { name: 'What is kept' })
  await list.getByRole('button', { name: /^Remove what was kept/ }).first().click()
  await expect(list.getByRole('listitem')).toHaveCount(2)
  await list.getByRole('button', { name: 'Remove all of them' }).click()
  await expect(list).toContainText('The pictures stay on this computer until you remove them')
  expect(backend.calls.filter(([name]) => name === 'panes.RemoveEarlier').map(([, id]) => id)).toEqual(['3', ''])
})
