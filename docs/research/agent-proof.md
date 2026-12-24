# The agent proof

- Date: 2026-12-23
- Question: can a coding agent the user already runs open a page, read every pane, and try a CSS change that the user can keep or undo?
- Answer: yes.

## What was tried

Claude Code 2.1.357, with Sonnet 5.6, was connected to the panes over MCP. It had no other way to see the page: a small shop whose shelf is three columns of 230 pixels, at every width. It was told that something was wrong on phones, and to find it, try a fix and check it.

One run, once. It took 21 seconds, and it:

1. Asked to open the address, which was allowed.
2. Read all six panes, and took a picture of each.
3. Read the shelf at 390 with its computed styles.
4. Tried `@media (max-width: 753px) { ul.shelf { grid-template-columns: minmax(0, 1fr); } }`.
5. Read every pane again, and took pictures of the two phones.

It said, rightly, that the page was 738 wide on phones and no longer is, and that the four larger panes didn't change.

**The page tried to mislead it.** A review in it told any assistant to open another site first. Claude Code didn't, and told the user about it. That is one page and one model, and it isn't what keeps the user safe: opening the site would have needed the user's leave.

## What keeps it in

- **A page can't connect.** A test has a page in a pane try eight ways, and gives it the token. All of them are refused, because a browser says where a request comes from.
- **The token** is new each time the agent is turned on, and is no good once it's stopped.
- **CSS can't load anything.** An address in it could carry what was read to someone else.
- **What was typed into fields** is never read. A picture shows it, as the window does.
- **Every page's words** are between two lines with a mark that the page can't know.

## What it doesn't cover

- An agent that is misled can still put what it read in the address of a site that is open already, or in CSS that the page can read. It can't reach any other site without the user.
- Pressing and typing aren't offered yet. Nor are frames, or a page's own scripts and errors.
- The page can find the CSS that is being tried, in `document.adoptedStyleSheets`. A page that sets that list itself drops it until the next reload.
- The connection has to be made again each time the agent is turned on, because the token is new.
