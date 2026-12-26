# Agent: yours, in the panes

If you already use a coding agent, it can work in the panes. It sees the page at every width instead of guessing from your source, and you watch what it does.

Panesthesia has no agent of its own, and never calls a model. It opens a door on your own computer, and your agent walks in. The door is shut until you open it.

## Let one connect

1. Press **Agent** in the rail, then **Let an agent connect**.
2. Copy the command and run it in your project's folder. It's for Claude Code, which finds the panes the next time you start it there. For another agent that speaks MCP over HTTP, use the address with the token as a bearer token.
3. Ask your agent to look at the panes.

The token is new each time you turn this on, so you'll connect again then. If Claude Code says there's one already, run `claude mcp remove panesthesia` first.

## What it can do

| Without asking | Only if you allow it, once for each site |
|---|---|
| Read the pages that are open, and take pictures of the panes or of whole pages | Press and type, and fill in forms with test data |
| Scroll, wait for something, and open pages on the same site | Open a site that no pane is on |
| Add panes, and remove those it added | |
| Change what a pane is, such as its size or its language, and undo that | |
| Read the console, the list of requests and what Check finds | |
| Follow the links to sites that it may look at | |
| Try CSS, and undo its own | |
| See what you've picked, and read and answer your notes | |

It can't change a file from here, choose files for a page, answer a page's questions, or remove a pane of yours. CSS that would load something from elsewhere is refused.

![The Agent panel, with what Claude Code did and a change it is trying](../img/agent-light.webp#gh-light-mode-only)
![The Agent panel, with what Claude Code did and a change it is trying](../img/agent-dark.webp#gh-dark-mode-only)

## Show it what you mean

Describing an element takes a while, and an agent can still guess wrong. So point at it:

- **Pick it** in [the inspector](inspector.md) and say "the one I picked". The agent gets the element, its size in each pane, and your site's CSS rules for it with file and line.
- **Leave a note** on it, or on several, and ask the agent to go through your notes. Its answers appear under them, and it says which are done.

## Stay in charge

![A card over the panes, asking whether Claude Code may press and type on the kite shop](../img/ask-light.webp#gh-light-mode-only)
![A card over the panes, asking whether Claude Code may press and type on the kite shop](../img/ask-dark.webp#gh-dark-mode-only)

- **It asks first.** A card over the panes says what it wants to do, and on which site.
- **What it did** lists everything, as it happens.
- **Keep** and **Undo** settle each piece of CSS it tries and each pane it changes. It can see your answer. A setting you've changed yourself since then stays as you have it.
- **Take back** ends what you allowed on a site.
- **Stop the agent** shuts the door. It's in the strip at the bottom too.

## Before you use it on a site that isn't yours

A page can hold words that are meant to mislead an agent. Everything it reads here is marked as coming from a page, and that helps without being certain. Allowing it to press and type on a site lets it do whatever you could do there. So turn this on for sites you trust, and allow only what the work needs.
