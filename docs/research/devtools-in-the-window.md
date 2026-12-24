# Chrome's own DevTools, in the window

- Date: 2026-12-23
- Status: built, in [Build and debug](../PLAN.md#steps). What was found while building it is at the end.

Panesthesia's own tools look at every pane at once. For the rest, such as breakpoints, performance recordings, memory and Lighthouse, nothing beats the tools the browser already has. The question was whether they can be shown in the window, when the browser has no window of its own and [no DevTools port is ever opened](../adr/0003-the-installed-browser-over-a-pipe.md).

**They can.** A throwaway program tried it with Chrome 159.0.8154.113 on Windows, with no window and over the pipe.

| Tried | What happened |
|---|---|
| Opening them for a page | `Target.openDevTools` opens them as a page like any other, on the panel that is asked for |
| Drawing them | They can be sized and pictured, as a pane is |
| Filling the space | They open docked beside an empty page. Setting DevTools' own preference to undocked, then opening them again, gives them all of it |
| Light and dark | Setting their preference works the same way |
| Pressing | A press on Sources switched to Sources |
| Breakpoints | One set over the pipe stopped the script, and DevTools showed the line, the values and the call stack |
| The pane itself | Its width and its emulated screen were the same afterwards |

**A pane out of sight can sleep.** `Page.setWebLifecycleState` stopped a page's timer completely, and it went on where it was when woken. That is what focusing on one pane needs.

## What this doesn't show

- **Streaming and typing.** Single pictures and presses were tried, not a live view.
- **Edge, Linux and macOS.**
- **What DevTools fetches.** Its address names a Google server for parts that aren't shipped with the browser. What it asks for, and when, has to be known before this ships, because of the [house rules](../PLAN.md#house-rules).
- **Whether it lasts.** The command is marked experimental, so it can change with any browser update.
- **How much memory and processor a sleeping pane gives back.** Only its timers were watched.

## What building it added

- **DevTools fetched nothing from the internet.** Nine panels were opened with the network log on, in Chrome 159 on Windows: Elements, Console, Sources, Network, Performance, Memory, Application, Security and Lighthouse. They only looked for Node on this computer, at port 9229. That was one run of each, so it doesn't rule out something that a feature inside a panel fetches when it's used.
- **They open a page of their own,** which nobody sees. Panesthesia closes the windows that pages open, and with this one stopped DevTools hung.
- **Their menus are the system's,** and no picture has those. They can draw them in the page instead, and Panesthesia tells them to.
- **Their links would open a page that nobody sees.** They go to the system's own browser.
- **A page that is stopped at a breakpoint answers nothing.** Panesthesia is told when that happens, so that nothing waits for it.
- **It rests on parts of DevTools that aren't meant for others,** and a browser update can move them. If DevTools can't be made ready, the window says that they didn't open.
- **They come with a window of their own size,** which nobody sees. The browser's stream was drawn at that size, and so was the stream of the page they are for, while the pages themselves had the right one. Every picture now says how large it is, and the browser is told the size again when that is wrong ([#98](https://github.com/risadams/Panesthesia/issues/98)).
- **The stream doesn't know a dense screen.** DevTools are laid out for the screen's own pixels and zoomed with their own zoom, which keeps them sharp while the pointer moves.
