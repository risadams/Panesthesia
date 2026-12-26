# Check: what needs a look

Press **Check** in the rail. It looks at every pane and lists what it finds under **Found**, worst first, with the panes it's in.

![Check, with the faults of a page, and the panes each is in](../img/check-light.webp#gh-light-mode-only)
![Check, with the faults of a page, and the panes each is in](../img/check-dark.webp#gh-dark-mode-only)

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

**Text needs 7:1**, under **View**, asks for the stricter contrast, which is 4.5:1 for large text. It stays on until you clear it.

An empty list doesn't mean nothing is wrong. No tool can tell whether an `alt` is true or a heading makes sense.

## Hand it to someone else

**Copy**, beside a fault, copies it as Markdown for an issue or a message: what's wrong, the element, its words, the widths and the address. **Copy all** has the whole list, and **Save a report** puts it in a file where you choose.

What follows a `?` in an address is left out, because it can hold a password or a key. The page's own words aren't, so read them before you pass them on.

## Draw on the pages

These, under **View**, draw over every pane: boxes round every element, faint text, small targets, headings, the order that Tab goes in, and what has a `z-index` or makes a stacking context, with its number. A `z-index` that does nothing is marked as wrong. Nothing is put into the page itself. The line above the panes says what's drawn, and stops it.

## See what lies over what

**Depth** pulls the page in the picked pane apart in its sheets. Each sheet is drawn as one with all that's in it, which CSS calls a stacking context, so nothing in it gets out from under a higher one, however large its `z-index` is.

Drag it to turn it, or use the arrow keys. The list has the sheets from the highest to the lowest, with the CSS that makes each one. Press one to show it in every pane. What's hidden behind something else is left empty.

When you pick an element, [the inspector](inspector.md) says which sheet it's on and what lies over it.

## Look at a whole site

Press **Site** at the top of the panel to have every page of a site looked at, one after the other, at every width. Say which:

- **Follow links** begins at the page that's open and goes where it leads, on the same site.
- **Its sitemap** takes the pages that the site lists for search engines.
- **A list** is yours, an address on each line. Something like `/about` is enough for a page of the same site.

It stops at the number of pages you set, 200 at most, or when you press **Stop**. Then the panes go back to where they were. You get one list for the site, where a fault that's on every page is said once, with the pages and widths it's on. Press a page to open it. **Copy all** and **Save a report** give you the list as Markdown.

Pages are opened one at a time, with a second's rest between them, or longer if the site's `robots.txt` asks for that. It leaves the pages alone that `robots.txt` says no robot should visit, unless they're on your list. It never sends a form, and passes by links that look like they'd sign you out, delete something or put something in a basket. The panes are signed in as they always are, so the site can count it as a visit of yours.

## See what flashes

What flashes more than three times in a second can cause a seizure. Bring what moves into sight, press **Flashing** at the top of the panel, then **Watch for 5 seconds**.

The list says what flashed, how often in its worst second, how large and where. What's too often comes first (WCAG 2.3.1): a flash that is dark and light, or a strong red, over a large enough part of the page. Press one to show it in the panes.

It says what it can't be sure of too. It sees only what's in sight in those seconds, and only as many pictures as the browser sends, so nothing found isn't a promise. For a video that's to be broadcast, use a test that's made for that.

## Strain the layout

A layout that holds with the words it was made with may break with others. These, under **View** too, try every page at once, and what they add up to is one page under all of them:

| Choose | The pages get |
|---|---|
| **Longer words** | Text a third longer, as a translation is |
| **Words run together** | Up to 30 letters without a space |
| **Wider spacing** | The lines, letters and words as far apart as WCAG 1.4.12 says a page has to bear |
| **Larger letters** | Letters twice as large, as someone can set in their browser. If nothing grows, the page sets its letters in pixels, and that setting does nothing for anyone who needs it |
| **No scripts**, **No styles**, **No pictures** | What's left when those don't come. Styles written right on an element, or inside a component, stay |

**Found** says what breaks, as it always does. The line above the panes ends each, and **Put it all back** ends them all. The pages are loaded again where that's needed, and keep nothing of it.

## See it as others do

**See the pages**, under **View**, shows them without red, green, blue or any colour, blurred, or as in bright sun. Four more are drawn over the panes: with cataracts, through a tunnel, without the middle, and on a dim screen.

![The kite shop as someone who doesn't see green sees it, in every pane](../img/sight-light.webp#gh-light-mode-only)
![The kite shop as someone who doesn't see green sees it, in every pane](../img/sight-dark.webp#gh-dark-mode-only)

Those four have a slider for how strong they are. Through a tunnel and without the middle, the pointer is where the eye looks, in every pane at once, so move it as you'd look around.

They're close enough to find what's hard to see, and not a measure of anyone's sight. The four that are drawn over the panes aren't in pictures you save or an agent takes.

If two things on a page can't be told apart here, give them more than a colour: a word, a shape or a line.

## Broken links

**Outline** has the page's headings and how many places it links to. Press **Follow them** there. Each place is asked for once, without your cookies, and those that lead nowhere join the list in **Found**. Some sites turn away anything that isn't a person. Those are listed apart, for you to try yourself.
