# Debug: console to source

Press **Debug** in the rail. Six views open in the tray. The last is [the browser's own DevTools](devtools.md).

## Console

What the pages log, and what goes wrong in them. A message that several panes give is one line, with the widths it came from.

A pane whose page has had errors shows how many beside its name. Press that number to open the console with that pane's lines, or choose a pane at the top of the console.

Type a script at the bottom and press <kbd>Enter</kbd> to run it in every pane. If the answers differ, you see each one and where it came from:

![The console, with a script that counts the columns of the shop at each width](../img/console-light.webp#gh-light-mode-only)
![The console, with a script that counts the columns of the shop at each width](../img/console-dark.webp#gh-dark-mode-only)

That's a quick way to ask a question of every width at once.

Type in **Find a line** to keep only the lines with those words, or choose errors, warnings, logs or what you ran.

## Network

Every request, once, with its answer, size and time. If the panes differ, it says so. Press a row to see each pane's own numbers, and **What went wrong** to list only the failures. **Find a request** narrows the list by address, method or answer, and the list beside it by kind: scripts, pictures, data and so on.

![The list of requests, with the answer, size and time of each](../img/network-light.webp#gh-light-mode-only)
![The list of requests, with the answer, size and time of each](../img/network-dark.webp#gh-dark-mode-only)

**Headers**, in a row that's open, lists what one pane sent and what it got back. Cookies and keys are covered, and so is any header a page sends that isn't a common one. Press **Show** to see one.

What follows a `?` in an address may be private, and headers often are. You see them here, and an [agent](agent.md) doesn't.

## Speed

The usual measures side by side: first byte, first text, largest item, page jumps, requests and size. Once you've pressed something, or typed, you also see the longest the page took to show it (INP).

The largest item and what jumped are named under their numbers. Press a name, and it's brought into sight and outlined in every pane that has it.

The panes load at the same moment and share your processor, so compare them with each other and don't quote them.

## Stored

Cookies, local storage and session storage in one list, for the pane you used last. If that pane has [a sign-in of its own](devices.md#a-sign-in-of-its-own), the heading says which one the list is of. It comes with the size of any databases and caches. Remove one thing with its cross, or everything with **Remove all**. That signs you out of the site, so it asks first.

Cookies are covered, and so is anything named like a key or a token, until you press **Show**. No [agent](agent.md) gets any of it. Press the hammer beside a thing to change its value, or **Add** to store something new. A cookie keeps its path, its flags and how long it lasts.

**Clear the caches** empties the files the browser has kept, and this site's own caches. The cookies stay, so nobody is signed out.

The panes share all of it but session storage, which belongs to one pane.

## Source

The HTML of the pane you're using, as your server sent it and as it is now that its scripts have run. **What differs** lists only the lines that aren't the same. A line that's very long is broken between its tags, so a page that was made small can be read too.

Type in **Find in the source** to look in both, and press <kbd>Enter</kbd> for the next line and <kbd>Shift</kbd>+<kbd>Enter</kbd> for the one before. A page can hold what's only for whoever is signed in, so no [agent](agent.md) gets its source.
