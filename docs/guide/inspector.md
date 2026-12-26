# Build: the inspector

One inspector for all the panes. Pick an element in any of them, and it's found and outlined in the others.

Press **Build** in the rail, or <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd>, and then anything on a page.

![The inspector beside three panes, with an element's box, its rules and its size in each pane](../img/inspector-light.webp#gh-light-mode-only)
![The inspector beside three panes, with an element's box, its rules and its size in each pane](../img/inspector-dark.webp#gh-dark-mode-only)

## What it shows

**Element** shows it in groups. Press the name of one to fold it or open it, and it stays so for whatever you pick next. While a group is folded, it says in a few words what's in it.

- **Its CSS:** your site's own rules for the element, with file and line.
- **In every pane:** how large it is at each width, or why it isn't there. Press a width to see that pane's CSS and box. **What differs** below has the styles that aren't the same in all of them, and which panes have which. This is often all you need.
- **Hold it as:** see [below](#hold-a-state).
- **Box:** margin, border, padding and content, for the pane you picked in.
- **What a screen reader is told:** what the element is, its name and where that's from, and how it is, such as expanded. It's the browser's own answer. Each screen reader has its own way of saying it.
- **What lies over it:** the sheet it's on, what covers it and how much of it, and why. Something that can't be seen but takes the presses is told of too.
- **All its styles:** what the browser made of all the rules.

**Layers**, beside **Element** at the top of the panel, is the page as a tree. Use it for what you can't reach with the pointer, such as something behind something else. Arrow keys open and close its parts.

## Hold a state

The styles for `:hover` go as soon as the pointer leaves for the inspector. Under **Hold it as**, press **Hovered**, **Focused**, **Focused by key**, **Pressed** or **Visited**, and the element stays that way in every pane. What it's in is hovered with it, as it would be. **Its CSS** then lists the rules that apply.

Press the state again to let go. Picking something else lets go too.

## Try a change

Everything here happens in every pane at once:

- Clear the box beside a line to turn it off.
- Press a line to rewrite it. <kbd>Enter</kbd> takes it, and <kbd>Esc</kbd> leaves it as it was.
- Press **Add a line** to add one to the rule.

Two more things to try:

- **A rule of your own**, at the end of Element, takes a selector, the widths it holds between if you give any, and its lines. It counts after your site's own rules.
- **Its words**, under the element's name, changes what the element says, in every pane that has it. See what a long German word or a longer name does to the layout. An element with other elements between its words has no field, so pick the words themselves.

A line that's struck out is overruled by another. One marked as wrong is something the browser doesn't understand.

## Leave a note

Pick something, write under **Notes** and press **Leave the note**. It stays on that element, also after a restart, until you remove it. Nothing is put into the page.

Press the name on a note to pick its element again. Notes on other pages are listed below, and pressing one opens its page.

If you [let an agent connect](agent.md), it can read your notes, answer them, and say when one is done. Add to a note to say that it isn't.

## Pick a colour

Under **Colours**, press **Pick** and then anywhere in a pane, or type a colour that CSS knows. Press any of the four ways to write it, hex, rgb, hsl or oklch, to copy that.

Pick a second colour, and you see the contrast of the two and what it's enough for: any text, large text and icons only, or neither.

The colour is what the pane shows at that spot. The edges of letters are softened, so pick text in the thick of a stroke. If you see the pages as someone else does, you get the colour as they see it.

## Keep it

No file is changed. **Changes**, at the top of the panel, lists them with their number. **Copy the CSS** gives you all of them, each with its media query, to paste into your source. Changed words are in it as a comment, since they belong in the page. **Undo** takes one back.

Your changes survive a reload, and the next launch. If you change a rule in your own file, the file wins, and the change is no longer applied.
