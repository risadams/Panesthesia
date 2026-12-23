# Getting six panes to the screen

- Date: 2026-12-23
- Status: informs the streaming proof ([#2](https://github.com/risadams/Panesthesia/issues/2)). It isn't the proof itself.

[The first look](streaming-first-look.md) stopped where pictures reached Go. This one measures the rest of the way: out of Go, into a Wails window, decoded and drawn.

The machine was Windows 11 with a Core i9-11900KF, a GeForce RTX 3090 and a 240 Hz display at normal density. The browser was Chrome 159.0.8154.113 and Wails was v3.1.0, built for production. The six panes were 390, 430, 768, 1024, 1280 and 1920 px wide, sent as JPEG at quality 85. The pages were the fixtures `/text` and `/pictures`, scrolled by a wheel event to every pane every 16 ms, and a page that changes colour when pressed.

## The browser is what limits scrolling

These are pictures a second in each pane as they reach Go, scrolling `/text` for 2.5 seconds, with no window.

| Setup | Pictures a second, narrowest pane to widest |
|---|---|
| Six panes, full size | 28/27/26/25/24/23, then 28/26/24/24/24/23 |
| Six panes, three-quarter size | 54/54/53/52/51/50 |
| **Six panes, half size** | **61/61/62/61/61/61, then 61/61/62/61/62/61** |
| Three panes, full size | 61/61/61 |
| One pane, full size | 61 |
| Six panes, JPEG quality 50 | 32/32/31/30/29/28 |
| Two browsers sharing six panes | 45/36/42/34/37/26 |
| Six browsers, one for each pane | 48/45/42/38/43/28 |
| Six panes, no graphics card | 27/26/28/24/26/27 |

- **What counts is how many pixels are captured.** At half width and height all six panes reach 61, which looks like the browser's own ceiling.
- **More browsers help less than smaller pictures do.** They would also split up cookies and sign-ins.
- **Asking for every fourth picture** gave 15 a second. Holding pages to 60 redraws a second changed nothing that was sent.

So each pane is captured at the size it is shown, in the screen's own pixels, and a pane out of sight isn't captured at all.

## Three ways into the window

Wails can't stream a response on Windows, because it holds each one until it's complete. That left three ways:

- **Requests:** the page asks for whatever is new, and asks again when it has it.
- **A socket** on this computer, with a token.
- **Events:** Wails runs script in the page, with the picture inside as text.

Each ran twice in a mixed order, with half-size pictures. Pictures were counted as drawn over 2 seconds. A press was timed from the page sending it until all six panes had drawn the change, plus two display refreshes, over 30 presses.

| Way | `/text`, drawn a second in each pane | Press to drawn, middle / 95th |
|---|---|---|
| Requests | 41 to 43, then 43 | 30 / 34, then 31 / 35 ms |
| Socket | 56 to 57, then 51 to 52 | 26 / 31, then 27 / 30 ms |
| Events | 28 to 30, then 50 to 52 | 29 / 35, then 29 / 34 ms |

No press was missed. With full-size pictures, requests drew 12 to 15 a second on `/text` and took 66 / 77 ms for a press, and the socket was much the same.

**Requests are used.** They beat the target of 30 a second and 100 ms, open no port, leave the page's content policy as it is, and can't pile up behind a busy window. The socket is the one to try if more speed is needed.

## What this doesn't show

- **Light leaving the screen.** "Drawn" means drawn on the canvas, plus two refreshes.
- **A dense display.** At 2×, a half-size pane needs as many pixels as a full-size one does here, so scrolling could fall back to about 25 a second.
- **`/pictures` in the widest panes.** The page is too short there to keep scrolling. The narrow panes drew 38 to 61 a second.
- **Any other computer**, or macOS and Linux.
