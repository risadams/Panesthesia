# Privacy policy

*Effective 25 December 2026. Changes to this policy are made in public, in this file's [history](https://github.com/risadams/Panesthesia/commits/main/docs/privacy.md).*

Panesthesia is a desktop browser for people who make websites, made by Ris Adams and its contributors ("we"). It has no accounts, no servers of its own and no telemetry. This policy covers the app, its website, and the places you can reach us. In short: we don't collect personal data, and what you do in the app stays on your computer.

## The app

**What the app sends on its own.** Nothing. It doesn't look for a newer version of itself. A later version may ask GitHub for the newest version number, and you'll be able to turn that off. This policy will say so when it does.

**What it sends because you asked.**

| What | When |
|---|---|
| What the pages in the panes load | Always, as in any browser. Each pane loads the page, so a site sees a visit for each |
| A request to each place a page links to, without your cookies | Only when you press **Follow them** in Check |
| The picture a link to the page shows, and the site's `robots.txt` | When Share is open |

Those requests are between you and the sites, under their policies.

When you open the list under the address, the app also asks the usual ports of your own computer which of them show a page. That never leaves the computer.

**The browser it drives.** The panes are drawn by the Chrome or Edge you already have, in a profile of its own. We turn off what we know it does by itself: signing in, syncing, reporting which pages you open, updating its parts, and downloading machine learning models, even if a page asks for one. It's still Google's or Microsoft's program, and a newer version may do something we haven't seen yet. If you find that it does, [please tell us](https://github.com/risadams/Panesthesia/issues).

**The window itself** is drawn by your system's web view, which is WebView2 on Windows. It comes with the system and follows the system's settings. It only ever shows the app's own page, and none of the sites you open.

**What it doesn't do.** It keeps no usage statistics, sends no crash reports, and has no analytics, advertising or tracking. It makes no calls to AI models. It never reads your everyday browser's profile, and pages can't read your files.

## An agent

If you [let an agent connect](guide/agent.md), it can read the pages that are open, and what it reads goes wherever your agent sends things. That's between you and whoever makes it. Nothing connects until you turn it on, and one press stops it.

## Where it keeps things

On your computer, in a folder of its own:

| System | Folder |
|---|---|
| Windows | `%LocalAppData%\com.risadams.panesthesia` |
| macOS | `~/Library/Application Support/com.risadams.panesthesia` |
| Linux | `~/.local/share/com.risadams.panesthesia` |

It holds the panes, your saved sets, your options, the last ten addresses, those of your tabs, the CSS you're trying, your notes, the pictures of pages that you keep in Compare, the headers you chose to keep for a site, and a browser profile with the cookies and storage of the sites you opened. That profile isn't the one your everyday browser uses, and neither can see the other. What a pane with a [sign-in of its own](guide/devices.md#a-sign-in-of-its-own) stores isn't written there. It's gone when the app closes.

None of it is sent to us. To remove everything, close the app and delete the folder.

## The website

The docs are a static site on GitHub Pages. It sets no cookies and runs no analytics, advertising or tracking scripts, and its fonts come from the site itself. The search runs in your browser, so what you type isn't sent anywhere. GitHub, as the host, receives your IP address and request details and may log them for security. See the [GitHub General Privacy Statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement). We don't have access to those logs.

## When you contact us

Issues, pull requests and security advisories live on GitHub, and what you post there is handled under GitHub's privacy statement. Issues and pull requests are public. A security advisory is private between you and the maintainer until it's published, and we name reporters only if they agree. If you sponsor the project through GitHub Sponsors, GitHub handles the payment. We see what it shows any maintainer, such as your username and tier, unless you sponsor privately.

## Your rights

Because we don't collect personal data, there's nothing of yours for us to look up, correct, export or delete. You can edit or delete what you've posted on GitHub there, or ask GitHub under its privacy statement.

## Questions

Ask in a [GitHub issue](https://github.com/risadams/Panesthesia/issues). For anything you'd rather not post in public, contact the maintainer, Ris Adams, through [their GitHub profile](https://github.com/risadams).
