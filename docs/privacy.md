# Privacy

Panesthesia has no account, no telemetry and no cloud service. What you do in it stays on your computer.

## What leaves your computer

| What | When |
|---|---|
| What the pages in the panes load | Always, as in any browser. Each pane loads the page, so a site sees one visit for each |
| Requests to the places a page links to | Only when you press **Follow them** in Check |
| The page's own picture and `robots.txt` | When Share is open |

The app itself sends nothing. When there are releases to look for, it will check for a newer one, and you'll be able to turn that off.

It keeps the browser as quiet. The browser that draws the panes doesn't sign in, doesn't sync and doesn't download machine learning models, even if a page asks for one.

## An agent

If you [let an agent connect](guide/agent.md), it can read the pages that are open, and what it reads goes wherever your agent sends things. That's between you and whoever makes it. Nothing connects until you turn it on, and one press stops it.

## Where it keeps things

In a folder of its own:

| System | Folder |
|---|---|
| Windows | `%LocalAppData%\com.risadams.panesthesia` |
| macOS | `~/Library/Application Support/com.risadams.panesthesia` |
| Linux | `~/.local/share/com.risadams.panesthesia` |

It holds the panes, your saved sets, your options, the CSS you're trying, and a browser profile with the cookies and storage of the sites you opened. That profile isn't the one your everyday browser uses, and neither can see the other.

To remove everything, close the app and delete the folder.

## This website

The search on this site runs in your browser, so what you type isn't sent anywhere. The site has no analytics and sets no cookies. It's served by GitHub Pages, which can see that a page was asked for.
