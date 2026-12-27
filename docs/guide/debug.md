# Debug: console to source

Press **Debug** in the rail. It has six parts. The last is [the browser's own DevTools](devtools.md).

## Console

What the pages log, and what goes wrong in them. A message from every pane is one line. If only some panes gave it, their widths are beside it.

A pane whose page has had errors shows how many beside its name. Press that number to open the console with that pane's lines, or choose a pane at the top of the console.

Type a script at the bottom and press <kbd>Enter</kbd> to run it in every pane. That's a quick way to ask a question of every width at once. If the answers differ, you see each one and where it came from:

![The console, with an object that differs from pane to pane opened under its line](../img/console-light.webp#gh-light-mode-only)
![The console, with an object that differs from pane to pane opened under its line](../img/console-dark.webp#gh-dark-mode-only)

### What's in a line

- **An object** opens under its line, in every pane at once. What isn't the same everywhere is marked, however deep it is, and **Only what differs between the panes** leaves out the rest. **Copy** gives you the whole object as JSON.
- **An element** has **Pick it in every pane**, which outlines it on the canvas as [Build](inspector.md) does.
- **A table** from `console.table` can be sorted by any column, and each cell says what differs.
- **A group** folds. The page says whether it begins open.
- **An error** opens to the calls that led to it. Those in a library stay folded until you ask for them.

Colours that a page gives its own words with `%c` are kept, but made lighter or darker where you couldn't read them. High Contrast leaves them out.

Something marked **Read it** is only worked out when it's read. The page's own code does that, so it waits until you press.

Type in **Find a line** to keep only the lines with those words, or choose errors, warnings, logs or scripts.

### Typing a script

Names that could come next are listed as you type, with what each one is now. If only some panes have one, it says which.

![The names that could come next in a script, with what each one is in every pane](../img/console-names-light.webp#gh-light-mode-only)
![The names that could come next in a script, with what each one is in every pane](../img/console-names-dark.webp#gh-dark-mode-only)

| Key | What it does |
| --- | --- |
| <kbd>Tab</kbd> | Takes the name that's marked |
| <kbd>↑</kbd> <kbd>↓</kbd> | Choose another name, or go through what you ran before |
| <kbd>Esc</kbd> | Closes the list |
| <kbd>Enter</kbd> | Runs the script, or takes a name that you chose with the arrows |
| <kbd>Shift</kbd> <kbd>Enter</kbd> | Starts a new line |

Under the field is what the script comes to so far. The browser stops it before it changes anything, and if it can't be sure, the script waits for <kbd>Enter</kbd>. Reading cookies or storage counts as something it can't be sure of.

### How the console works

The button at the end of the row has three choices, which are kept:

- **Keep the lines when a page loads again.** A line says where each page began. Objects from an earlier page can't be opened any more.
- **Show the time of each line.**
- **Show an answer while I type.** On, until you turn it off.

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
