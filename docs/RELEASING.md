# Releasing

How versions and the changelog work, and how a release is made.

## Versions

Panesthesia follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html). The version of a release is its tag, such as `v0.1.0`, and only the maintainer decides when to tag.

There's nothing to bump between releases. Every build is stamped by `scripts/version.mjs`:

- **Before the first release,** a build says `0.1.0-dev`, which `internal/version` holds.
- **After a release,** a build says the version after the latest release tag its commit comes from, as a pre-release. Once `v0.1.0` exists, a build of `main` says `0.1.1-dev`. That's newer than the release, and older than whatever is released next. Tags such as `v0.2.0-rc.1` don't count.
- **A release** is built with its version: `wails3 build VERSION=0.1.0`. The tag's own CI run does that for the installers.

What nothing stamped, such as `go test` or a clone without its tags, says what `internal/version` holds.

## Keeping the changelog

Every PR that changes what people see or do adds a line to `## [Unreleased]` in [CHANGELOG.md](../CHANGELOG.md), under the type it is ([Keep a Changelog 2.0.0](https://keepachangelog.com/en/2.0.0/)): **Added** for new features, **Changed** for changes to how something already works, **Deprecated**, **Removed**, **Fixed** for bugs, **Security** for vulnerabilities. Mark a breaking change with **Breaking:** at the start of its line.

Write for people using the app, not as a commit log, and end the line with the issue and PR numbers. Chores, CI, tests and dependency bumps nobody notices don't get a line. Neither does a fix for something that was never released: mend the line that describes it, if it has to change.

## Cutting a release

1. Make sure `main` is green and the milestone's issues are closed.
2. Update [CHANGELOG.md](../CHANGELOG.md) in a PR. Rename `## [Unreleased]` to `## [X.Y.Z] - YYYY-MM-DD` (the day of the tag), add a fresh empty `## [Unreleased]` above it, and update the links at the bottom. `[Unreleased]` compares `vX.Y.Z...HEAD`. `[X.Y.Z]` compares the previous release with `vX.Y.Z`, and the first release links to its own page. Release candidates don't get their own section: their changes stay under Unreleased until the final release.
3. The maintainer tags it and pushes the tag:

   ```sh
   git tag -a v0.1.0 -m "v0.1.0"
   git push origin v0.1.0
   ```

4. The tag starts a run of [the installers](https://github.com/risadams/Panesthesia/actions/workflows/installers.yml). Once it has passed, fetch what it built:

   ```sh
   gh run list --workflow installers.yml --branch v0.1.0
   gh run download <the run's number> --dir installers
   ```

5. Create the GitHub Release from the tag, with the changelog's section as its text in `notes.md`, and those files attached. Look at the draft, then publish it. A tag with a pre-release suffix is a pre-release.

   ```sh
   gh release create v0.1.0 --verify-tag --draft --title v0.1.0 --notes-file notes.md installers/*/*
   ```

The tag also publishes [the website](https://risadams.github.io/Panesthesia/) again. For a stable release its docs open on that version, built from the tag's `docs/`. `main`'s docs stay the version called Next.

## Not there yet

- **A release that makes itself.** CI builds the installers, and nothing is attached to a release by itself.
- **Signing.** There are no certificates for it. CI builds [the installers](../.github/workflows/installers.yml) unsigned, tries them and keeps them with the run for two weeks, and [the guide](guide/install.md#what-your-system-asks) says what each system asks about them. They take their version from the build. `build/windows/msix`, which nothing uses, still holds its own by hand.
