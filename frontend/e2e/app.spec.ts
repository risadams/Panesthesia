import { expect, test } from './support'

test('shows the version the backend reports', async ({ page, open, outside, stopped, errors }) => {
  const backend = await open({ 'about.Version': '9.8.7-test' })

  await expect(page.getByRole('heading', { name: 'Panesthesia' })).toBeVisible()
  await expect(page.getByText('Version 9.8.7-test')).toBeVisible()
<<<<<<< HEAD
  expect(backend.calls.map(([name]) => name).sort()).toEqual(['about.Version', 'agent.State', 'panes.Changes', 'panes.Console', 'panes.Fitting', 'panes.Focus', 'panes.Mark', 'panes.Options', 'panes.Panes', 'panes.Places', 'panes.Places', 'panes.Resume', 'panes.See', 'panes.Sets', 'panes.Unpick', 'panes.Watched', 'panes.Watched'])
||||||| 7118382
  expect(backend.calls.map(([name]) => name).sort()).toEqual(['about.Version', 'agent.State', 'panes.Changes', 'panes.Console', 'panes.Fitting', 'panes.Focus', 'panes.Mark', 'panes.Panes', 'panes.Places', 'panes.Places', 'panes.Resume', 'panes.See', 'panes.Sets', 'panes.Unpick', 'panes.Watched', 'panes.Watched'])
=======
  await expect.poll(() => backend.calls.map(([name]) => name).sort()).toEqual(['about.Version', 'agent.State', 'panes.Changes', 'panes.Console', 'panes.Fitting', 'panes.Focus', 'panes.Mark', 'panes.Panes', 'panes.Places', 'panes.Places', 'panes.Resume', 'panes.See', 'panes.Sets', 'panes.Unpick', 'panes.Watched', 'panes.Watched'])
>>>>>>> 109-remember

  // The page's own work asks for nothing beyond the app, and trips nothing in its policy.
  expect(outside).toEqual([])
  expect(stopped).toEqual([])
  expect(errors).toEqual([])
})

test("says so when the backend doesn't answer", async ({ page, open, errors }) => {
  await open({
    'about.Version': () => {
      throw new Error('the backend is down')
    },
  })

  await expect(page.getByRole('alert')).toHaveText("The backend didn't answer.")
  expect(errors).toEqual([])
})

for (const colorScheme of ['light', 'dark'] as const) {
  test(`can be read in a ${colorScheme} window`, async ({ page, open }) => {
    await page.emulateMedia({ colorScheme })
    await open()
    // The web view shows black wherever the page paints nothing, so the page has to paint.
    const [paper, ink] = await page.evaluate(() => {
      const style = getComputedStyle(document.documentElement)
      return [style.backgroundColor, style.color].map((colour) => (/[\d.]+/g[Symbol.match](colour) ?? []).map(Number))
    })
    expect(paper[3] ?? 1).toBe(1)
    const difference = Math.abs(paper[0] - ink[0])
    expect(difference).toBeGreaterThan(180)
  })
}
