# 0001 — Wails v3 desktop shell

- Status: Accepted
- Date: 2026-12-23

## Context

Git Revenge and Inkling are both Go backends with Svelte frontends in a Wails v3 window. Their build scripts, tests and habits can be reused here.

What Wails v3.1.0 offers a browser like this one, read from its source on 2026-12-23:

- Each window has one web view. There is no public way to place several in one window.
- On Windows it can speak the DevTools protocol to that web view, but only from an internal package.
- On macOS the web view is WebKit, which doesn't speak that protocol.

So Wails can be the window around the panes, and can't be the panes.

## Decision

- **Use Wails v3**, pinned to an exact version, for the window and everything drawn in it apart from the pages.
- **The panes come from a separate Chromium** ([ADR 0002](0002-panes-are-a-driven-chromium.md)).
- **The Go API stays independent of the shell.** The work lives under `internal/`, and a test fails if a package there imports Wails.

## Consequences

- The scaffold, CI and house-rule tests start from Inkling's.
- If the streaming proof fails, this decision falls with ADR 0002, because Electron brings its own shell.

## Amendment, 2026-12-26: what can be asked from outside

A second launch hands its arguments to the first, and a `panesthesia://` link reaches the app as an argument or, on macOS, as an event.

- **A command line is the user's own.** An address or a folder in it opens without asking.
- **A link is anyone's.** The only one there is says `panesthesia://open?url=` and a web address. A name and a password in the address are dropped, and whatever else came with the link is ignored. A site that isn't on this computer opens only once the user says so. A private network counts as somewhere else, because routers and printers are on it.
- **The window asks for what is wanted when it's ready**, by its number, so an answer can't be taken for one to a newer link.
