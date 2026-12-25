// Shows the built site on this computer, at the addresses GitHub Pages gives it: a page without
// its .html, a folder by its index.html, and 404.html for what isn't there. Docusaurus's own way
// to do this sends an address that ends in .html somewhere else, and the panes on the front page
// have two of those.
//
//   npm run build && npm run serve
import { createReadStream, statSync } from 'node:fs';
import { createServer } from 'node:http';
import { createRequire } from 'node:module';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';

const site = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const { baseUrl } = createRequire(import.meta.url)('../docusaurus.config.js');
const build = path.join(site, 'build');
const port = Number(process.env.PORT || 3000);
const types = {
  css: 'text/css; charset=utf-8',
  html: 'text/html; charset=utf-8',
  js: 'text/javascript; charset=utf-8',
  json: 'application/json',
  png: 'image/png',
  svg: 'image/svg+xml',
  webp: 'image/webp',
  woff2: 'font/woff2',
  xml: 'application/xml',
};

const isFile = (file) => statSync(file, { throwIfNoEntry: false })?.isFile();

createServer((request, response) => {
  const { pathname } = new URL(request.url, 'http://localhost');
  if (!pathname.startsWith(baseUrl)) {
    response.writeHead(302, { Location: baseUrl }).end();
    return;
  }
  let asked;
  try {
    asked = path.join(build, decodeURIComponent(pathname.slice(baseUrl.length)));
  } catch {
    asked = build;
  }
  const inside = asked === build || asked.startsWith(build + path.sep);
  const found = inside && [asked, `${asked}.html`, path.join(asked, 'index.html')].find(isFile);
  const file = found || path.join(build, '404.html');
  response.writeHead(found ? 200 : 404, {
    'Content-Type': types[path.extname(file).slice(1)] || 'application/octet-stream',
  });
  createReadStream(file).pipe(response);
}).listen(port, '127.0.0.1', () => console.log(`http://localhost:${port}${baseUrl}`));
