# What it is

Panesthesia is a desktop browser for people who make websites. It opens a page at several widths side by side, and what you do in one pane happens in all of them.

![The Panesthesia window, with one page in six panes from 390 to 1920 wide. The two phones are outlined because the page scrolls sideways in them](../img/window-light.webp#gh-light-mode-only)
![The Panesthesia window, with one page in six panes from 390 to 1920 wide. The two phones are outlined because the page scrolls sideways in them](../img/window-dark.webp#gh-dark-mode-only)

## What it's for

Most of the work of a responsive page is looking at it again. You change a line, drag the window narrower, drag it back, and miss the width where it breaks. Here every width is on screen before you start looking, and each tool looks at all of them at once:

- **One inspector** finds the same element in every pane, and says what differs.
- **One console** lists what every pane says, and which pane said it.
- **One check** finds faint text, small targets and whatever makes a page scroll sideways.
- **One agent**, if you use one, can read the panes and try CSS while you watch.

## What it isn't

It isn't your everyday browser. There are no bookmarks, no history beyond the last ten addresses, and no extensions. It drives the Chrome or Edge you already have, in a profile of its own, so your everyday one is never touched.

It's also an alpha. There are no installers yet, and [some things don't work](limits.md).

## Where to start

1. [Build it](install.md). It takes Go, Node and one command.
2. Take [the tour](tour.md), so you know what's where.
3. Do [the first walkthrough](../walkthroughs/find-what-sticks-out.md). It uses a small site that comes with the source and is broken on purpose.
