# Check: what needs a look

Press **Check** in the rail. It looks at every pane and lists what it finds, worst first, with the panes it's in.

![Check, with the faults of a page, the panes each is in, and the page's headings](../img/check-light.webp#gh-light-mode-only)
![Check, with the faults of a page, the panes each is in, and the page's headings](../img/check-dark.webp#gh-dark-mode-only)

## What it finds

| It finds | Why it matters |
|---|---|
| What makes the page scroll sideways | The most common fault on phones, and hard to spot by eye |
| Text that's too faint | It needs 4.5:1 against what's behind it, or 3:1 if it's large. The nearest colour that passes is given |
| Things too small for a finger | In panes with a touch screen. 44 each way is comfortable |
| Pictures, fields and buttons without words | A screen reader can't say what they are |
| Headings that skip a level or are empty | They're how many people find their way down a page |
| Roles and ARIA attributes that don't exist, don't fit, or lack what they need | They do nothing, or say something that isn't so |
| Ids that lead nowhere, as in a `for` or an `aria-labelledby` | The name or the description they stand for is lost |
| No main part, or several | People skip to it past the menus |
| A page that doesn't say its language, or a Tab order out of turn | |

Press **Show** to outline one in every pane, and again for the next like it. The list keeps up as the page changes.

**Text needs 7:1** asks for the stricter contrast, which is 4.5:1 for large text. It stays on until you clear it.

An empty list doesn't mean nothing is wrong. No tool can tell whether an `alt` is true or a heading makes sense.

## Hand it to someone else

**Copy**, beside a fault, copies it as Markdown for an issue or a message: what's wrong, the element, its words, the widths and the address. **Copy all** has the whole list, and **Save a report** puts it in a file where you choose.

What follows a `?` in an address is left out, because it can hold a password or a key. The page's own words aren't, so read them before you pass them on.

## Draw on the pages

These buttons draw over every pane: boxes round every element, faint text, small targets, headings, the order that Tab goes in, and what has a `z-index` or makes a stacking context, with its number. A `z-index` that does nothing is marked as wrong. Nothing is put into the page itself. **Drawn on**, in the strip, clears them.

## See what lies over what

**Depth** pulls the page in the picked pane apart in its sheets. Each sheet is drawn as one with all that's in it, which CSS calls a stacking context, so nothing in it gets out from under a higher one, however large its `z-index` is.

Drag it to turn it, or use the arrow keys. The list has the sheets from the highest to the lowest, with the CSS that makes each one. Press one to show it in every pane. What's hidden behind something else is left empty.

When you pick an element, [the inspector](inspector.md) says which sheet it's on and what lies over it.

## See it as others do

**See the pages** shows them without red, green, blue or any colour, blurred, or as in bright sun. Four more are drawn over the panes: with cataracts, through a tunnel, without the middle, and on a dim screen.

![The kite shop as someone who doesn't see green sees it, in every pane](../img/sight-light.webp#gh-light-mode-only)
![The kite shop as someone who doesn't see green sees it, in every pane](../img/sight-dark.webp#gh-dark-mode-only)

Those four have a slider for how strong they are. Through a tunnel and without the middle, the pointer is where the eye looks, in every pane at once, so move it as you'd look around.

They're close enough to find what's hard to see, and not a measure of anyone's sight. The four that are drawn over the panes aren't in pictures you save or an agent takes.

If two things on a page can't be told apart here, give them more than a colour: a word, a shape or a line.

## Broken links

Press **Follow them**, under Links. Each place the page links to is asked for once, without your cookies, and those that lead nowhere join the list. Some sites turn away anything that isn't a person. Those are listed apart, for you to try yourself.
