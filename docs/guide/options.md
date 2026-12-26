# Options

Press the sliders at the top right, or <kbd>Ctrl</kbd>+<kbd>,</kbd>.

## Start with

What you see when the app opens:

- **Everything as it was left.** The panes, the page, the layout and the open tool.
- **The panes, without a page.**
- **A saved set.** One of [yours](sets.md).

## Look

Press **Look**, the half disc at the top right, for how the window itself looks. The pages keep their own colours, which each [pane's settings](devices.md) decide.

| Theme | What it is |
|---|---|
| Ink | Watercolour ink on paper, in Fraunces. It's what you start with |
| Corporate | Slate and steel blue, in Inter |
| Phosphor | A terminal's green with square corners, in JetBrains Mono |
| High Contrast | Black and white at 7:1 or more, in Atkinson Hyperlegible. What's pressed is outlined |

Each is light, dark, or as your computer has it.

## Draw the panes with

Chrome or Edge. Without a choice it's Chrome, or Edge on a computer that doesn't have Chrome. A change counts from the next start.

Each has a profile of its own, so you sign in to your sites again after you switch.

## Your own sizes

Give a size a name, and **Add a pane** offers it beside the usual ones. Tick **Touch** for a phone or a tablet.

## Headers for a site

A staging site may want a key in a header, and a feature may be turned on by one. Give the site, the header and its value, and every pane sends it from the next request on. Reload to see what it does.

- **It goes to that site only.** Its name and its port have to match, so `localhost:3000` and `localhost:5173` are two sites. Fonts, scripts and frames from elsewhere don't get it, and neither does a site that yours sends the browser on to.
- **The value is treated as a secret.** It isn't logged or shown again, and an agent never gets it. To change it, send the header again.
- **It's gone when you close the app,** unless you tick **Keep after closing**. Then it's written as it is, readable, to `headers.json` in [Panesthesia's folder](../privacy.md). Anyone who can read your files can read it.

The browser sets some headers itself, such as `Cookie` and `Host`, and those can't be given. What a site's service worker asks for goes without yours.
