// A site plugin that fails the build when a page is missing from its sidebar. sidebars.js and
// sidebars-internals.js list every page by hand, so the order a reader sees is the one written
// there; a page added to docs/ and to neither would otherwise be built but reachable from
// nowhere.
//
// It asks Docusaurus which sidebar each page landed in, rather than working out page ids
// itself, since Docusaurus drops number prefixes from them (0004-sync-by-element.md is
// sync-by-element). Released versions are checked too: scripts/versions.mjs makes their
// menus.
module.exports = function sidebarComplete() {
  return {
    name: 'panesthesia-sidebar-complete',
    allContentLoaded({ allContent }) {
      const sets = allContent['docusaurus-plugin-content-docs'];
      const menus = { default: 'docs-site/sidebars.js', internals: 'docs-site/sidebars-internals.js' };
      for (const [id, menu] of Object.entries(menus)) {
        const missing = sets[id].loadedVersions
          .flatMap((version) => version.docs)
          .filter((doc) => !doc.sidebar)
          .map((doc) => doc.source.replace('@site/../', ''));
        if (missing.length > 0) {
          throw new Error(
            `panesthesia: these pages are in no sidebar; add each to ${menu} where a reader would look for it:\n  ${missing.join('\n  ')}`,
          );
        }
      }
    },
  };
};
