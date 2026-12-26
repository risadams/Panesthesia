# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

The foundation: one page at every width at once, and tools that look at all of them.

### Added

- Panes of any size, as many as you need, drawn by the Chrome or Edge you already have, in a profile of its own. Arrange them wrapped, in a row or anywhere you like, focus on one, and bring back one you removed. (#6, #19, #49, #54, #128, #131, #160)
- Installers for Windows, macOS and Linux, which also open `panesthesia://` links. They aren't signed yet, and you make them yourself or take them from a CI run. (#187)
- Several pages open at once, as tabs. The panes show one of them, and the others use next to nothing. (#159)
- Scrolling, pressing, pointing and typing in one pane happens in all of them, by what is on the page and not by where it is. Any pane can go on its own. (#12, #13, #34, #35)
- Each pane is its own device: its size, density, touch screen, colour scheme, motion and browser name. (#14, #38, #149)
- A pane can ask for more or less contrast, forced colours, less data or nothing seen through, and show the page as it would be printed. (#150)
- A pane can be somewhere else: another language, time zone or place, and laid out from right to left. (#151)
- A ruler on each pane that marks where the site's own CSS changes. Press a mark to add a pane there, or drag the end to resize. A pane that scrolls sideways says so. (#50, #55, #57, #58)
- Drop-downs, date pickers, questions and signing in, with back, forward and reload, and copy and paste with the rest of your system. (#22, #23, #24, #32, #33, #39, #40, #41, #42, #44)
- **Build** picks the same element in every pane, says what differs, and tries CSS that you copy or undo. The page's elements are a tree beside it. Changes are there again after a restart. (#61, #62, #68, #72, #73, #74, #121, #126)
- **Debug** has one console for every pane, what the pages fetch, how fast each one is, and what the site has stored. (#60, #63, #67, #75, #76)
- **DevTools**, the browser's own, for one pane at a time. Tools open below the panes or beside them. (#64, #82, #100, #101)
- **Check** lists faint text, small targets, what scrolls sideways, skipped headings, missing names and broken links. It draws them over the page, and shows a page as others see it. (#87, #88, #89, #90, #91, #95, #96, #97)
- **Share** shows how a link to the page looks in eight places, with the tags to add, and saves pictures of whole pages. (#83, #84, #85, #86)
- **Agent** lets a coding agent you already use read the panes, check the page and try CSS while you watch. It's off until you turn it on, and asks before it presses or types on a site. (#17, #45, #94, #105)
- Forms filled with test data that is right, long and awkward, or full of mistakes. Pages that ask for a file get a sample, never one of yours, and can't download anything. (#117, #122, #129, #133)
- A folder opens as a site without a server, and pages load again when its files change. Local sites with a certificate of their own can be trusted. (#93, #104, #118, #119, #123, #124)
- Saved sets of panes, the last ten addresses, the sites that run on your computer, options, and sizes of your own. The app opens as you left it, and a set can be passed on as a file. (#92, #103, #109, #110, #112, #113, #114, #116, #184, #186)
- One key hides the tools and leaves the panes, and the window can stay above the others. (#185)
- `panesthesia` with an address or a folder opens it, in the window that's there if one is. A `panesthesia://` link does too, and asks first if the site isn't on this computer. (#183)
- **Find a tool**, with Ctrl K, does anything the window can by name. (#51, #56)
- [Docs](https://risadams.github.io/Panesthesia/), with walkthroughs on a practice site that's broken on purpose. (#136, #139)

[Unreleased]: https://github.com/risadams/Panesthesia/commits/main
