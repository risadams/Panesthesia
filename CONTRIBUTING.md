# Contributing to Panesthesia

Thanks for helping. This page says how the work is organised. [The plan](docs/PLAN.md) has what it's for and what it will never do, and [the decisions](docs/adr/) say why it's built this way.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md). Report security problems privately, as [SECURITY.md](SECURITY.md) says.

## Before you start

1. Look for [an issue](https://github.com/risadams/Panesthesia/issues) that's already there.
2. For anything that isn't planned, open an issue first and wait for a reply. A large change nobody expected is hard to review, and may be declined.
3. Check [the house rules](docs/PLAN.md#house-rules). A change that breaks one won't be merged, however good it is.

## Workflow

- **One issue, one branch, one PR.** Name the branch `<issue#>-short-slug`. The PR says `Closes #N` and is squash-merged into `main`.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `chore:`, `docs:` and so on).
- **The changelog** gets a line under Unreleased if people will notice the change. [Releasing](docs/RELEASING.md#keeping-the-changelog) says how to write one.
- **Checks** run on Windows, macOS and Linux, and have to pass. On macOS the app is only built for now.

## Set it up

[Getting it](docs/guide/install.md#build-it) lists the tools. Then, with hot reload:

```sh
wails3 dev
```

On Windows, `./run-dev.ps1` checks the tools, makes a development build and launches it. `-Restart` closes a running Panesthesia first. `-Dev` runs `wails3 dev` instead, and `-NoLaunch` only builds.

The Go binary embeds `frontend/dist`, so Go tools can't compile the app until `wails3 build` has run once.

## Test it

The linters, and then every test:

```sh
golangci-lint run
cd frontend && npm run check && npm run lint && cd ..
wails3 task test
```

The browser tests need Playwright's WebKit, which `npx playwright install webkit` fetches once, from `frontend/`. On Windows the Chromium tests use Chrome. Anywhere else they need `npx playwright install chromium` too.

## Guidelines

- **Tests.** Add one with each fix or feature. Go tests drive a real browser against pages they make and serve on this computer, and never a live site.
- **Bindings.** `frontend/bindings` is generated from the Go services each time the app is built. Commit exactly what the build writes.
- **Dependencies.** Few, and only if they earn their place. [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) records the licence of everything the app is built from, and the tests fail if it falls behind.
- **Words and looks.** [The brand](docs/BRAND.md) says which words the app and its docs use. What's new in the window works from the keyboard, and in light and dark.
- **Speed.** [The targets](docs/PLAN.md#performance-targets) are in the plan. Say so in the PR if a change could affect them.
- **Decisions.** A change that alters one adds or amends a record in [docs/adr](docs/adr/), in the same PR.

## How it's put together

A Go backend starts Chromium, drives it over the DevTools protocol and streams each pane into a Svelte page in a Wails v3 window. The measurements behind that are in [docs/research/](docs/research/). The skeleton began as [Inkling](https://github.com/risadams/Inkling)'s, which is by the same author and under the same licence.

## Write the docs

The docs are the Markdown files in [docs/](docs/), and [docs-site/](docs-site/) makes [the website](https://risadams.github.io/Panesthesia/) from them. A change is published when it's merged. To see it first:

```sh
cd docs-site
npm ci
npm run build
npm run serve
```

`npm start` shows changes as you write, without the search. A new page, or one that moves, needs a place in `docs-site/sidebars.js`. When the app's look changes, `npm run screenshots` takes the pictures again.
