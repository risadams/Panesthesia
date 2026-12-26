# Panesthesia — Plan

Panesthesia is a desktop browser for the people who design and build websites. It shows a site at every size at once. It has a Go backend and a Svelte frontend in a Wails shell, and it drives a separate Chromium for the pages themselves.

This document records the decisions from the requirements session of 2026-12-23. Decisions with lasting consequences are in [`docs/adr/`](adr/), and what was read and measured is in [`docs/research/`](research/). The first three proofs, streaming, syncing and emulation, have passed. Progress is tracked in GitHub issues, grouped by milestone.

## Goals

In priority order:

1. **Every width at once**, in panes that move together.
2. **An agent can work in the panes.** A coding agent the user already runs can open, read and try changes in every pane, while the user watches.
3. **It feels immediate** (see [Performance targets](#performance-targets)).
4. **It's private.** No accounts, no telemetry and no cloud.

## Non-goals

- Model calls made by the app itself. The agent is the user's own, and it connects from outside.
- Accounts, sync, shared workspaces or any other cloud service.
- General browsing. This is a browser for making sites, so nothing goes in just because browsers have it: no bookmarks, history or feeds. The last ten addresses are the exception, because they are what is being worked on.
- Testing in Firefox or Safari engines. The panes are Chromium. Pretending to be another browser changes what a page is told, not how it's drawn.

## Who it's for

The maintainer first, as a daily tool on Windows. Nothing in the design may block going public later. Installers and signing wait until the app has earned them ([ADR-0006](adr/0006-platforms.md)).

## Architecture

| Concern | Decision | ADR |
|---|---|---|
| App shell | Wails v3 desktop app, pinned to an exact version | [0001](adr/0001-wails-v3-desktop-shell.md) |
| Panes | A separate Chromium, driven over the DevTools protocol and streamed into the window. Electron is the fallback | [0002](adr/0002-panes-are-a-driven-chromium.md) |
| Which Chromium | The installed Chrome or Edge, in a profile of Panesthesia's own, over a private pipe | [0003](adr/0003-the-installed-browser-over-a-pipe.md) |
| Syncing | By element, not by position | [0004](adr/0004-sync-by-element.md) |
| Agent | A local MCP server, off until it's turned on, with permissions | [0005](adr/0005-a-local-mcp-server.md) |
| Platforms | Windows first; macOS and Linux build and test in CI | [0006](adr/0006-platforms.md) |
| Frontend | Svelte 5, TypeScript and Vite, as in Git Revenge and Inkling | none |

### Backend

- **Plain packages.** The work lives in Go packages under `internal/`. The Wails layer registers them as services and does nothing else.
- **One door to Chromium.** One package starts the browser, owns the pipe and speaks the protocol. Everything else asks it.
- **One set of actions.** The window and the MCP server call the same Go code, so an agent can't do anything a user can't see or undo.

### Frontend

- **Frames, not web views.** Each pane is a picture of a page. The frontend draws the newest frame and sends input back.
- **Panes are described in words too.** A picture can't be read by a screen reader, so a pane has a name, a size and a status, and its page can be opened in the user's own browser.
- **Visual design** follows the Ink and Agency system, as Git Revenge and Inkling do. [BRAND.md](BRAND.md) has the icon, colours, type and words.

## Performance targets

[The streaming proof](research/streaming-proof.md) met the first three, and launching is borderline. The reference is six panes from 390 to 1920 px on the maintainer's machine.

| Measure | Target |
|---|---|
| A press shows in every pane | Under 100 ms on screen, for 95 of 100 presses |
| Scrolling six panes together | 30 frames a second or more in each |
| Text once the page settles | As sharp as the same page in Chrome, at the display's own density |
| Launch to a usable window | Under 2 seconds |

## Steps

All of these steps are part of 0.1.0. None of them is a release of its own. Each ends in something that runs. The first six are done, and [the seventh](https://github.com/risadams/Panesthesia/issues/188) is under way.

1. **First cut.** The [four proofs](#the-four-proofs), joined up: open an address in several panes, move them together, change what each one emulates, and let an agent look and try CSS.
2. **The shell.** Any number of panes, from none to as many as the work needs. Focus on one, and it fills the canvas while the others sleep. Device sizes, the site's own breakpoints, ways to lay panes out, and one place to find every tool.
3. **Build and debug.** One inspector for every pane, with changes that can be copied out as CSS. A console, network and storage view shared by all panes. Chrome's own DevTools, for one pane at a time ([the test](research/devtools-in-the-window.md)).
4. **Share.** Social previews that change as the title and description do, checks on a page's tags, and full-page pictures.
5. **Check.** Contrast, tap sizes, focus order, headings, colour blindness and other sight, sideways scrolling, and broken links.
6. **Workspaces.** Saved sets of panes, reloading when files change, and the rest of the agent's tools, with permissions for each site.
7. **The rest.** Separate sessions for each pane, slow networks, design overlays, recording and installers, and what using it on real sites found to be missing.

How the steps run:

- **No dates.** A step is done when its pass marks are met.
- **A failed proof stops the line.** Its fallback is settled before anything that depends on it is started.
- **Each proof leaves a short note** in `docs/research/` with what was measured.

### The four proofs

| Proof | Passes when | If it fails |
|---|---|---|
| **Streaming** | Six panes meet the performance targets inside the real window, sharp text included | The panes move to Electron, and the Go backend goes with them |
| **Syncing** | Scroll, press, hover and typing reach the same element in panes of different widths, on every fixture page | Sync falls back to position, and says when it's guessing |
| **Emulation** | Size, touch, dark mode, reduced motion and user agent are set separately for each pane | What can't be set for one pane is set for all, and says so |
| **Agent** | Claude Code opens a page, reads every pane, and tries a CSS change the user can keep or undo | The tools shrink to reading only until it's safe |

Streaming came first, because the other three are built on it. It passed on 2026-12-23 ([the proof](research/streaming-proof.md)), and so did syncing ([the proof](research/syncing-proof.md)), emulation ([the proof](research/emulation-proof.md)) and the agent ([the proof](research/agent-proof.md)).

## House rules

- **The app makes one request of its own**, a check for a newer release, once there are releases. It can be turned off. Pages in the panes load whatever they load. What it asks of this computer's own ports, to offer the sites that run there, isn't sent anywhere.
- **The user's everyday browser is never touched.** No shared profile, cookies, extensions or history.
- **Pages are untrusted.** No page can reach the Go bridge or the MCP server, and what a page says is never treated as an instruction.
- **No real files, in or out.** A page that asks for files gets samples that the app makes. Downloads are refused.
- **Logs stay on the machine** and never hold page content or full addresses.
- **Few dependencies**, checked in CI for known vulnerabilities, with licences recorded in `THIRD-PARTY-NOTICES.md`.
- **Its own work.** Panesthesia copies no code, text or artwork from other tools of its kind.
- **Identity.** The Go module is `github.com/risadams/panesthesia` and the app identifier is `com.risadams.panesthesia`.
- **English only at first.** The accessibility baseline matches Git Revenge's.

## Workflow

- **Tracking.** Each proof and each later step has an epic, and its tasks are sub-issues sized for one PR.
- **Issues to PRs.** Each issue gets its own branch, named `<issue#>-short-slug`, and one PR that says `Closes #N` and is squash-merged into `main`.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
- **Versioning.** Semver, from `0.1.0`, which is released once every step is done. [Releasing](RELEASING.md) says how versions and the changelog work.
- **Testing.** Go tests run against generated fixture pages served on this machine, never a live site. risadams.com and gitrevenge.com are checked by hand. CI runs on Windows, macOS and Linux. The tests are off on macOS for now, where the app is only built (#36).
- **Linting.** `golangci-lint`, `svelte-check` and `eslint`.
- **Licence.** Apache-2.0.
