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
