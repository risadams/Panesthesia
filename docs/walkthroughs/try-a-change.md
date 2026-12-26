# Try a change in every pane

The table in the kite shop is wider than a phone. You'll mend that in the panes, see that it works at every width, and only then change the file.

1. Open the [practice site](README.md) and press **Build** in the rail.
2. Press the table in one of the phones. It's far down the page, so scroll there first. The others come along. What you've picked is the cell under the pointer, a `td` or a `th`.
3. Press **Layers** at the top of the panel, and then `table`, a few lines up. Press **Element** again. It shows the table's size in every pane, and its rule is the first under **Its CSS**. One line in it says `min-width: 560px`.
4. Clear the box beside that line, and every pane draws the page without it. The large phone is mended. The small one still scrolls sideways, because six columns don't fit in 390 however hard you squeeze them. Looking at one phone, you might have stopped here.

   Tick the box again.
5. In **Layers**, press `section#wind`, which holds the table. Back in **Element**, in its first rule, the one for `main > section`, press **Add a line**, type `overflow-x: auto` and press <kbd>Enter</kbd>.

   Neither phone scrolls sideways now. The table does, inside its own section, and the wide panes haven't changed.

   The rules you see are those of the pane you pressed. Had you picked the table in a wide one, the first would be a rule for 1000 and up, which no phone uses.

![The inspector beside three panes, with an element's box, its rules and its size in each pane](../img/inspector-light.webp#gh-light-mode-only)
![The inspector beside three panes, with an element's box, its rules and its size in each pane](../img/inspector-dark.webp#gh-dark-mode-only)

6. Press **Changes**, then **Copy the CSS**, and paste it at the end of `style.css`:

   ```css
   /* style.css, line 78 */
   main > section, main > h1, main > form {
     overflow-x: auto;
   }
   ```

   That rule belongs to more than this section, so write `#wind` in place of its selector.

7. Save the file. The panes load the new styles by themselves. Then press **Undo** beside the change, since the file has it now.
