// The complete app: the page, the Go behind it and the browser that draws the panes, with nothing
// stood in for. Only the window is missing. Wails can serve the page to a browser instead, and
// this builds the app that way.
import { expect, test } from '@playwright/test'
import { execFileSync, spawn } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const REPO = fileURLToPath(new URL('../../..', import.meta.url))

/** Serves something on a port that was free, and returns it. */
async function serve(server = createServer()) {
  await new Promise<void>((ready) => server.listen(0, '127.0.0.1', ready))
  return (server.address() as AddressInfo).port
}

test('a page opens in six panes, moves together, and an agent tries CSS in it', async ({ page }, info) => {
  const pressed: string[] = []
  const site = createServer((request, response) => {
    if (request.method === 'POST') pressed.push(request.url ?? '')
    response.setHeader('Content-Type', 'text/html')
    response.end(`<!doctype html><title>Bakery</title><meta name="viewport" content="width=device-width">
      <style>body { margin: 0 } button { width: 200px; height: 100px } .shelf { width: 700px }</style>
      <button>Buy</button><p class="shelf">Bread</p>
      <script>const page = Math.random(); document.querySelector('button').onclick = () => fetch('/' + page, { method: 'POST' })</script>`)
  })
  const address = `127.0.0.1:${await serve(site)}`

  const free = createServer()
  const port = await serve(free)
  await new Promise((closed) => free.close(closed))
  const program = info.outputPath(process.platform === 'win32' ? 'panesthesia.exe' : 'panesthesia')
  execFileSync('go', ['build', '-tags', 'server', '-o', program, '.'], { cwd: REPO, stdio: 'inherit' })
  // Everything it keeps goes with the test, and never near the profile of an app that is installed.
  const data = info.outputPath('data')
  const launch = () => {
    const app = spawn(program, {
      env: { ...process.env, LOCALAPPDATA: data, XDG_DATA_HOME: data, HOME: data, WAILS_SERVER_HOST: '127.0.0.1', WAILS_SERVER_PORT: String(port) },
      cwd: join(REPO, 'build'),
    })
    const over = new Promise((exited) => app.once('exit', exited))
    return () => {
      app.kill()
      return over
    }
  }
  const look = () => expect(async () => void (await page.goto(`http://127.0.0.1:${port}/`))).toPass()
  let quit = launch()
  try {
    await look()
    await expect(page.getByRole('figure')).toHaveCount(6)

    const field = page.getByLabel('Address')
    await field.fill(address)
    await field.press('Enter')
    await expect(field).toHaveValue(`http://${address}/`)

    // One press, and every pane has it.
    const pane = page.getByLabel('The page at 1024 by 768')
    await expect(async () => {
      await pane.click({ position: { x: 20, y: 10 } })
      await expect.poll(() => new Set(pressed).size, { timeout: 2000 }).toBe(6)
    }).toPass()

    // The browser's own tools are drawn as large as they are, which only a picture of them can be.
    await page.getByRole('button', { name: /^Debug/ }).click()
    await page.getByRole('button', { name: 'DevTools', exact: true }).click()
    const tools = page.getByLabel(/^DevTools for the/)
    await expect.poll(() => tools.evaluate((canvas: HTMLCanvasElement) => canvas.width === canvas.clientWidth)).toBe(true)

    // Every pane's console is one, and a script is run in all of them.
    await page.getByRole('button', { name: 'Console', exact: true }).click()
    await page.getByLabel('Script').fill('console.warn(document.title), innerWidth > 700')
    await page.keyboard.press('Enter')
    const said = page.getByRole('log')
    await expect(said.locator('.warning')).toContainText('Bakery')
    await expect(said.locator('.warning .by')).toHaveCount(0) // Every pane said it.
    await expect(said.locator('.line.answer')).toHaveText(/false 390 430 true 768 1024 1280 1920/)

    // An object is opened in all of them, and a name that could come next is taken.
    await page.getByLabel('Script').fill('({ kind: "bread", shelf: { wide: innerWidth } })')
    await page.keyboard.press('Enter')
    await said.locator('.line.answer').last().getByRole('button', { name: /^Open/ }).click()
    await expect(said.locator('.row.differs')).toContainText('shelf')
    await said.getByRole('button', { name: 'Open shelf', exact: true }).click()
    await expect(said.locator('.row.differs').last()).toHaveText('wide: differs 700 390 430 768 768 1024 1024 1280 1280 1920 1920')
    await page.getByLabel('Script').pressSequentially('document.tit')
    await expect(page.getByRole('listbox', { name: 'What could come next' }).getByRole('option').first()).toHaveText('title "Bakery"')
    await page.keyboard.press('Tab')
    await expect(page.getByLabel('Script')).toHaveValue('document.title')
    await expect(page.locator('.ahead')).toHaveText('Comes to "Bakery"')
    await page.getByLabel('Script').fill('')

    // An element that is picked in one pane is found in all of them.
    await page.getByRole('button', { name: 'Build' }).click()
    await pane.click({ position: { x: 20, y: 10 } })
    const inspector = page.getByRole('region', { name: 'Element', exact: true })
    await expect(inspector.getByRole('heading', { name: 'button' })).toBeVisible()
    await expect(inspector.getByRole('cell', { name: '200 × 100' })).toHaveCount(6)
    // It is the one in the tree as well, and another is picked there.
    const turn = (name: string) => page.getByRole('group', { name: 'Build shows' }).getByRole('button', { name }).click()
    await turn('Layers')
    const tree = page.getByRole('tree')
    await expect(tree.getByRole('treeitem', { selected: true })).toHaveText(/button\s*Buy/)
    await tree.getByRole('treeitem', { name: 'Bread' }).click()
    await turn('Element')
    await expect(inspector.getByRole('heading', { name: 'p.shelf' })).toBeVisible()
    await turn('Layers')
    await tree.getByRole('treeitem', { name: 'Buy' }).click()

    // Its CSS is changed in all of them, and put back.
    await turn('Element')
    const rule = inspector.getByRole('group', { name: 'button' })
    await rule.getByRole('button', { name: 'height: 100px;' }).click()
    await inspector.getByLabel('Line', { exact: true }).fill('height: 120px')
    await page.keyboard.press('Enter')
    await expect(inspector.getByRole('cell', { name: '200 × 120' })).toHaveCount(6)
    await expect(rule.getByText('height: 120px;')).toBeVisible()
    await turn('Changes')
    await page.getByRole('button', { name: 'Undo the change to button' }).click()
    await turn('Element')
    await expect(inspector.getByRole('cell', { name: '200 × 100' })).toHaveCount(6)
    await inspector.getByRole('button', { name: 'Close' }).click()

    // What the pages fetched is one list too: the page itself, and what each sent when it was pressed.
    await page.getByRole('button', { name: /^Debug/ }).click()
    await page.getByRole('button', { name: 'Network', exact: true }).click()
    const asked = page.getByRole('region', { name: 'Requests' }).getByRole('row')
    await expect(asked.filter({ hasText: 'Document' })).toHaveText(/200.*Every pane/)
    await expect(asked.filter({ hasText: 'POST' }).first()).toBeVisible()
    await page.getByRole('button', { name: 'Speed', exact: true }).click()
    // The browser stops looking for the largest item once a page is pressed, so this takes a fresh one.
    await page.getByRole('button', { name: 'Reload' }).click()
    await expect(page.getByRole('region', { name: 'How fast the page was' }).getByRole('row').filter({ hasText: 'Largest item' }).getByRole('cell')).toHaveText(Array(6).fill(/^[\d.]+ m?s\s+p\.shelf$/))

    // Nothing is stored by this one.
    await page.getByRole('button', { name: 'Stored', exact: true }).click()
    await expect(page.getByText('There are no cookies')).toBeVisible()

    // An agent connects with what the window shows, as one written in Node does.
    await page.getByRole('button', { name: 'Agent', exact: true }).click()
    await page.getByRole('button', { name: 'Let an agent connect' }).click()
    const command = await page.getByText('claude mcp add').textContent()
    const [, at, token] = /(http:\S+) --header "Authorization: Bearer ([\w-]+)"/.exec(command ?? '') ?? []
    const use = async (name: string, given: object) => {
      const answer = await fetch(at, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json, text/event-stream', Authorization: `Bearer ${token}` },
        body: JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'tools/call', params: { name, arguments: given } }),
      })
      return answer.text()
    }
    expect(await use('read', { panes: [1] })).toContain('scrolls sideways')
    expect(await use('restyle', { css: '.shelf { width: auto }', why: 'The shelf fits' })).toContain('.shelf finds 1')
    expect(await use('read', { panes: [1] })).not.toContain('scrolls sideways')
    await page.getByRole('button', { name: /^Undo change/ }).click()
    await expect(page.getByRole('region', { name: 'Agent' })).toContainText('Undone')
    expect(await use('read', { panes: [1] })).toContain('scrolls sideways')
    await page.getByRole('button', { name: 'Stop the agent' }).click()
    await expect(page.getByRole('button', { name: 'Let an agent connect' })).toBeVisible()
    await expect(use('panes', {})).rejects.toThrow()

    // One pane alone, which is as wide as the canvas. Then another of any size, and one fewer.
    await page.getByLabel('Focus on the 1024 by 768 pane').click()
    await expect(page.getByRole('figure')).toHaveCount(1)
    await expect(page.getByText('1 awake, 5 asleep')).toBeVisible()
    await page.getByRole('button', { name: 'Show all 6 panes' }).click()
    await page.getByRole('button', { name: 'Add a pane' }).click()
    await page.getByRole('button', { name: /^Desktop/ }).click()
    await page.keyboard.press('Escape')
    await page.getByLabel('Remove the 1024 by 768 pane').click()
    await expect(page.getByRole('figure')).toHaveCount(6)
    const added = page.getByLabel('The page at 1440 by 900')
    pressed.length = 0
    await expect(async () => {
      await added.click({ position: { x: 20, y: 10 } })
      await expect.poll(() => new Set(pressed).size, { timeout: 2000 }).toBe(6)
    }).toPass()

    // The next launch has the same panes, with the page open in them. They are written down a moment
    // after they change, and this quits without a warning.
    const kept = [data, join(data, 'Library', 'Application Support')].map((folder) => join(folder, 'com.risadams.panesthesia', 'panes.json'))
    await expect.poll(() => kept.filter((file) => existsSync(file)).map((file) => readFileSync(file, 'utf8').match(/(?<="width": )\d+/g))).toEqual([['390', '430', '768', '1280', '1920', '1440']])
    await page.goto('about:blank')
    await quit()
    quit = launch()
    await look()
    await expect(page.getByRole('figure')).toHaveCount(6)
    await expect(added).toBeVisible()
    await expect(page.getByLabel('The page at 1024 by 768')).toHaveCount(0)
    await expect(field).toHaveValue(`http://${address}/`)
    pressed.length = 0
    await expect(async () => {
      await added.click({ position: { x: 20, y: 10 } })
      await expect.poll(() => new Set(pressed).size, { timeout: 2000 }).toBe(6)
    }).toPass()
  } finally {
    await page.close()
    await quit()
    site.close()
    site.closeAllConnections()
  }
})
