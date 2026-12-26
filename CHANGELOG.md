# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

The foundation: one page at every width at once, and tools that look at all of them.

### Added

- Panes of any size, as many as you need, drawn by the Chrome or Edge you already have, in a profile of its own. Arrange them wrapped or in a row, focus on one, and bring back one you removed. (#6, #19, #49, #54, #128, #131)
- Scrolling, pressing, pointing and typing in one pane happens in all of them, by what is on the page and not by where it is. Any pane can go on its own. (#12, #13, #34, #35)
- Each pane is its own device: its size, density, touch screen, colour scheme, motion and browser name. (#14, #38, #149)
- A pane can ask for more or less contrast, forced colours, less data or nothing seen through, and show the page as it would be printed. (#150)
- A pane can be somewhere else: another language, time zone or place, and laid out from right to left. (#151)
- A ruler on each pane that marks where the site's own CSS changes. Press a mark to add a pane there, or drag the end to resize. A pane that scrolls sideways says so. (#50, #55, #57, #58)
- Drop-downs, date pickers, questions and signing in, with back, forward and reload, and copy and paste with the rest of your system. (#22, #23, #24, #32, #33, #39, #40, #41, #42, #44)
- **Build** picks the same element in every pane, says what differs, and tries CSS that you copy or undo. The page's elements are a tree beside it. Changes are there again after a restart. (#61, #62, #68, #72, #73, #74, #121, #126)
- What's picked can be held as hovered, focused, pressed or visited in every pane, while you look at its rules. (#168)
- Write a rule of your own with a selector and a width, and change what an element says, in every pane. Copy, undo and the next start work as for other changes. (#169)
- Pick a colour from any pane and copy it as hex, rgb, hsl or oklch. Pick two for their contrast, and what it's enough for. (#170)
- **Debug** has one console for every pane, what the pages fetch, how fast each one is, and what the site has stored. (#60, #63, #67, #75, #76)
- A pane shows how many errors its page has had, and pressing the number shows them. (#173)
- Network shows the headers of a request and its answer, with cookies and keys covered until you ask. Network and Console can be narrowed by words and by kind. (#171)
- Speed says how long a page takes to answer a press, and names the largest item and what jumped. Press a name to see it outlined in the panes. (#172)
- Change what a site has stored, or add to it, and clear the caches without signing anyone out. Cookies and keys are covered until you ask to see them. (#174)
- The source of a page as it was sent and as it is now, side by side or only what differs, with a field to find something in it. (#175)
- **DevTools**, the browser's own, for one pane at a time. Tools open below the panes or beside them. (#64, #82, #100, #101)
- **Check** lists faint text, small targets, what scrolls sideways, skipped headings, missing names and broken links. It draws them over the page, and shows a page as others see it. (#87, #88, #89, #90, #91, #95, #96, #97)
- **Share** shows how a link to the page looks in eight places, with the tags to add, and saves pictures of whole pages. (#83, #84, #85, #86)
- **Agent** lets a coding agent you already use read the panes, check the page and try CSS while you watch. It's off until you turn it on, and asks before it presses or types on a site. (#17, #45, #94, #105)
- Forms filled with test data that is right, long and awkward, or full of mistakes. Pages that ask for a file get a sample, never one of yours, and can't download anything. (#117, #122, #129, #133)
- A folder opens as a site without a server, and pages load again when its files change. Local sites with a certificate of their own can be trusted. (#93, #104, #118, #119, #123, #124)
- Saved sets of panes, the last ten addresses, options, and sizes of your own. The app opens as you left it. (#92, #103, #109, #110, #112, #113, #114, #116)
- **Find a tool**, with Ctrl K, does anything the window can by name. (#51, #56)
- [Docs](https://risadams.github.io/Panesthesia/), with walkthroughs on a practice site that's broken on purpose. (#136, #139)

[Unreleased]: https://github.com/risadams/Panesthesia/commits/main
