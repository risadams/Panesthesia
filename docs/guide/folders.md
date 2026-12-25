# Folders and reloading

## Open a folder without a server

Press **Open a folder**, or type its path as the address. The pages in it open as a site, starting with `index.html`.

- Addresses work as they do on most hosts, so `/about` finds `about.html`.
- Only your own computer can reach it, and other sites can't read its files.
- Files and folders that start with a dot, such as `.env` and `.git`, stay hidden.
- The folder keeps its address the next time you open it, so a [saved set](sets.md) still leads there.

It's a folder of files and nothing more. A form that posts to it gets an error, because there's nothing there to take it.

## Reload when you save

Opening a folder watches it too. If your site has a server of its own, open that as usual, then press **Watch a folder** and choose the folder with its source.

- **When only CSS changed**, the page stays as it is, and the new styles come in. An open menu stays open.
- **When anything else changed**, the pages load again.

`node_modules`, folders that start with a dot, and the files that editors write while they save are left out. A folder of more than 20,000 files is too many to watch, so choose the one that holds only the site.

To stop, press **Watching …**. If your tools already reload the page by themselves, you don't need this.
