# Panesthesia

Panesthesia is a desktop browser for building websites. It shows one page at several widths at once, keeps the panes moving together, and lets a coding agent you already use look at them and try changes while you watch.

**There's nothing to install yet.** This repository holds the plan and the decisions behind it. [docs/PLAN.md](docs/PLAN.md) says what gets built and in what order.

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

## License

[Apache-2.0](LICENSE)
