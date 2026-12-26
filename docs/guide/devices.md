# Each pane a device

A pane isn't only a width. Its size, density, touch screen, colours, motion and browser name are set apart from the other panes, so you can have a dark phone beside a light laptop.

Press the sliders in a pane's caption. The settings open in the panel, in groups that fold and say what's set in them while they're closed. Press another pane, and the panel shows that one's.

![The settings of the tablet pane, open beside the canvas](../img/pane-settings-light.webp#gh-light-mode-only)
![The settings of the tablet pane, open beside the canvas](../img/pane-settings-dark.webp#gh-dark-mode-only)

| Setting | What it changes |
|---|---|
| Width and height | The size of the page, from 200 to 4000 each way |
| Density | How many of its screen's pixels make one of the page's. It decides which picture a `srcset` gives, and what `resolution` answers. It loads again |
| Turn on its side | Swaps the width and the height |
| Touch screen | Whether the page is told it has one. It loads again |
| Its own site | A site that the pane keeps to while the others go elsewhere. See [below](#a-site-of-its-own) |
| Sign-in | A name for cookies and storage apart from the other panes. See [below](#a-sign-in-of-its-own) |
| Notch | What it takes at the top, or at both sides when the pane is wider than it's high, for `env(safe-area-inset-top)` and the others |
| Strip | What's kept free at the bottom for swiping |
| Bars | By how much the browser's bars make the page less high. `100svh` is what's left with them out, and `100lvh` the whole pane |
| A keyboard for its fields | One comes up when you press a field, and covers the page as a phone's does |
| As an installed app | The page is shown as if it had been installed. See [below](#as-an-installed-app) |
| Colours | Light, dark, or as your computer has it. It's what `prefers-color-scheme` answers |
| Motion | Reduced or not, for `prefers-reduced-motion` |
| Contrast | More, less or as your computer has it, for `prefers-contrast` |
| As with a contrast theme | The browser puts a few colours of its own in place of the page's, as it does for a contrast theme in Windows. It's what `forced-colors` answers |
| Nothing seen through | For `prefers-reduced-transparency` |
| Less data | The page and the server are told to save data, by `navigator.connection.saveData` and the `Save-Data` header. It loads again |
| Laid out for print | The page as its print styles have it, at the pane's width. Paper has pages, and this doesn't |
| Language | What the page is asked for in and what it's told, such as `ar-EG`. Dates and numbers follow it. It loads again |
| Laid out from right to left | Turns the page round by setting `dir` on its `html`, so you can see what a layout does with it. It loads again |
| Time zone | What time the page thinks it is. It loads again |
| Place | A latitude and a longitude, for pages that ask where they are |
| Says it is | The browser name the page is given: Chrome or Edge as installed, Safari on an iPhone, an iPad or a Mac, or Chrome on Android. It loads again |
| Network | 4G, poor 4G, 3G or none. It counts from the next thing the page asks for, so reload to see a whole page come in |
| Processor | 2, 4 or 6 times slower than yours |
| Moves with the others | Whether it [follows the other panes](moving-together.md) |

The moon in a wide pane's caption turns its page dark in one press. To change them all at once, press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>P</kbd> and type "every pane".

## A device by name

**Add a pane** has devices by name. The pane is as large as the whole screen, and the dashed line shows where the page ends in a tab of the device's own browser. The numbers are the usual ones for the device. A larger text size, a zoomed display or a newer browser changes them.

A foldable comes folded or open. **Open it** and **Fold it** in the pane's settings go from one to the other, so you can see what your page does with it.

## A site of its own

To see the live site beside the one on your computer, give a pane an address under **Its own site**, such as `example.com`. Its caption says which site it's on.

- **On the same page as the others.** Open `localhost:5173/menu` and this pane goes to `example.com/menu`. Only the site is taken from what you typed. Pressing and scrolling follow as they do on one site, as long as the pages are alike.
- **Without that,** the pane stays at the address you gave it, whatever you open.

It's kept in sets, and for the next start. The address field shows where the other panes are.

## A sign-in of its own

To see a site signed in and signed out, or as two people, give a pane a name under **Sign-in**, such as `Anna` or `Signed out`. It starts with no cookies and nothing stored. Panes with the same name share what they're signed in to, and the pane's caption shows the name.

The browser keeps it in memory. **It's gone when the app closes,** or when no pane has that name any more. So a set and the next start bring the name back, and you sign in again. What you're signed in to in the other panes is kept, as before.

## The notch, the bars and the keyboard

Give a pane a notch and it's drawn over the page, with the strip at the bottom. A dashed line shows where the page ends while the browser's bars are out. None of it gets into the pictures you save.

A phone held upright only gives a page the part under the notch if the site is opened [as an installed app](#as-an-installed-app). For a site in a browser, the notch matters when the pane is on its side.

The keyboard comes up when you press a field, and goes when you leave it, or with **Put it away**. You still type on your own. It does what a phone's does:

- The page stays as high as it was, and the field is scrolled into sight. What's fixed to the bottom is under the keyboard. `visualViewport` says how much can be seen.
- A page that says `interactive-widget=resizes-content` is made less high instead, as Chrome on Android does. An iPhone may not do that.
- A page that is already at its end can't scroll further, so a field there may stay covered. A phone would push the whole page up.

## As an installed app

Tick **As an installed app** and the pane shows the page as if it had been installed: the browser's bars are gone, and `@media (display-mode: standalone)` counts. A pane that says it's Safari on an iPhone or an iPad has `navigator.standalone` as well. Nothing is installed on your computer.

- The display mode is always `standalone`, whatever the manifest asks for. The browser can't be made to show `fullscreen` or `minimal-ui`.
- The app shares cookies and storage with the other panes. A pane with a sign-in of its own can't be one.
- A phone from Apple keeps an app's cookies apart from Safari's, so you'd be signed out there at first. Here you aren't.

**Share** has [the icon, the splash screen and what keeps the site from being installed](share.md#search-and-install).

## Where you really are

A page is never told where your computer is. Without a place of its own, a pane says that there's no telling.

A frame from another site may have the language and time zone of another pane, if the same site is in a frame there too. The browser runs both in one process, and that has one of each.

## A slow phone

The pane's name says what it's slowed to, and so does [Speed](debug.md#speed). The wait and the speed of each network are those that the browser's own tools use for it.

It's your computer pretending, so take the numbers for what they are. A cheap phone is slower than yours in more ways than one, and the panes still share your processor.

## What it can't tell you

Chrome doesn't answer `prefers-reduced-data` yet, whatever is asked for.

The pane is still drawn for your own screen, so a page at density 3 looks no sharper than that. What changes is what the page asks for.

Every pane is drawn by Chromium, whatever it says it is. A pane that says it's Safari shows you what your site sends to Safari. It doesn't show how Safari would draw it. For that, open the page in Safari.
