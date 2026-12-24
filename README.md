<img src="build/icons/tile.svg" width="96" alt="">

# Panesthesia

Panesthesia is a desktop browser for building websites. It shows one page at several widths at once, keeps the panes moving together, and lets a coding agent you already use look at them and try changes while you watch.

**There's nothing to install yet.** This repository holds the plan, the decisions behind it, and an early version of the app that opens an address in six panes, where you can press, scroll and type, and what you do in one happens in all of them. Each pane can have its own size, touch screen, colour scheme, motion and browser name. A coding agent can read the panes and try CSS in them, once you let it connect. [docs/PLAN.md](docs/PLAN.md) says what gets built and in what order.

## Why build it

Checking a page at every size means resizing a window, over and over, and missing the width where it breaks. [Polypane](https://polypane.app/) solved that well, and it's the reason this project exists. Panesthesia is a free, open-source take on the same idea, with its own code and its own design. It isn't connected to Polypane.

## What's planned

- **Every width at once.** Panes for phones, tablets and desktops, or for the site's own breakpoints.
- **Panes that move together.** Scroll, click, hover or type in one and the others follow.
- **An agent in the panes.** A local MCP server lets a tool such as Claude Code open a page, read every pane and try CSS. It's off until you turn it on.
- **Real Chromium.** It drives the Chrome or Edge you already have, in a profile of its own, so your everyday browser is never touched.
- **Nothing in between.** No account, no telemetry and no cloud service, and the app makes no model calls of its own.

## Where it stands

The next step is 0.1.0, the first cut: four proofs of the riskiest parts, joined up into one build you can use. There are no dates. A step is done when it meets its pass marks, and [the plan](docs/PLAN.md#steps) lists them.

## How it's put together

A Go backend starts Chromium, drives it over the DevTools protocol and streams each pane into a Svelte page in a Wails v3 window. The reasons are in short decision records under [docs/adr/](docs/adr/), and the measurements behind them are in [docs/research/](docs/research/).

## Building from source

You'll need Go 1.27.5 or newer, Node 24, and the Wails v3 command at the version pinned in `go.mod`:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

`wails3 doctor` says what else your platform needs. To run the app with hot reload, or build it to `bin/panesthesia` (`bin\panesthesia.exe` on Windows):

```sh
wails3 dev
wails3 build
```

On Windows, `./run-dev.ps1` checks the tools, makes a development build and launches it. `-Restart` closes a running Panesthesia first. `-Dev` runs `wails3 dev` instead, and `-NoLaunch` only builds.

The Go binary embeds `frontend/dist`, so Go tools can't compile the app until `wails3 build` has run once.

To run the linters, and then every test:

```sh
golangci-lint run
cd frontend && npm run check && npm run lint && cd ..
wails3 task test
```

The browser tests need Playwright's WebKit, which `npx playwright install webkit` fetches once, from `frontend/`. On Windows the Chromium tests use Edge. Anywhere else they need `npx playwright install chromium` too.

`frontend/bindings` is generated from the Go services each time the app is built. Commit exactly what the build writes. [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) records the licence of everything the app is built from, and the tests fail if it falls behind.

The skeleton began as [Inkling](https://github.com/risadams/Inkling)'s, which is by the same author and under the same licence.

## License

[Apache-2.0](LICENSE)
