# 0002 — The panes are a driven Chromium

- Status: Accepted, and confirmed by [the streaming proof](../research/streaming-proof.md) on 2026-12-23
- Date: 2026-12-23

## Context

Each pane has to be a real page with its own size, touch, colour scheme and user agent. Chromium offers all of that through its DevTools protocol. Three ways to get it into the window were weighed:

- **Drive a separate Chromium and stream it.** Go starts a browser with no window, sets up a page for each pane, receives frames and sends input. It works the same on every system and keeps the Go backend. The risk is that a streamed pane feels slow or looks soft.
- **Electron.** Embedded Chromium views, with nothing to stream. It's the proven way to build this kind of app. It gives up the Go backend and most of what's shared with the sibling projects.
- **Native WebView2 views placed inside the Wails window.** Sharp and small, but the hosting code would be ours to write, and macOS would have no equal.

A [first measurement](../research/streaming-first-look.md) with six panes found that a press reaches a frame from all six in about 40 ms, and that scrolling runs at 23 to 42 frames a second. It also found that frames arrive at normal density even when the page is emulated at 2×. Running the whole browser at 2× gives sharp frames and cuts scrolling to about 13 frames a second.

## Decision

- **Stream a separate Chromium.** One browser, one page for each pane.
- **Move at normal density, settle sharp.** Frames stream at 1× while a pane is changing. Once it's still, one full-density picture replaces the last frame. The streaming proof tests this before anything is built on it.
- **Electron is the fallback.** If the proof misses its targets, the panes and the shell move there.

## Consequences

- Emulation doesn't depend on the system's own web view.
- A pane is a picture. Text selection, drop-downs, context menus and typing in other scripts all need work that a real view would give for free. The proof has to list which of them fail.
- Screen readers can't read a streamed page. The plan's frontend section says what the app does about it.
- The browser draws drop-downs, pickers and tooltips outside the page, so they are never in the picture, and the window has to draw its own ([what a streamed pane can't do](../research/what-a-streamed-pane-cant-do.md)).
