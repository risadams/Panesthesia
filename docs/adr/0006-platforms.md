# 0006 — Platforms

- Status: Accepted
- Date: 2026-12-23

## Context

Panesthesia is for its maintainer first, on Windows, and may go public later.

## Decision

- **Windows is where it's used and checked by hand.**
- **macOS and Linux build and run the tests in CI from the first commit.** Neither is promised yet.
- **Going public is a later step**, with installers, signing, a docs site and a decision on both of those systems.
- **Nothing may be built that only Windows can do** without a note here saying so.

## Consequences

- Starting the browser differs by system: pipe handles by value on Windows, numbered files elsewhere. Both are tested in CI.
- There are no installers at first. The app is built from source.
