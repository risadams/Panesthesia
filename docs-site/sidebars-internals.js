// @ts-check

// Internals: the papers about building the app. Ids are the names scripts/internals.mjs gives the
// files, without the decisions' numbers. A new decision goes at the end of its list;
// src/plugins/sidebar-complete.js fails the build if one is missing.

const doc = (id, label) => ({ type: 'doc', id, label });

/** @type {import('@docusaurus/plugin-content-docs').SidebarsConfig} */
const sidebars = {
  internalsSidebar: [
    doc('index', 'Everything here'),
    doc('plan', 'The plan'),
    doc('brand', 'The brand'),
    doc('releasing', 'Releasing'),
    {
      type: 'category',
      label: 'Decisions',
      collapsed: false,
      items: [
        doc('decisions/wails-v3-desktop-shell', '0001 Wails desktop shell'),
        doc('decisions/panes-are-a-driven-chromium', '0002 A driven Chromium'),
        doc('decisions/the-installed-browser-over-a-pipe', '0003 The installed browser'),
        doc('decisions/sync-by-element', '0004 Sync by element'),
        doc('decisions/a-local-mcp-server', '0005 A local MCP server'),
        doc('decisions/platforms', '0006 Platforms'),
        doc('decisions/docs-site', '0007 The docs site'),
      ],
    },
    {
      type: 'category',
      label: 'Research',
      collapsed: false,
      items: [
        doc('research/streaming-proof', 'The streaming proof'),
        doc('research/syncing-proof', 'The syncing proof'),
        doc('research/emulation-proof', 'The emulation proof'),
        doc('research/agent-proof', 'The agent proof'),
        doc('research/streaming-first-look', 'A first look at streaming'),
        doc('research/streaming-transport', 'Six panes to the screen'),
        doc('research/what-a-streamed-pane-cant-do', "What a pane can't do"),
        doc('research/devtools-in-the-window', 'DevTools in the window'),
        doc('research/name-check', 'The name'),
      ],
    },
  ],
};

module.exports = sidebars;
