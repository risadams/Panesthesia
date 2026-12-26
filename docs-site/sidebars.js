// @ts-check

// The user docs, in the order a newcomer reads them: build it, a tour of the window, walkthroughs on
// the practice site, then the guide, grouped by what you're doing. The papers about building the app
// are in sidebars-internals.js.
//
// Every page is listed by hand, under a short label, so the order is the one written here and never a
// file name's. src/plugins/sidebar-complete.js fails the build if a page under docs/ is missing from
// both files.
//
// Released versions use this menu too, without the pages they don't have: scripts/versions.mjs makes
// theirs from it.

const doc = (id, label) => ({ type: 'doc', id, label });

/** @type {import('@docusaurus/plugin-content-docs').SidebarsConfig} */
const sidebars = {
  mainSidebar: [
    {
      type: 'category',
      label: 'Start',
      collapsed: false,
      items: [
        doc('README', 'All the docs'),
        doc('guide/README', 'What it is'),
        doc('guide/install', 'Building it'),
        doc('guide/tour', 'A tour of the window'),
      ],
    },
    {
      type: 'category',
      label: 'Walkthroughs',
      link: { type: 'doc', id: 'walkthroughs/README' },
      items: [
        doc('walkthroughs/find-what-sticks-out', 'Find what sticks out'),
        doc('walkthroughs/try-a-change', 'Try a change in every pane'),
        doc('walkthroughs/test-a-form', 'Test a form'),
        doc('walkthroughs/mend-a-link', 'Mend how a link looks'),
        doc('walkthroughs/work-with-an-agent', 'Work with an agent'),
      ],
    },
    {
      type: 'category',
      label: 'Panes',
      items: [
        doc('guide/panes', 'Adding and arranging'),
        doc('guide/rulers', 'Rulers and breakpoints'),
        doc('guide/moving-together', 'Moving together'),
        doc('guide/devices', 'Each pane a device'),
        doc('guide/sets', 'Saved sets'),
      ],
    },
    {
      type: 'category',
      label: 'Pages',
      items: [
        doc('guide/opening', 'Opening a page'),
        doc('guide/folders', 'Folders and reloading'),
        doc('guide/questions', 'What a page asks'),
      ],
    },
    {
      type: 'category',
      label: 'Tools',
      items: [
        doc('guide/inspector', 'Build: the inspector'),
        doc('guide/debug', 'Debug: console to storage'),
        doc('guide/devtools', "The browser's DevTools"),
        doc('guide/check', 'Check: what needs a look'),
        doc('guide/compare', 'Compare: the page and its design'),
        doc('guide/share', 'Share: links and pictures'),
        doc('guide/forms', 'Forms and sample files'),
        doc('guide/agent', 'Agent: yours, in the panes'),
      ],
    },
    {
      type: 'category',
      label: 'Looking things up',
      items: [
        doc('guide/shortcuts', 'Keyboard shortcuts'),
        doc('guide/options', 'Options'),
        doc('guide/limits', "What it doesn't do"),
        doc('privacy', 'Privacy'),
      ],
    },
  ],
};

module.exports = sidebars;
