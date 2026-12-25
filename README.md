<img src="build/icons/tile.svg" width="96" alt="">

# Panesthesia

Panesthesia is a desktop browser for designing and building websites. It shows one page at several widths at once, keeps the panes moving together, and lets a coding agent you already use look at them and try changes while you watch.

**It's an alpha, and there's nothing to install yet.** You can [build it from source](#building-from-source) and use it. It is made for Windows first. Linux passes the same tests, and macOS is only built so far.

## What works

- **As many panes as you need,** down to none. Add phones, tablets, desktops or any size of your own, wrapped or in a row, at a zoom that shows them all. Scroll, press, hover or type in one and the others follow, by what is on the page and not by where it is. Any pane can go on its own.
- **Nothing lost by a slip.** A pane that you removed comes back where it was, with its settings. Ctrl Shift T does it, and so does the strip at the bottom.
- **The widths that matter.** Each pane has a ruler, at the pane's own scale, which marks where the site's own CSS changes. Press a mark to add a pane there, or drag the ruler's end to resize the pane.
- **As you left it.** The next launch has the same panes, page, layout, zoom, open tool and watched folder, with the window where it was.
- **Recent addresses.** The address field offers the last ten you opened. They stay on your computer, and one press clears them.
- **A page in your own browser.** One press opens it in the browser you use every day.
- **Options.** Choose what the app starts with, whether the panes are Chrome or Edge, and sizes of your own to add a pane of. Ctrl comma opens them.
- **What's wrong, in words.** A pane whose page scrolls sideways says so.
- **One inspector.** Press Build, then anything in a pane, and the same element is outlined in all of them. You see its box, its size in every pane and which of its styles differ. Ctrl Shift C does the same. The page's elements are a tree beside the canvas, so you can also pick what you can't reach.
- **CSS you can try.** The inspector lists the site's own rules for what you picked, with their file and line. Turn a line off, rewrite it or add one, and every pane shows it. Copy the changes as CSS, or undo them. They are there again at the next launch, until your own file has them. Your files stay as they are.
- **One console.** Press Debug for what the pages log and what goes wrong in them, in one list. The same message from several panes is one line that says which panes it came from. A line of script runs in every pane, and shows where the answers differ.
- **What the pages fetch, and how fast they are.** Network, beside the console, lists each request once, with its answer, size and time, and names the panes that differ. Speed puts the usual measures of every pane side by side.
- **What the site has stored.** Cookies, local storage and session storage in one list, with how much is in databases and caches. Remove one thing, or all of it.
- **How a link looks.** Press Share for the title, description and picture that a link to the page shows, drawn as eight places would. Rewrite the words and watch them change, see which tags are missing or wrong, and copy the ones to add.
- **A folder without a server.** Press Open a folder, or type its path as the address, and the pages in it open as a site. Only this computer can reach it, hidden files such as `.env` stay hidden, and it reloads on save.
- **Reload on save.** Choose the folder your site is in, and the pages load again when a file changes. If it is only CSS, the page stays as it is and just the styles change.
- **Saved sets.** Give the panes a name and have them back later, with the page that was open in them if you like.
- **What needs a look.** Check lists what a page gets wrong and in which panes: faint text, things too small to press with a finger, what makes it scroll sideways, headings that skip a level, and pictures, fields and buttons that a screen reader can't name. Each one can be shown on the page.
- **Marks over a page.** Boxes round every element, faint text, small targets, headings, and the order that Tab goes in, drawn over every pane. Nothing is put into the page.
- **Broken links.** Check follows a page's links when you ask it to, each place once and without your cookies, and lists those that lead nowhere.
- **See a page as others do.** Without red, green, blue or any colour, blurred, or in bright sun, in every pane at once.
- **Pictures of whole pages.** Save one pane's page from top to bottom, or every pane's at once, as PNG files. The pages stay where they are.
- **The browser's own DevTools,** in the window, for the pane you choose. Pin them below the panes or beside them. Breakpoints, performance recordings, memory and Lighthouse are all there. The links in them open in your everyday browser.
- **One pane at a time.** Focus on a pane and it fills the canvas. The others sleep: their pages stop, and catch up when you show them again. They keep their memory.
- **Each pane is its own device.** Its size, touch screen, colour scheme, motion and browser name are set separately.
- **What a page opens outside itself,** such as drop-downs, date pickers, questions and signing in. Back, forward and reload work as in any browser.
- **Sample files, never yours.** When a page asks for a file, you choose a sample that the app makes: one that is fine, three at once, one of the wrong type, an empty one, a large one or one with an awkward name. Every pane gets the same. To drop one on a page, press Ctrl K and type "drop".
- **Forms filled in for you.** Press Ctrl K and type "fill" to put test data in the form you are using, in every pane: data that is right, long and awkward, or full of mistakes. The strip at the bottom names the fields that still don't accept what they got. Nobody's real details are in it, and the app never presses Send.
- **Local sites over https.** If a site on this computer or your own network has a certificate that isn't trusted, the app asks whether you trust it. For any other site it stays closed.
- **Find a tool.** Ctrl K, then type what you want to do. While you type in a page that key is the page's, and Ctrl Shift P works anywhere. On a Mac it's Command in place of Ctrl.
- **An agent in the panes.** Press Agent, then Let an agent connect, and run the command it shows in your project's folder. Claude Code can then read every pane, take pictures, check the page, see the console and what was fetched, and try CSS that you keep or undo. It asks you before it presses or types on a site, and you can take that back.

## What doesn't yet

- A script that opens an empty window and fills it, which some sign-in buttons do.
- Pages can't download anything or read your files, and that is meant. The pane says what a download would have been called.
- An agent has to be connected again each time it's turned on.
- The panes don't warn you of dangerous sites, as an everyday browser does. To do that, the browser would tell Google or Microsoft about the pages you open.

## Why build it

Checking a page at every size means resizing a window, over and over, and missing the width where it breaks. An everyday browser is made for reading sites, and its tools look at one size at a time. Panesthesia is for the people who design and build them, so every width, and every tool, looks at all of them at once. It isn't for general browsing, and it doesn't try to be. It's free, open source, and has its own code and its own design.

## What it's for

- **Every width at once.** Panes for phones, tablets and desktops, or for the site's own breakpoints.
- **Panes that move together.** Scroll, click, hover or type in one and the others follow.
- **An agent in the panes.** A local MCP server lets a tool such as Claude Code open a page, read every pane and try CSS. It's off until you turn it on.
- **Real Chromium.** It drives the Chrome or Edge you already have, in a profile of its own, so your everyday browser is never touched.
- **Nothing in between.** No account, no telemetry and no cloud service, and the app makes no model calls of its own. The browser is kept as quiet: it doesn't sign in, and never downloads a machine learning model, even when a page asks.

## Where it stands

Everything is on its way to 0.1.0, in six steps that [the plan](docs/PLAN.md#steps) lists. All six are done: the first cut, which joined up [four proofs of the riskiest parts](docs/PLAN.md#the-four-proofs), the shell, building and debugging, sharing, checking, and workspaces. What's left is to use it on real sites, and mend what that finds. There are no dates. A step is done when it meets its pass marks.

## How it's put together

A Go backend starts Chromium, drives it over the DevTools protocol and streams each pane into a Svelte page in a Wails v3 window. The reasons are in short decision records under [docs/adr/](docs/adr/), and the measurements behind them are in [docs/research/](docs/research/).

## Docs

[The docs](docs/README.md) say how to use every part of it, with walkthroughs on [a practice site](docs/practice/) that's broken on purpose. They're also [a website](https://risadams.github.io/Panesthesia/), which [docs-site](docs-site/) builds. To see it on your own computer:

```sh
cd docs-site
npm ci
npm run build
npm run serve
```

`npm start` shows changes as you write, without the search. A page that moves, or a new one, has a place in `docs-site/sidebars.js`. When the app's look changes, `npm run screenshots` takes the pictures again.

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

The browser tests need Playwright's WebKit, which `npx playwright install webkit` fetches once, from `frontend/`. On Windows the Chromium tests use Chrome. Anywhere else they need `npx playwright install chromium` too.

`frontend/bindings` is generated from the Go services each time the app is built. Commit exactly what the build writes. [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) records the licence of everything the app is built from, and the tests fail if it falls behind.

The skeleton began as [Inkling](https://github.com/risadams/Inkling)'s, which is by the same author and under the same licence.

## License

[Apache-2.0](LICENSE)
