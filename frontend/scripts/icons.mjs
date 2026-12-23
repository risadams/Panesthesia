// Draws Panesthesia's icons from the pictures in build/icons, through the browser the browser tests
// use: npm run icons. Every icon is committed, and the build only uses them.
//
//   build/appicon.png           1024, the tile edge to edge (Linux, and the window's icon)
//   build/windows/icon.ico      16 to 256: the small drawing up to 64, the large one above
//   build/darwin/icons.icns     16 to 1024 on macOS's icon grid, with the Dock's shadow
//   build/social-preview.png    1280 by 640, for the repository's settings on GitHub
import { Buffer } from 'node:buffer'
import { readFile, writeFile } from 'node:fs/promises'
import process from 'node:process'
import { chromium } from '@playwright/test'

const build = new URL('../../build/', import.meta.url)
const picture = (name) => readFile(new URL(`icons/${name}.svg`, build), 'utf8')

// Edge on Windows, where it is always there. Playwright's own browser elsewhere.
const browser = await chromium.launch({
  channel: process.env.PLAYWRIGHT_CHANNEL ?? (process.platform === 'win32' ? 'msedge' : undefined),
})
const page = await browser.newPage()

async function draw(svg, px) {
  await page.setViewportSize({ width: px, height: px })
  const sized = svg.replace('<svg ', `<svg width="${px}" height="${px}" `)
  await page.setContent(`<style>html,body{margin:0;background:transparent}svg{display:block}</style>${sized}`)
  return page.screenshot({ omitBackground: true, clip: { x: 0, y: 0, width: px, height: px } })
}

const [tile, small, mac] = await Promise.all(['tile', 'tile-small', 'mac'].map(picture))

// An .ico is a list of pictures, each here a PNG. A size of 0 means 256.
async function ico(sizes) {
  const pngs = []
  for (const px of sizes) pngs.push(await draw(px <= 64 ? small : tile, px))
  const head = Buffer.alloc(6 + 16 * sizes.length)
  head.writeUInt16LE(1, 2)
  head.writeUInt16LE(sizes.length, 4)
  let at = head.length
  sizes.forEach((px, i) => {
    const entry = 6 + 16 * i
    head.writeUInt8(px % 256, entry)
    head.writeUInt8(px % 256, entry + 1)
    head.writeUInt16LE(1, entry + 4)
    head.writeUInt16LE(32, entry + 6)
    head.writeUInt32LE(pngs[i].length, entry + 8)
    head.writeUInt32LE(at, entry + 12)
    at += pngs[i].length
  })
  return Buffer.concat([head, ...pngs])
}

// An .icns is a list of pictures named by type, each here a PNG.
async function icns(types) {
  const chunk = (type, data) => {
    const head = Buffer.alloc(8)
    head.write(type, 0, 'latin1')
    head.writeUInt32BE(data.length + 8, 4)
    return Buffer.concat([head, data])
  }
  const parts = []
  for (const [type, px] of types) parts.push(chunk(type, await draw(px <= 64 ? small : mac, px)))
  return chunk('icns', Buffer.concat(parts))
}

async function socialPreview() {
  await page.setViewportSize({ width: 1280, height: 640 })
  await page.goto(new URL('icons/social-preview.html', build).href)
  const loaded = await page.evaluate(async () => (await document.fonts.load('500 88px Fraunces')).length)
  if (!loaded) throw new Error('Fraunces could not be loaded, so the social preview was not drawn.')
  await page.evaluate(() => document.fonts.ready)
  return page.screenshot()
}

const save = (name, data) => writeFile(new URL(name, build), data)

await save('appicon.png', await draw(tile, 1024))
await save('windows/icon.ico', await ico([16, 24, 32, 48, 64, 128, 256]))
await save(
  'darwin/icons.icns',
  await icns([
    ['icp4', 16],
    ['icp5', 32],
    ['icp6', 64],
    ['ic07', 128],
    ['ic08', 256],
    ['ic09', 512],
    ['ic10', 1024],
    ['ic11', 32],
    ['ic12', 64],
    ['ic13', 256],
    ['ic14', 512],
  ]),
)
await save('social-preview.png', await socialPreview())
await browser.close()
