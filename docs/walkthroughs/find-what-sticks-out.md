# Find what sticks out

The kite shop scrolls sideways on a phone. You'll find what makes it do that.

1. Open the [practice site](README.md). Two panes get a dashed outline and the words **Scrolls sideways**.
2. Press **Check** in the rail. The first line under **Found** says:

   > The page scrolls sideways. This is 560 wide, and there is room for 390.

   Under it is the element: `table`. The buttons beside it, 390 and 430, are the panes it happens in.
3. Press **Show**. Every pane scrolls to the table and outlines it. In the wide panes it fits. In the phones it runs off the edge.

![Check, listing the table that is 560 wide with room for 390, then faint text and a picture without words](../img/check-light.webp#gh-light-mode-only)
![Check, listing the table that is 560 wide with room for 390, then faint text and a picture without words](../img/check-dark.webp#gh-dark-mode-only)

That's the first fault. The list has others, and each one is real:

- **The text is too faint.** The hint under the table stands out 1.8:1, and needs 4.5:1.
- **The picture says nothing to a screen reader.** The box kite has no `alt`.
- **Two links are too small for a finger.** They're both in the footer.

Now press **Outline** at the top of the panel, and then **Follow them**. The page's links are asked for once each, and one of them, Spring kites, leads nowhere. It goes to the top of the list in **Found**.

Next, [mend the table](try-a-change.md) without touching the file.
