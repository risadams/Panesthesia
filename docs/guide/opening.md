# Opening a page

Type an address and press <kbd>Enter</kbd>. Every pane opens it.

- **A site on your computer** needs no `http://`. `localhost:5173` is enough.
- **Any other site** gets `https://` unless you type something else.
- **A folder or a file** works too. [Folders and reloading](folders.md) has the rest.

The field offers the last ten addresses you opened. They stay on your computer, and **Clear the recent addresses** at the end of the list removes them.

## Several pages at once

Press the plus at the end of the address, or <kbd>Ctrl</kbd>+<kbd>T</kbd>, for a tab. It starts at the page you're on, with the address ready to be typed over. <kbd>Ctrl</kbd>+<kbd>Tab</kbd> goes to the next one. The tabs show once there are two, and they're there again the next time you start.

The panes show one tab at a time. Of the others the app only keeps the address, so ten tabs cost no more than one. It also means that a tab loads its page again when you come back to it. What you typed there is gone, it starts at its top, and there's nothing to go back to. Its cookies and what it stored are still there.

While you have tabs, what [a command line](#from-a-command-line) or [a link](#from-a-link) opens gets one of its own.

## Sites that run on your computer

Under those are the sites that answer on your own computer, with their titles. The app looks for them when you open the list, and at no other time. It asks for the front page of the ports that development servers usually take, such as 3000, 4321, 5173 and 8080, and the next few after them.

- A site on another port isn't in the list. Type its port, and it's among the recent ones from then on.
- A site that only answers over `https` isn't either.
- It only looks. It doesn't start or stop a server, and it asks no other computer.

## Go back, forward and reload

The arrows beside the address move every pane. So do <kbd>Alt</kbd>+<kbd>←</kbd> and <kbd>Alt</kbd>+<kbd>→</kbd>, and the side buttons of a mouse that has them. <kbd>F5</kbd> reloads, and <kbd>Ctrl</kbd>+<kbd>F5</kbd> reloads without the cache.

The button at the end of the field opens the page in your everyday browser.

## From a command line

```sh
panesthesia localhost:5173
panesthesia ./dist
```

An address opens as if you had typed it, and so does a folder or a page in one. If the app is running already, its window comes forward and opens it there. A folder with that name comes before an address, so add `https://` if you mean the site.

`panesthesia` is the program. One you [built](install.md#build-it) is in the source, such as `bin\panesthesia.exe`. An installed one is at `%LOCALAPPDATA%\Programs\Panesthesia\panesthesia.exe` on Windows, and on Linux the name is enough.

## From a link

A link in your own tools or notes can open a page here:

```text
panesthesia://open?url=http%3A%2F%2Flocalhost%3A5173%2Fmenu
```

What comes after `url=` is the page's address, encoded as in any link. For that to work, the app has to be [installed](install.md#install-it), because the installer is what tells your system about `panesthesia://`.

Anyone can write such a link, so it can do nothing but open a web address. It can't open a folder, sign in or change a setting. If the site isn't on this computer, the app shows the address and asks you first.

## Local sites over https

If a site on your own computer or network has a certificate that isn't trusted, the app says what's wrong with it and asks whether you trust it. Your answer holds until you close the app.

For a site anywhere else it doesn't ask. The page stays closed, because there a bad certificate can mean that someone is listening in.

## Dangerous sites

The panes don't warn you about them, as your everyday browser does. To do that, the browser would tell Google or Microsoft which pages you open. Only open sites you trust.
