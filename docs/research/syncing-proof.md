# The syncing proof

- Date: 2026-12-23
- Status: decides [ADR 0004](../adr/0004-sync-by-element.md). **Syncing by element stays.**

The question was whether scrolling, pressing, hovering and typing reach the same element in panes of different widths, on every fixture page ([PLAN.md](../PLAN.md#the-four-proofs)). They do.

| Action | Result, in six panes from 390 to 1920 px |
|---|---|
| Pressing | **Met.** 689 of 689 reached the same element. In 13 more the pane didn't have it, pressed nothing, and said so |
| Hovering | **Met.** 666 reached it. In the other 23 it was out of sight, and a pane isn't scrolled for a hover |
| Scrolling | **Met on the five pages that scroll.** Of 360 positions, 234 had the same element at the top. In the rest one of the panes was at an end of the page, or between two elements |
| Typing | **Met on the one page with a field,** which is in the header of some panes and beside the content in others |

## How it was measured

By the tests in `internal/panes`, in a hidden Chrome on Windows 11. They press up to nine or so elements on each page, from the narrowest pane and from a wide one, and ask every page what it received. The code that finds elements never looks at the names the tests use. CI runs the same tests on Windows and Linux. They are off on macOS for now, where one of them last failed (#36).

While one pane of long text was scrolled for 5 seconds, all six gave about 61 pictures a second as they reach Go, and the one being scrolled was as quick as on its own. That is before the window draws them, which was not measured again.

## How an element is found

- **By what it is:** its tag, the attributes that name it, and its text.
- **By where it is,** when several look the same: which one it is inside something that has no lookalike. The other pane has to have as many of them.
- **A little more loosely,** when nothing matches: without its id, and with any number standing for any other. Only if there is one such element on both sides.
- **Never by position.** Any doubt ends in no match.

## What it took

- **A press that is let go of somewhere else** is let go of outside the page in a pane that has no such place. Otherwise it would have been a click there.
- **A scroll between a press and its release** lost the click in the other panes. They now bring the element back into sight first.
- **A page that scrolls moves under the pointer.** The other panes have to find what it is on again, or they go on hovering over something else.
- **A busy page answers late.** Typing goes on only once the page has said what is typed in. A shorter wait lost letters in the other panes.
- **A gap between two paragraphs isn't a header.** Taking it for one put panes a line apart.
- **A row of cards starts with its first.** Lining up on the middle one hid the first from a narrow pane.

## Since then

The panes for phones and tablets now have a touch screen, which brought other cases with it. [The emulation proof](emulation-proof.md) has them. The figures above are for panes with mice, and still hold.

## What this doesn't show

- **Real sites.** Fixture pages were written with this in mind. Pages with different markup for phones, or with lists that load as they scroll, will match less often.
- **The real window.** Nothing here was tried by hand in it.

## What isn't followed

- Frames from another site can't be looked into. The pane says so. Scrolling inside any frame isn't followed either, and nothing says that.
- A page that handles the wheel itself, such as a map, isn't zoomed or moved in the other panes.
- On a page of 12,000 elements, describing one takes about 35 ms, and each press there waits for it.
- A press happens six times. On a real site that can mean six orders, so syncing can be turned off for one pane or for all.
