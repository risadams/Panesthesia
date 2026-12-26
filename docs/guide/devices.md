# Each pane a device

A pane isn't only a width. Its size, density, touch screen, colours, motion and browser name are set apart from the other panes, so you can have a dark phone beside a light laptop.

Press the sliders in a pane's caption.

![The settings of the tablet pane, open over the canvas](../img/pane-settings-light.webp#gh-light-mode-only)
![The settings of the tablet pane, open over the canvas](../img/pane-settings-dark.webp#gh-dark-mode-only)

| Setting | What it changes |
|---|---|
| Width and height | The size of the page, from 200 to 4000 each way |
| Density | How many of its screen's pixels make one of the page's. It decides which picture a `srcset` gives, and what `resolution` answers. It loads again |
| Turn on its side | Swaps the two |
| Touch screen | Whether the page is told it has one. It loads again |
| Colours | Light, dark, or as your computer has it. It's what `prefers-color-scheme` answers |
| Motion | Reduced or not, for `prefers-reduced-motion` |
| Contrast | More, less or as your computer has it, for `prefers-contrast` |
| As with a contrast theme | The browser puts a few colours of its own in place of the page's, as it does for a contrast theme in Windows. It's what `forced-colors` answers |
| Nothing seen through | For `prefers-reduced-transparency` |
| Less data | The page and the server are told to save data, by `navigator.connection.saveData` and the `Save-Data` header. It loads again |
| Laid out for print | The page as its print styles have it, at the pane's width. Paper has pages, and this doesn't |
| Says it is | The browser name the page is given: Chrome or Edge as installed, Safari on an iPhone, an iPad or a Mac, or Chrome on Android. It loads again |
| Moves with the others | Whether it [follows the other panes](moving-together.md) |

The moon in a wide pane's caption turns its page dark in one press. To change them all at once, press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>P</kbd> and type "every pane".

## What it can't tell you

Chrome doesn't answer `prefers-reduced-data` yet, whatever is asked for.

The pane is still drawn for your own screen, so a page at density 3 looks no sharper than that. What changes is what the page asks for.

Every pane is drawn by Chromium, whatever it says it is. A pane that says it's Safari shows you what your site sends to Safari. It doesn't show how Safari would draw it. For that, open the page in Safari.
