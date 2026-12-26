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

## In the first cut

- It uses the [official MCP library for Go](https://github.com/modelcontextprotocol/go-sdk), because the protocol still changes.
- The tools list the panes, open an address, read, take pictures, try CSS, undo, and list the changes. Pressing and typing aren't offered yet.
- A site is allowed until the agent is stopped, and one that a pane is on already needs no leave.
- CSS that would load anything is refused, because an address can carry what was read to someone else.
- [The proof](../research/agent-proof.md) has what was tried, and what it doesn't cover.

## Since then

- It can press, type and scroll in the panes, add panes and remove those, read the console, list the requests, and run Check.
- Pressing and typing are asked for once for each site, apart from looking. The site is checked again right before each press, because a page can go elsewhere while the question is open.
- Once the agent has pressed or typed anything, a site that a pane is on needs leave like any other, unless a pane was on it before. Otherwise a link would get it a site that it wasn't given.
- The user can take back what was allowed on a site, and the agent then has to ask again.
- Of an address on a site that isn't allowed it only learns the site. What follows a `?` is left out of the list of requests everywhere.
- It can't choose files, answer a page's questions, or remove a pane of the user's.
- The user can show it what is meant, by picking an element or leaving a note on one. What the user wrote is given to it as the user's words, and what the element says as the page's.
- It can fill in a form with test data, which is typing and is asked for as such. It can change a pane's settings, wait for something, picture a whole page and follow links, which are ways of looking. A pane's settings can be undone, as its CSS can.
- It follows no link to a site that it may not look at, because an address can carry what was read to someone else.

## Consequences

- This departs from the sibling projects' rule on purpose, and is as far as it goes.
- Marking text as untrusted lowers the risk of a misleading page and doesn't remove it. The permissions are what limit the damage.
- The window and the server share one set of actions, so the first cut includes both.
