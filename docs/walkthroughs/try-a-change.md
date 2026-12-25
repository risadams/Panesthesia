# Try a change in every pane

The table in the kite shop is wider than a phone. You'll mend that in the panes, see that it works at every width, and only then change the file.

1. Open the [practice site](README.md) and press **Build** in the rail.
2. Press the table in any pane. It's far down the page, so scroll there first. The others come along. The inspector shows its box and its size in every pane.
3. Under **Its CSS**, find the rule for `table`. One line in it says `min-width: 560px`.
4. Clear the box beside that line, and every pane draws the page without it. The large phone is mended. The small one still scrolls sideways, because six columns don't fit in 390 however hard you squeeze them. Looking at one phone, you might have stopped here.

   Tick the box again.
5. In the tree on the left, press `section#wind`, which holds the table. In its first rule, press **Add a line**, type `overflow-x: auto` and press <kbd>Enter</kbd>.

   Neither phone scrolls sideways now. The table does, inside its own section, and the wide panes haven't changed.

![The inspector beside three panes, with an element's box, its rules and its size in each pane](../img/inspector-light.webp#gh-light-mode-only)
![The inspector beside three panes, with an element's box, its rules and its size in each pane](../img/inspector-dark.webp#gh-dark-mode-only)

6. Press **Copy the CSS**, and paste it at the end of `style.css`:

   ```css
   /* style.css, line 78 */
   main > section, main > h1, main > form {
     overflow-x: auto;
   }
   ```

   That rule belongs to more than this section, so write `#wind` in place of its selector.

7. Save the file. The panes load the new styles by themselves. Then press **Undo** beside the change in the inspector, since the file has it now.
