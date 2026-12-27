// Takes the pictures in docs/img of the real app, on the practice site in docs/practice, in a light
// and a dark window. Run it after a change to how the app looks:
//
//   npm run build        in frontend/, once, and again when the frontend has changed
//   npm run screenshots  in docs-site/, or with names after it, for some of them
//
// It needs Go, frontend's packages and Chrome. No window opens: the app is built as Wails' server,
// has a data folder of its own that is removed afterwards, and is driven in a headless browser.
import { execFileSync, spawn } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const { chromium } = createRequire(path.join(root, 'frontend/package.json'))('@playwright/test');
const out = path.join(root, 'docs/img');
const practice = path.join(root, 'docs/practice');
const wanted = process.argv.slice(2);

const scratch = mkdtempSync(path.join(tmpdir(), 'panesthesia-pictures-'));
const app = path.join(scratch, process.platform === 'win32' ? 'app.exe' : 'app');
execFileSync('go', ['build', '-tags', 'server,production', '-o', app, '.'], { cwd: root, stdio: 'inherit' });
mkdirSync(out, { recursive: true });

// Works in the panes as an agent does, over MCP, with what the app's own command says.
async function agent(command) {
  const [, address, token] = /panesthesia (\S+) --header "Authorization: (.+?)"/.exec(command);
  let session;
  let id = 0;
  const send = async (method, params, note) => {
    const answer = await fetch(address, {
      method: 'POST',
      headers: {
        Authorization: token,
        'Content-Type': 'application/json',
        Accept: 'application/json, text/event-stream',
        ...(session && { 'Mcp-Session-Id': session }),
      },
      body: JSON.stringify({ jsonrpc: '2.0', method, params, ...(!note && { id: ++id }) }),
    });
    session ??= answer.headers.get('mcp-session-id');
    return answer.text();
  };
  await send('initialize', {
    protocolVersion: '2025-06-18',
    capabilities: {},
    clientInfo: { name: 'claude-code', title: 'Claude Code', version: '1' },
  });
  await send('notifications/initialized', {}, true);
  return (name, args = {}) => send('tools/call', { name, arguments: args });
}

