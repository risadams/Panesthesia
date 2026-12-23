# A first look at streaming six panes

- Date: 2026-12-23
- Status: informs [ADR 0002](../adr/0002-panes-are-a-driven-chromium.md). It isn't the streaming proof.

A throwaway Go program started a browser with no window, over a private pipe, and opened one page in six panes: 390, 430, 768, 1024, 1280 and 1920 px wide. It asked for JPEG frames at quality 85 and timed them as they reached Go.

The machine was Windows 11 with a Core i9-11900KF and a GeForce RTX 3090. The page was 400 plain paragraphs. The browsers were Chrome 159.0.8154.113 and Edge 159.0.4402.78.

| Setup | Scrolling, frames a second in each pane | Press to a frame from all six, middle / 95th | Frame for the 390 px pane |
|---|---|---|---|
| Chrome, density 1 | 27 to 28 | 39 / 48 ms | 390 × 844 |
| Chrome, density 2 emulated | 42 | 33 / 39 ms | 390 × 844 |
| Edge, density 1 | 23 | 38 / 61 ms | 390 × 844 |
| Edge, density 2 emulated | 33 | 36 / 43 ms | 390 × 844 |
| Chrome, whole browser at 2× | 9 to 14 | 88 / 102 ms | 780 × 1688 |
| The same, JPEG quality 60 | 11 to 13 | 96 / 108 ms | 780 × 1688 |

What it shows:

- **The pipe works on Windows** from Go, with Chrome and with Edge.
- **Presses are quick enough** at normal density.
- **Scrolling is under 60 frames a second** in every setup.
- **Emulating density 2 doesn't make frames sharper.** They arrive at normal density, so a pane drawn at full size on a dense display would look soft. Running the whole browser at 2× fixes that and is too slow with six panes.
- **Lower JPEG quality didn't help** at 2×, so encoding quality isn't what limits it.

What it doesn't show:

- **Nothing was drawn.** Getting frames from Go into the window and onto the screen adds time that wasn't measured.
- **One run of each setup**, of 3 to 4 seconds of scrolling and 12 to 25 presses. One press of 150 went unseen in Edge.
- **A plain page.** Pictures, video and animation will be harder.
- **The difference between densities 1 and 2** has no explanation yet. It may be order, since 1 always ran first.

The next thing to try is streaming at normal density while a pane moves, then taking one full-density picture when it settles.
