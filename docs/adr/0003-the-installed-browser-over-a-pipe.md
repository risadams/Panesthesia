# 0003 — The installed browser, over a pipe

- Status: Accepted
- Date: 2026-12-23

## Context

The panes need a Chromium. It can be the Chrome or Edge already on the machine, or one the app downloads and pins. Go can reach it over a network port on this machine, or over a private pipe that only the two processes hold.

An open DevTools port hands full control of the browser to any program that finds it. On Windows, Go can't pass a child process the numbered files Chromium's pipe option normally expects, but Chromium also accepts pipe handles by value there. The first measurement connected to Chrome 159 and Edge 159 that way.

## Decision

- **Use the installed Chrome, or Edge if there's no Chrome.** A setting names another one.
- **Talk over the pipe.** No DevTools port is ever opened.
- **Use a profile of Panesthesia's own**, in its own data folder.
- **A pinned download may come later**, if browser updates turn out to break things.

## Consequences

- The app stays small, and pages run on the version people have today.
- Behaviour can change when the browser updates. The app says which version it's driving, and CI runs against whatever its machines have.
- A machine with neither browser gets a clear message and nothing else.
- Extensions and sign-ins from the user's everyday browser aren't in the panes.