async function take(theme, port) {
  const data = path.join(scratch, theme);
  const running = spawn(app, {
    env: { ...process.env, LOCALAPPDATA: data, XDG_DATA_HOME: data, WAILS_SERVER_HOST: '127.0.0.1', WAILS_SERVER_PORT: String(port) },
    stdio: 'ignore',
  });
  const over = new Promise((done) => running.once('exit', done));
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 }, deviceScaleFactor: 1.5, colorScheme: theme });
    const blank = await context.newPage();
    const page = await context.newPage();
    const press = (name, within = page) => within.getByRole('button', { name, exact: true }).click();
    const rest = (ms) => page.waitForTimeout(ms);
    const find = async (words) => {
      await page.keyboard.press('Control+Shift+P');
      await page.keyboard.type(words);
      await page.keyboard.press('Enter');
    };
    // Where something of the practice site is in a pane's picture, by its place in the pane.
    const point = async (pane, x, y) => {
      const box = await page.locator('figure').nth(pane).locator('canvas').boundingBox();
      return [box.x + box.width * x, box.y + box.height * y];
    };
    const shot = async (name, wait = 700) => {
      if (wanted.length > 0 && !wanted.includes(name)) return;
      await rest(wait);
      const png = (await page.screenshot({ animations: 'disabled' })).toString('base64');
      // The app lets a page fetch nothing, so the picture is made smaller in an empty one.
      const webp = await blank.evaluate(async (png) => {
        const picture = await createImageBitmap(await (await fetch(`data:image/png;base64,${png}`)).blob());
        const canvas = new OffscreenCanvas(picture.width, picture.height);
        canvas.getContext('2d').drawImage(picture, 0, 0);
        const bytes = new Uint8Array(await (await canvas.convertToBlob({ type: 'image/webp', quality: 0.75 })).arrayBuffer());
        return btoa(Array.from(bytes, (byte) => String.fromCharCode(byte)).join(''));
      }, png);
      writeFileSync(path.join(out, `${name}-${theme}.webp`), Buffer.from(webp, 'base64'));
      console.log(name, theme);
    };
    for (let tries = 0; ; tries++) {
      try {
        await page.goto(`http://127.0.0.1:${port}/`);
        break;
      } catch (error) {
        if (tries > 80) throw error;
        await rest(100);
      }
    }
    await page.locator('main canvas').first().waitFor();
    const address = page.getByLabel('Address', { exact: true });
    const open = async (to) => {
      await address.fill(to);
      await address.press('Enter');
      await rest(1800);
      await page.locator('main').click({ position: { x: 1190, y: 540 } });
    };

    await open(practice);
    const site = await address.inputValue();
    await shot('window', 1200);

    // One of each theme. Nothing else is taken in another than Ink.
    for (const name of ['Corporate', 'Phosphor', 'High Contrast', 'Ink']) {
      await press('Look');
      await page.getByRole('dialog', { name: 'Look' }).getByRole('button', { name: new RegExp(`^${name}`) }).click();
      await page.keyboard.press('Escape');
      await page.evaluate(() => document.activeElement?.blur());
      if (name !== 'Ink') await shot(`theme-${name.toLowerCase().replace(' ', '-')}`, 1200);
    }

    // Three are enough for the rest, and leave them large enough to read.
    for (const name of ['Large phone', 'Small laptop', 'Wide']) await find(`remove ${name}`);
    await rest(800);

    await press('Add a pane');
    await shot('add-a-pane');
    await page.keyboard.press('Escape');

    const settings = page.getByRole('button', { name: 'Settings of the 768 by 1024 pane' });
    await settings.click();
    await shot('pane-settings', 1200);
    await settings.click();

    await press('Build');
    await rest(800);
    await page.mouse.click(...(await point(2, 0.1, 0.545)));
    await shot('inspector', 1200);
    await press('Build');

    await press('Debug');
    const script = page.getByLabel('Script', { exact: true });
    await script.fill("({ columns: getComputedStyle(document.querySelector('.kites')).gridTemplateColumns.split(' ').length, kites: 4, hero: { beside: innerWidth > 600, wide: innerWidth } })");
    await script.press('Enter');
    await rest(500);
    const lines = page.getByRole('log');
    await lines.getByRole('button', { name: /^Open/ }).last().click();
    await rest(300);
    await lines.evaluate((list) => list.scrollTo(0, 0));
    await page.mouse.move(700, 20);
    await shot('console', 900);
    await script.pressSequentially("document.querySelector('.hero').offset", { delay: 20 });
    await shot('console-names', 900);
    await script.fill('');
    await press('Network');
    await shot('network');
    await press('Speed');
    await shot('speed');
    await press('DevTools');
    await shot('devtools', 4500);
    await press('Debug');

    await press('Check');
    await rest(1500);
    await press('Outline');
    await press('Follow them');
    await rest(1500);
    await press('Found');
    await shot('check', 1200);
    await press('View');
    await page.getByLabel('See the pages').selectOption('green');
    await shot('sight', 1500);
    await page.getByLabel('See the pages').selectOption('');
    await press('Found');
    await press('Check');

    await press('Compare');
    await page.getByLabel('Show columns').check();
    await shot('compare', 1200);
    await page.getByLabel('Show columns').uncheck();
    await press('Compare');

    await press('Share');
    await shot('share', 1800);
    await press('Share');

    await page.keyboard.press('Control+K');
    await page.keyboard.type('fill');
    await shot('find-a-tool');
    await page.keyboard.press('Escape');

    await page.getByRole('button', { name: /^Focus on the 768/ }).click();
    await shot('focus', 1500);
    await press('Show all 3 panes');

    await open(new URL('order.html', site).href);
    await find('fill form with mistakes');
    await shot('form', 1800);
    await find('empty the form');
    await rest(1200);
    await page.mouse.click(...(await point(2, 0.62, 0.685)));
    await shot('sample', 1500);
    await page.keyboard.press('Escape');

    await open(site);
    await press('Agent');
    await press('Let an agent connect');
    const tool = await agent(await page.locator('pre').innerText());
    await tool('panes');
    await tool('check');
    await tool('restyle', { css: '#wind { overflow-x: auto }', why: 'The table is wider than a phone' });
    await shot('agent', 1800);
    await press('Agent');
    // It waits until someone answers, and nobody does.
    void tool('press', { selector: '.button' }).catch(() => undefined);
    await page.getByText('May it press and type here?').waitFor();
    await shot('ask', 1500);
  } finally {
    await browser.close();
    running.kill();
    await over;
  }
}

try {
  const ends = await Promise.allSettled([take('light', 4913), take('dark', 4914)]);
  for (const { reason } of ends) if (reason) throw reason;
} finally {
  rmSync(scratch, { recursive: true, force: true, maxRetries: 20, retryDelay: 250 });
}
