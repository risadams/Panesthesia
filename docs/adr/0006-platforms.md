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

## Amended on 2026-12-26: installers, without a release

CI builds an installer for Windows, a disk image for macOS and a deb and an rpm for Linux ([#187](https://github.com/risadams/Panesthesia/issues/187)). It installs the Windows one and the deb on its own machines and takes them away again, looks into the other two, and keeps all of them for two weeks.

- **They aren't signed**, and nothing is released by it. The workflow has no secrets and may only read the repository. Signing waits for certificates.
- **A release tag builds them too,** with the release's version in them. The maintainer attaches them to the release by hand.
- **The Windows one is for one user.** It needs no administrator, and neither does the link scheme that it registers.
- **It takes away only what it installed.** Wails' own would empty the whole folder, which may be one that somebody chose.
- **There is no AppImage.** Making one runs a program that is fetched from the web without a version.
