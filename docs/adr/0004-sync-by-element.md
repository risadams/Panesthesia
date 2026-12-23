# 0004 — Sync by element

- Status: Accepted
- Date: 2026-12-23

## Context

Panes move together, but the same page is laid out differently at each width. A press at one position in a phone pane lands on something else in a laptop pane, and the same scroll distance shows different content.

## Decision

- **Presses, hovers and typing are sent to the same element.** The pane that was touched finds the element under the pointer and describes it. The other panes find their own copy and act on that.
- **Scrolling follows content.** The panes line up on the element at the top of the one being scrolled, and on the share of the page scrolled when there's no match.
- **No match, no action.** A pane that can't find the element does nothing and says so. It never presses something near it.
- **Syncing can be turned off**, for one pane or for all.

## Consequences

- A menu that only exists on the phone layout doesn't cause a stray press elsewhere.
- Describing an element so that another pane finds the same one is the hard part. [The syncing proof](../research/syncing-proof.md) tested it on fixture pages with repeated, moved and missing elements, and it held. The note also says what isn't followed.
- A finger that scrolls begins with a press. So what is done in a pane with touch is repeated once the finger is lifted, and only if it tapped or dragged something ([the emulation proof](../research/emulation-proof.md)).
- Whatever a press does is done once in each pane. A form is sent as many times as there are panes.
- Real input goes to the pane that was touched. The others get the same action through the protocol, so a page sees ordinary events in every pane.
