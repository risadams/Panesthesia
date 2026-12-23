# The streaming proof

- Date: 2026-12-23
- Status: decides [ADR 0002](../adr/0002-panes-are-a-driven-chromium.md). **Streaming stays.**

The question was whether six panes, from 390 to 1920 px wide, meet the performance targets inside the real window ([PLAN.md](../PLAN.md#performance-targets)). They meet three of the four. The fourth, launching, is borderline and has little to do with streaming.

| Target | Result |
|---|---|
| A press shows in every pane in under 100 ms, for 95 of 100 presses | **Met.** Middle 49 ms and 95th 62 ms at normal density, 48 and 77 ms at double. None of 50 was lost |
| Scrolling, 30 frames a second or more in each pane | **Met on long text.** 39 to 44 at normal density, 34 to 36 at double |
| Text as sharp as in Chrome, once settled | **Met, by test and by eye at normal density.** The last picture comes about 270 ms after scrolling stops. Never seen on a real dense screen |
| A usable window in under 2 seconds | **Borderline.** Five launches took 1.7 to 2.5 seconds, and two of them were over |

## How it was measured

The app's own code and page, built for production, in a real window on Windows 11 with a Core i9-11900KF, a GeForce RTX 3090 and a 240 Hz display. The browser was Chrome 159.0.8154.113. The app and its browsers were held to half of the processor's threads, at below-normal priority. The page was laid out 3,040 px wide, so that all six panes were in sight at 50% zoom. Double density was forced through the web view's own setting.

Scrolling was a wheel event to every pane every 16 ms, for 2.5 seconds. A press went to all six panes at once, 200 to 1,500 ms after the last had shown. It was timed until the last of the six had drawn it, plus two display refreshes.

## What it took

Each of these came out of a failed measurement:

- **Capture no more than is shown.** [Half-size pictures](streaming-transport.md) took six panes from about 25 frames a second to 61 as they reach Go.
- **Move at normal density.** Streaming at double density scrolled at 14 to 16 frames a second.
- **Never trust the stream to report every change.** One that lands while a sharp picture is being taken may not be streamed. At first, 11 of 80 presses didn't show in every pane. A sharp picture now always follows the pointer.
- **Ignore the echo.** Taking a sharp picture makes the browser stream one or two pictures that show nothing new, which looked like movement.

## What this doesn't show

- **Many runs of the final version.** It was measured once at each density, with 25 presses each. Four earlier runs at normal density, before the last fixes, scrolled long text at 33 to 39 frames a second.
- **Presses faster than a person makes them.** With 60 to 120 ms between them, the 95th was 205 to 213 ms.
- **Heavy pages in the widest panes.** The picture fixture is too short to keep the two widest panes scrolling, so they drew 0 to 20 frames a second there. The other four drew 36 to 59.
- **Panes at 100% zoom.** Six don't fit in a window at once, and what is out of sight isn't captured.
- **Edge, other computers, macOS and Linux.** The tests pass on all three systems, but nothing was timed there.
- **Typing**, which nothing sends yet. [What a streamed pane can't do](what-a-streamed-pane-cant-do.md) has the rest.
