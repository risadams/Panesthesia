# Rulers and breakpoints

Every pane has a ruler along its top, in the page's own pixels. It shows where the site changes and how close the pane is to it.

- **A teal mark** is a width at which the site's CSS changes. It's read from the media queries of the page that's open.
- **The rose dot** at the end is the pane's own width. Drag it, and the page is laid out again as you go.

## Find the width where it breaks

1. Drag the rose dot slowly toward a teal mark, and past it.
2. Watch for the moment something jumps, wraps badly or runs off the edge. If the page starts to scroll sideways, the outline turns dashed.
3. Let go. The pane keeps that width, so you can work there.

With the dot focused, the arrow keys move it by 1 pixel, and by 10 with <kbd>Shift</kbd>.

## See both sides of a breakpoint

Press a teal mark to add a pane that starts exactly there. The pane beside it, one pixel narrower, shows the layout before the change. Those two are where most breakpoint faults hide.

If a page has no marks, its CSS has no media queries for width. It may use container queries, which don't depend on the window and so aren't marked.
