// What a decision's file doesn't say about itself, for its page in Internals: the part of the app it's
// about, and the guide pages someone using the app would want instead. And what each research paper
// is, for the list at Internals' front. Keys are the file names in docs/adr/ and docs/research/.
// scripts/internals.mjs adds these to the pages it makes, and fails the build if one is missing here.
const pages = {
  agent: 'An agent in the panes',
  install: 'Building it',
  limits: "What it doesn't do",
  'moving-together': 'Moving together',
  options: 'Options',
};

const decisions = {
  '0001-wails-v3-desktop-shell': { area: 'Platform', guide: ['install'] },
  '0002-panes-are-a-driven-chromium': { area: 'Panes', guide: ['limits'] },
  '0003-the-installed-browser-over-a-pipe': { area: 'Panes', guide: ['options'] },
  '0004-sync-by-element': { area: 'Panes', guide: ['moving-together'] },
  '0005-a-local-mcp-server': { area: 'Agent', guide: ['agent'] },
  '0006-platforms': { area: 'Platform', guide: ['install'] },
  '0007-docs-site': { area: 'Docs', guide: [] },
};

const research = {
  'agent-proof': { title: 'The agent proof', body: 'Can a coding agent read every pane and try a change you can undo? It can.' },
  'devtools-in-the-window': { title: "Chrome's own DevTools, in the window", body: 'What it takes to show them for one pane at a time.' },
  'emulation-proof': { title: 'The emulation proof', body: 'Size, touch, colours, motion and browser name, set apart for each pane.' },
  'name-check': { title: 'The name', body: 'A quick look at who else is called something like it.' },
  'streaming-first-look': { title: 'A first look at streaming', body: 'Six panes at once, before anything was built on them.' },
  'streaming-proof': { title: 'The streaming proof', body: 'Sharp text, quick answers and smooth scrolling in six panes. Decided ADR 0002.' },
  'streaming-transport': { title: 'Getting six panes to the screen', body: 'The ways to hand pictures to the window, timed.' },
  'syncing-proof': { title: 'The syncing proof', body: 'Finding the same element in pages of different widths. Decided ADR 0004.' },
  'what-a-streamed-pane-cant-do': { title: "What a streamed pane can't do", body: 'Everything a browser draws outside the page, and what became of it.' },
};

function aboutResearch(name) {
  if (!Object.hasOwn(research, name)) {
    throw new Error(`docs/research/${name}.md is new: say what it is in docs-site/src/decisions.js`);
  }
  return research[name];
}

// A decision's area and guide pages, with the pages' names and addresses.
function aboutDecision(name) {
  if (!Object.hasOwn(decisions, name)) {
    throw new Error(`docs/adr/${name}.md is new: add its area and guide pages to docs-site/src/decisions.js`);
  }
  const { area, guide } = decisions[name];
  return { area, guide: guide.map((page) => ({ to: `/docs/guide/${page}`, label: pages[page] })) };
}

module.exports = { aboutDecision, aboutResearch };
