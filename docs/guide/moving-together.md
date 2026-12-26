# Moving together

Scroll, press, point or type in one pane, and the others do the same. They follow what's on the page and not where it is, so a press on **Order** in the laptop pane presses **Order** in the phone, wherever it ended up there.

## When a pane can't follow

If a pane can't find the same thing, it does nothing and tells you why. It never presses something near it.

| It says | Because |
|---|---|
| Not found at this size | The element isn't on the page at this width |
| Hidden at this size | It's there, and doesn't show. Often it's inside a closed menu |
| Covered at this size | Something lies over it |
| Too close to something else here | A press could land on its neighbour |
| Can't follow into this frame | It's in a frame from another site |

A menu that only exists on phones is the usual case. Open it in a phone pane, and the others stay as they are.

## Let one go its own way

- **One pane:** open its [settings](devices.md) and clear **Moves with the others**.
- **All of them:** clear **Move together** at the top right of the canvas.

## Each pane is a real visitor

What a press does, it does once in every pane. If you send a form with six panes moving together, the site gets it six times. That's harmless on a site you're building, and less so on a live one. Before you send anything that counts, focus on one pane or turn moving together off.

All panes share one browser profile. If you sign in to a site in one, you're signed in to it in all of them. To be signed in as somebody else in one pane, or signed out, give it [a sign-in of its own](devices.md#a-sign-in-of-its-own).
