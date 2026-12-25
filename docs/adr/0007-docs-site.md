# 0007 — The docs are a website made from docs/

- Status: Accepted
- Date: 2026-12-24

## Context

The app has grown a dozen tools, and the README can't explain them all. People also need the docs that match the version they have, not the ones for what comes next. [ADR-0006](0006-platforms.md) left a site for when the app goes public. The maintainer wants it sooner, so that the docs grow with the app. Git Revenge's site has answered the same questions, and its maintainer is ours.

## Decision

- **Docusaurus, in `docs-site/`, reads `docs/` as it is.** The pages are written for GitHub and are the only copy.
- **Two sets of pages.** Docs are for people using the app. Internals are the plan, the brand, the decisions and the research, in one copy.
- **A version for every stable release,** made from its tag while the site is built. Nothing about a version is committed. With no releases, the site shows the docs on main.
- **The search runs in the browser,** with an index made by Pagefind. The site has no analytics, no cookies and no fonts from elsewhere.
- **The front page shows the practice site in three frames that follow each other.** The walkthroughs use the same site, and it's broken on purpose.
- **The pictures are taken by a script** that drives the real app, in a light and a dark window.
- **[The site](https://risadams.github.io/Panesthesia/) is on GitHub Pages.** A change to the docs is built before it's merged, and published after. The repository variable `PUBLISH_DOCS` says whether changes are published.

## Consequences

- A page missing from the menu, a dead link or a decision without an area stops the build.
- The site brings a second set of npm packages. They build the site only, and none is in the app.
- The pictures have to be taken again when the app's look changes. Nothing notices by itself.
- The three frames are a sketch of what the app does, with code of their own. They can be wrong about the app, so the words beside them say what they are.
