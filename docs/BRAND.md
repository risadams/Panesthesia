# Brand

How Panesthesia looks and talks. It follows the Ink and Agency system, as Git Revenge and Inkling do, and this page says what is its own.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../build/icons/mark-dark.svg">
  <img src="../build/icons/mark.svg" width="220" alt="The Panesthesia mark: a rose disc seen through three teal panes">
</picture>

## Icon

One disc, seen through a phone, a tablet and a desktop pane at once.

- **There are two drawings.** [`tile.svg`](../build/icons/tile.svg) is for sizes above 64 pixels. [`tile-small.svg`](../build/icons/tile-small.svg) is for 64 and under, with a thicker ring, wider gaps and less empty tile.
- **Measurements, on a 1024 grid.** The panes are 120 by 290, 180 by 460 and 232 by 372, centred on one line, with gaps of 28 and corners of 30. The disc is 336 across and its ring is 22.
- **To change it,** edit the pictures in [`build/icons`](../build/icons), run `npm run icons` in `frontend/`, and commit what it draws. The build uses the committed files and never makes its own.

## Name and mark

- The name is one word with one capital: Panesthesia. It's all lower case in commands and folder names.
- Beside the mark, set it in Fraunces 500, with letters 0.02em closer than normal.
- Leave the width of the phone pane clear on every side of the mark. Below 20 pixels tall, use the small icon.
- Use [`mark.svg`](../build/icons/mark.svg) on light grounds and [`mark-dark.svg`](../build/icons/mark-dark.svg) on dark ones. In one colour, use ink on light and paper on dark.
- Don't recolour it, stretch it, set it on rose, or move the disc.

## Colour

Rose moves, teal holds still, and the rest is paper and ink.

| Colour | Light | Dark | Use |
|---|---|---|---|
| Rose | `#cb0162` | `#e24a8a` | What moves in every pane, and the main action |
| Teal | `#1a5b6e` | `#5ba3b8` | What holds still: panes, rulers, breakpoints |
| Paper | `#faf6ef` | `#1a1614` | The window |
| Warm paper | `#f4ecdd` | `#241c19` | Toolbars and side panels |
| Deep paper | `#ede3cf` | `#2a211c` | The strip at the bottom, and what the pointer is on |
| Line | `#d8c9ad` | `#3a2d26` | Lines between parts of the window |
| Ink | `#1a1614` | `#f4ecdd` | Text |
| Quiet ink | `#625950` | `#a89e8f` | Sizes, times and labels |
| Edge | `#7d6e54` | `#8c7f6d` | Outlines of panes and controls |
| Plum | `#6b3a6e` | `#b183b5` | Selectors, and code in a line |
| Good | `#38602f` | `#7fae6a` | "Fits at 390" |
| Waiting | `#7a5100` | `#d9a13f` | "Still loading" |
| Wrong | `#8f0044` | `#e8659a` | "Scrolls sideways" |
| Named | `#6b3a6e` | `#b183b5` | Names in the console, and words of a script |

Text colours hold 4.5:1 on all three papers, and edges hold 3:1. Good, waiting and wrong always come with words. Never tint the page inside a pane: it isn't ours.

## Type

| Face | Where | Size |
|---|---|---|
| Fraunces 400 | Pages outside the app | 48 |
| Fraunces 500 | Panel headings | 22 |
| Fraunces 500 | Pane names and buttons | 16 |
| Fraunces 400 | Everything read in the app | 15 |
| JetBrains Mono 400 | Addresses and code | 14 |
| JetBrains Mono 400 | Sizes and times | 12, and nothing goes smaller |
| Caveat 600 | Notes in docs and announcements, never in the app | 24 and up |

Every app face has to ship inside it, because nothing may be fetched while it runs.

## Themes

The window has the four themes of Git Revenge, each light and dark. Everything above is Ink, which is the one it starts with.

| Theme | Accent, light and dark | Still, light and dark | Face |
|---|---|---|---|
| Ink | `#cb0162`, `#e24a8a` | `#1a5b6e`, `#5ba3b8` | Fraunces |
| Corporate | `#2c5a85`, `#7ea6cf` | `#3a6762`, `#7fb3a8` | Inter |
| Phosphor | `#1e6e38`, `#5ee08a` | `#6f4a00`, `#e6b450` | JetBrains Mono |
| High Contrast | `#0b3ea8`, `#ffd23f` | `#00594f`, `#5ee6d0` | Atkinson Hyperlegible Next |

- **A theme may change** every colour, the face, the sizes of text, the corners, and how wide the outlines are. [`style.css`](../frontend/src/style.css) has it all, by what each is for: the accent moves, and the still colour holds still.
- **It never changes** the mark, the words, where anything is, the square corners of a pane, or the page inside one.
- **High Contrast** holds 7:1, and outlines what is pressed. The others hold 4.5:1. A test reads every colour.

## Panes and controls

- **A pane has square corners,** because a round one would hide part of the page.
- **Its state is always in words,** never in the outline alone. At rest the outline is 1 pixel in edge. Picked, it's 3 in rose. When something is wrong, it's 3, dashed, in the wrong colour.
- **Each pane has its own ruler,** inside its outline and at its own scale. Teal marks where the site changes, and the rose dot at its end is dragged to change the width. A pane that fills the canvas has none.
- **Fields are 36 tall** with corners of 4, and buttons 34. An icon in a pane's caption is 24, and nothing to press is smaller. A caption too narrow for them shows them while it is pointed at or its pane is picked. There is one rose button to a view.
- **The rail is dark in either window.** It holds only what works.
- **The dock floats over the canvas** and holds what is done to the panes together. What is fitted stays clear of it. With little room its words become icons, and their names stay for a screen reader.
- **The app has a size of its own,** and the panes never take part in it.
- **Focus** is a 2 pixel rose outline, 3 away.
- **The window can be dark while the page is light.** A pane only goes dark when that pane is asked to.

## Words

Say what happened, then what to do. Use sentence case and contractions, and skip exclamation marks, em dashes and emoji.

| Say | Instead of |
|---|---|
| Scrolls sideways at 390. The shelf is 700 wide. | Horizontal overflow detected |
| No browser was found. Install Chrome or Edge, then try again. | Error: failed to initialise browser |
| Stopped. It can no longer see or touch the panes. | Agent session terminated successfully! |

| Use | Not |
|---|---|
| pane | viewport, device |
| width | breakpoint size |
| press | click, tap |
| agent | AI, assistant |
| keep, undo | accept, reject |
| sharp | rendered |
