# Working on Panesthesia

A Go backend starts Chromium, drives it over the DevTools protocol and streams each pane into a Svelte page in a Wails v3 window. The reasons are in short decision records under [docs/adr/](docs/adr/), and the measurements behind them are in [docs/research/](docs/research/).

## Run it

[Building it](docs/guide/install.md) lists the tools. Then, with hot reload:

```sh
wails3 dev
```

On Windows, `./run-dev.ps1` checks the tools, makes a development build and launches it. `-Restart` closes a running Panesthesia first. `-Dev` runs `wails3 dev` instead, and `-NoLaunch` only builds.

The Go binary embeds `frontend/dist`, so Go tools can't compile the app until `wails3 build` has run once.

`frontend/bindings` is generated from the Go services each time the app is built. Commit exactly what the build writes.

## Test it

The linters, and then every test:

```sh
golangci-lint run
cd frontend && npm run check && npm run lint && cd ..
wails3 task test
```

The browser tests need Playwright's WebKit, which `npx playwright install webkit` fetches once, from `frontend/`. On Windows the Chromium tests use Chrome. Anywhere else they need `npx playwright install chromium` too.

[THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) records the licence of everything the app is built from, and the tests fail if it falls behind.

## Write the docs

The docs are the Markdown files in [docs/](docs/), and [docs-site/](docs-site/) makes [the website](https://risadams.github.io/Panesthesia/) from them. A change is published when it's merged. To see it first:

```sh
cd docs-site
npm ci
npm run build
npm run serve
```

`npm start` shows changes as you write, without the search. A new page, or one that moves, needs a place in `docs-site/sidebars.js`. When the app's look changes, `npm run screenshots` takes the pictures again.

[The brand](docs/BRAND.md) says which words the app and its docs use.

## Where it came from

The skeleton began as [Inkling](https://github.com/risadams/Inkling)'s, which is by the same author and under the same licence.
