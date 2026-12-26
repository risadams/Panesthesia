# The emulation proof

- Date: 2026-12-23
- Status: **passed.** Nothing has to be set for all the panes at once.

The question was whether size, touch, colour scheme, reduced motion and user agent can be set for each pane by itself ([PLAN.md](../PLAN.md#the-four-proofs)). They can.

| Setting | What the page is told |
|---|---|
| Size | Its width and height, from 200 to 4,000 px |
| Touch | A touch screen and no pointer that hovers. Pages not made for phones are laid out 980 px wide and shrunk to fit |
| Colour scheme and motion | Light or dark, reduced or not. Unless set, whatever the computer says |
| Browser | The name in the request and in the page, and what Chromium says besides |

## How it was measured

`TestEachPaneIsToldItsOwn` gives six panes six different mixtures, opens a page that reports what it was told, and then has each pane take over the next one's. The page, a frame in it from another site, and a worker all have to say the right thing. It runs in a hidden Chrome on Windows 11 here, and on Windows and Linux in CI.

## What it took

- **Frames from other sites run apart,** and at first were told the truth. Each is now held until it has been told the same as its page.
- **A finger that scrolls begins with a press.** Repeated at once, it would have pressed something in every other pane. The others now wait until it is lifted.
- **A phone takes a finger to mean the nearest thing that can be pressed.** In the pane that is used that is right, and the others press what was meant. A pane that follows must not press something else, so it looks for a spot with nothing near, and otherwise says that there is none.
- **A page with something too wide in it is larger than a phone's screen,** which moves about over it. Presses and scrolling missed until points were counted from what is in sight.
- **A computer without a mouse** has its panes say so as well, unless the browser is told otherwise. A pane without a touch screen now always has a mouse. It lost it again whenever it was told once more that it had no touch screen, so that is only said when it changes.
- **A finger taps where it was put down.** If the page scrolled before it was lifted, it tapped whatever was there by then. A pane that follows now waits for the release and does both at once.
- **Dragging with a mouse did nothing** in any pane, before this as well. The browser has to be told which button is held with every move.

## Density, added later

On 2026-12-26 each pane was given a density of its own as well. The browser's stream is no larger for it, and six panes scrolled as fast as before. Three phones and tablets at 3, 3 and 2 sent 61 pictures a second each, and so did they at 1. That was measured where the pictures reach Go, on two fixture pages, twice each. Only the sharp picture grows with the density, so it's asked for that much smaller.

## What isn't told, or isn't right

- **It is still Chromium.** A pane that says it is Safari draws like Chrome, and has features that Safari hasn't. `navigator.userAgentData` is there, but empty.
- **A finger can't pinch,** press for long, or do anything with two.

More that is likely or possible, and wasn't tested:

- **Service workers** are shared by every pane of a site, so they are probably told what the browser really is.
- **A page that varies by browser and doesn't say so** (with `Vary`) may come from the cache as another pane got it.
- **A computer that has a touch screen itself** may have the other panes say that they have one too.
- **A finger that scrolls inside a frame** may be taken for one that drags, and be repeated in the other panes.
