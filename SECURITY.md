# Security policy

## Supported versions

Only the newest release is supported. Fixes go into `main`, and then into the next release. To have one sooner, [build the newest source](docs/guide/install.md#build-it).

## Reporting a vulnerability

Please report it privately through [GitHub's security advisories](https://github.com/risadams/Panesthesia/security/advisories/new), and not in a public issue or pull request. If you can't use that form, contact the maintainer, Ris Adams, through [their GitHub profile](https://github.com/risadams). Say that it's a security report, without the details.

Include the version at the bottom right of the window, or the commit you built, with your operating system, your browser and its version, and the steps to see it. A proof of concept helps, but isn't required.

## What happens next

1. **An answer within 7 days**, saying whether it can be reproduced and what's needed from you.
2. **A fix**, worked on in private. The aim is within 90 days of the report, and sooner for something easy to exploit. You'll hear if it takes longer.
3. **Disclosure** once it's fixed, on a date agreed with you. If 90 days pass without a fix, you're free to disclose.
4. **Credit** in the advisory, under the name you choose, unless you'd rather not be named.

One person maintains Panesthesia, and there's no bug bounty.

## What matters most

The pages in the panes are untrusted. A report matters most where one gets further than a page should:

- **Out of its pane:** a page that reaches the app's own window or its Go code, or drives the browser.
- **To your files:** a page that reads one, or that puts one anywhere but the folder where refused downloads are cleared away.
- **To the agent's server:** a page, another computer or another program that uses it without the token, or an agent that gets past a question it has to ask ([ADR 0005](docs/adr/0005-a-local-mcp-server.md)).
- **To an opened folder:** another computer that reads it, or a page that reads a hidden file or one outside it.
- **To your everyday browser:** anything in Panesthesia that reads or changes its profile.
- **By a link:** a `panesthesia://` link that does more than open a web address, or that opens one that isn't on your computer without you saying so.
- **Past a certificate:** a site that opens with one that isn't trusted, without you saying so.

Reports about what's in this repository are welcome too: the build, the workflows and the website.

## Out of scope

- Vulnerabilities in Chrome, Edge, WebView2, WebKit or a dependency. Report those to that project. Say so here too if Panesthesia makes them worse.
- An agent that you connected and that a page misled, within what you allowed it. That risk is known, and [the docs](docs/guide/agent.md) describe it.
- Anything that needs an attacker to control your account on the computer already.
- [What the app doesn't do on purpose](docs/guide/limits.md), such as warning you of dangerous sites.
