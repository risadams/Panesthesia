# 0005 — A local MCP server, off until it's turned on

- Status: Accepted
- Date: 2026-12-23

## Context

Git Revenge and Inkling both rule out AI features. Panesthesia is a tool for building sites, and more of that work now goes through a coding agent, which usually can't see what it made. Letting an agent look at every pane is one of this project's main reasons to exist.

It's also the most dangerous part. An agent reads pages, and a page can hold text written to mislead it.

## Decision

- **The app makes no model calls.** It has no keys, no prompts and no provider. An agent the user already runs connects from outside over MCP.
- **Off until the user turns it on**, and it says on screen whenever an agent is connected.
- **This machine only**, on the loopback address, with a token made for each connection and a check on where a request comes from. A page in a pane can't reach it.
- **Permissions in steps:** look; try CSS; press and type; open other sites. Looking and trying CSS are what turning it on allows. Each of the others is asked for.
- **Changes stay in the panes.** The server never writes files. The agent has its own way to do that, under its own rules.
- **Everything is in a log on screen**, with undo for changes and one button that stops the agent.
- **Page text is marked as untrusted** in everything the server returns.

## Consequences

- This departs from the sibling projects' rule on purpose, and is as far as it goes.
- Marking text as untrusted lowers the risk of a misleading page and doesn't remove it. The permissions are what limit the damage.
- The window and the server share one set of actions, so the first cut includes both.
