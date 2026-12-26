# A tour of the window

![The window, with the rail on the left, the address at the top, the canvas with six panes, and the strip at the bottom](../img/window-light.webp#gh-light-mode-only)
![The window, with the rail on the left, the address at the top, the canvas with six panes, and the strip at the bottom](../img/window-dark.webp#gh-dark-mode-only)

## The rail

The dark strip on the left holds the tools. Press one to open it, and press it again to close it.

| Tool | What it's for |
|---|---|
| [Build](inspector.md) | Pick an element, see its box and its CSS in every pane, and change it |
| [Debug](debug.md) | Console, network, speed, what the site has stored, and [the browser's own DevTools](devtools.md) |
| [Check](check.md) | What needs a look: faint text, small targets, broken links |
| [Compare](compare.md) | A design, a grid or guides over the panes, and what differs from how a page was |
| [Share](share.md) | How a link to the page looks, and pictures of whole pages |
| [Agent](agent.md) | Lets a coding agent you already use work in the panes |

At the bottom, **Look** has [the theme and the size of the app](options.md#look), and **Options** has [the rest](options.md).

A number on Build is how many rules you've changed. A number on Debug is how many errors the pages have logged.

## The top

Type an address and press <kbd>Enter</kbd>. The field offers the last ten you opened. The arrows beside it go back and forward in every pane. At its end are an eye, which watches a folder and loads the pages again when a file changes, a button that opens the page in your everyday browser, and a plus for another tab.

**Find a tool** opens a list of everything the app can do. Press <kbd>Ctrl</kbd>+<kbd>K</kbd>, type a word for what you want, and press <kbd>Enter</kbd>. If a page has the keyboard, <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>P</kbd> does the same. If you only remember one thing from this page, make it that one.

![Find a tool, with "fill" typed in it and the ways to fill in a form listed first](../img/find-a-tool-light.webp#gh-light-mode-only)
![Find a tool, with "fill" typed in it and the ways to fill in a form listed first](../img/find-a-tool-dark.webp#gh-dark-mode-only)

## Only the panes

To show the panes to someone, press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>H</kbd>, or **Hide the tools** in **Look**. Everything but the panes goes, and the same keys bring it back. So does opening a tool with <kbd>Ctrl</kbd>+<kbd>K</kbd>, or the button that shows when you point at the middle of the top edge. A question that a page or an agent asks still shows, because it's waiting for you.

**Keep the window on top**, in the same place, has the window stay above those of other apps, such as your editor. On Linux that works with X11. Wayland has no way for an app to ask for it, so there it does nothing.

Neither is kept for the next time you start the app.

## The canvas

This is where the panes are. The dock at the bottom of it has:

- **Panes**, a list of what's open with the state of each, your [saved sets](sets.md), and what you can [add](panes.md#add-a-pane). The plus beside it goes straight to that.
- **Wrap, Row and Free**, for [how they lie](panes.md#lay-them-out).
- **The zoom,** and **Fit**.
- **[Move together](moving-together.md)**.

A line above the panes says what they're shown with, such as **Faint text** or **Without green**. Press one to stop it.

On a pane itself you'll find:

- **Its name and width**, with buttons for its settings, focus and removal.
- **Its [ruler](rulers.md)**, with a teal mark wherever the site's CSS changes, and a rose dot to drag.
- **Its outline.** A thick rose one is the pane you used last. A dashed one is a pane whose page scrolls sideways, and it says so underneath.

## The strip

The bottom line says what just happened, what's wrong and how many panes are awake. Some of its words are buttons. **Scrolls sideways in 2 panes** takes you to the first of them.

## What it asks

When an agent wants to look at a site, a link wants one opened or the browser has stopped, a card over the panes says so. The panes stay where they are. For a moment its buttons can't be pressed, so that a press meant for a page doesn't answer it.

What a page itself asks, such as a sign-in, comes in the middle of the window and waits for you.

A page that crashed says so in its own pane. **Reload** there loads that one again, and leaves the others as they are.

## The panel

Every tool opens in the same panel, one at a time. Its parts are along the top: Check has **Found**, **View**, **Outline** and three more. A tool opens again at the part you left.

The panel is at the right of the panes, or at the bottom for Debug, whose lists are wide. The button at its end moves it to the other side, and dragging its edge resizes it. Each tool is remembered where you put it, and as large. In a narrow window there's no room beside the panes, so it's at the bottom until there is.

What you picked stays picked while you go from one tool to another, until you close the panel.
