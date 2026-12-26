# What it doesn't do

Some of this is on purpose, and some just isn't built. It's better to know before you start.

## On purpose

### Files

A page can't read your files or put one on your computer. When it asks for one, you give it [a sample](forms.md#give-it-a-file). When it downloads something, the pane says what it would have been called, and that's all.

### Other engines

The panes are Chromium. A pane can say it's Safari, and it's still drawn by Chromium. Test in Safari and Firefox before you ship.

### Your everyday browser

No extensions, no bookmarks, no saved passwords and no history past your tabs and the last ten addresses. The panes don't [warn you of dangerous sites](opening.md#dangerous-sites) either.

## Not yet

- **Windows that a script fills.** A link to a new window opens in its pane. A script that opens an empty window and writes into it gets nothing, and some sign-in buttons do that.
- **A slow network.** There's no way to pretend you're on one, except in the [DevTools](devtools.md) of one pane.
- **A separate sign-in for each pane.** All the panes share one profile.
- **Screen readers.** A pane is a picture, so a screen reader can't read the page in it. Open the page in your everyday browser for that.
- **Fields in a frame from another site.** Their drop-downs and pickers don't open.
- **Signed installers.** Your system [asks about them](install.md#what-your-system-asks), because it can't tell who made them.

Found something else? [Open an issue](https://github.com/risadams/Panesthesia/issues), and say which page it was if you can.
