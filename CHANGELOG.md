# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- A page left just after a press could go without asking about something unsaved, in some panes and not in others. Every pane asks now. (#107)

## [0.1.0] - 2026-12-26

The foundation: one page at every width at once, and tools that look at all of them.

### Added

- Panes of any size, as many as you need, drawn by the Chrome or Edge you already have, in a profile of its own. Arrange them wrapped, in a row or anywhere you like, focus on one, and bring back one you removed. (#6, #19, #49, #54, #128, #131, #160)
- Installers for Windows, macOS and Linux, which also open `panesthesia://` links. They aren't signed yet. (#187)
- Several pages open at once, as tabs. The panes show one of them, and the others use next to nothing. (#159)
- Scrolling, pressing, pointing and typing in one pane happens in all of them, by what is on the page and not by where it is. Any pane can go on its own. (#12, #13, #34, #35)
- Each pane is its own device: its size, density, touch screen, colour scheme, motion and browser name. (#14, #38, #149)
- A pane can ask for more or less contrast, forced colours, less data or nothing seen through, and show the page as it would be printed. (#150)
- A pane can be somewhere else: another language, time zone or place, and laid out from right to left. (#151)
- A pane can be on 4G, 3G or no network at all, with a processor that is slower than yours. (#152)
- Headers that every pane sends to one site, such as the key of a staging site, and to no other. (#153)
- A pane can have a phone's notch, its browser's bars and a keyboard that comes up for a field, and the page is told of each. (#154)
- A pane can keep to a site of its own, on the same page as the others or on one that stays. The live site can be beside the one on this computer. (#155)
- A pane can have a sign-in of its own, so a site can be seen signed in and signed out, or as two people. (#156)
- Phones, tablets and foldables by name, with a field to find one. A foldable opens and folds. (#157)
- A pane can show the page as an installed app. **Share** has its icon as each system cuts it, its splash screen, and what keeps it from being installed. (#158)
- A ruler on each pane that marks where the site's own CSS changes. Press a mark to add a pane there, or drag the end to resize. A pane that scrolls sideways says so. (#50, #55, #57, #58)
- Drop-downs, date pickers, questions and signing in, with back, forward and reload, and copy and paste with the rest of your system. (#22, #23, #24, #32, #33, #39, #40, #41, #42, #44)
- **Build** picks the same element in every pane, says what differs, and tries CSS that you copy or undo. The page's elements are a tree beside it. Changes are there again after a restart. (#61, #62, #68, #72, #73, #74, #121, #126)
- What's picked can be held as hovered, focused, pressed or visited in every pane, while you look at its rules. (#168)
- Write a rule of your own with a selector and a width, and change what an element says, in every pane. Copy, undo and the next start work as for other changes. (#169)
- Pick a colour from any pane and copy it as hex, rgb, hsl or oklch. Pick two for their contrast, and what it's enough for. (#170)
- **Debug** has one console for every pane, what the pages fetch, how fast each one is, and what the site has stored. (#60, #63, #67, #75, #76)
- The console opens objects in every pane at once and marks what differs. It sorts tables, folds groups, keeps a page's colours readable, shows the calls behind an error, and picks an element that a page logged. (#242)
- The console lists names as you type a script, with their values in each pane, and shows what the script comes to if it changes nothing. A script can have several lines, and lines can stay when a page loads again. (#242)
- A pane shows how many errors its page has had, and pressing the number shows them. (#173)
- Network shows the headers of a request and its answer, with cookies and keys covered until you ask. Network and Console can be narrowed by words and by kind. (#171)
- Speed says how long a page takes to answer a press, and names the largest item and what jumped. Press a name to see it outlined in the panes. (#172)
- Change what a site has stored, or add to it, and clear the caches without signing anyone out. Cookies and keys are covered until you ask to see them. (#174)
- The source of a page as it was sent and as it is now, side by side or only what differs, with a field to find something in it. (#175)
- **DevTools**, the browser's own, for one pane at a time. Tools open below the panes or beside them. (#64, #82, #100, #101)
- **Check** lists faint text, small targets, what scrolls sideways, skipped headings, missing names and broken links. It draws them over the page, and shows a page as others see it. (#87, #88, #89, #90, #91, #95, #96, #97)
- Check can look at many pages of a site, from its links, its sitemap or a list, and says once what is wrong on them all. (#164)
- Check watches a pane for a few seconds and says what flashes, how often and where, and what it can't be sure of. (#166)
- Strain the layout: longer words, words run together, wider spacing, larger letters, and no scripts, styles or pictures, until one press puts it all back. (#161)
- Check knows roles, ARIA, ids that lead nowhere and the main part of a page, gives the nearest colour that passes for faint text, and can ask for the stricter contrast. The inspector says what a screen reader is told. (#163)
- Four more ways to see a page: with cataracts, through a tunnel, without the middle, and on a dim screen, each as strong as you like. (#167)
- What lies over what: a mark on everything with a `z-index` or a stacking context, what covers the picked element, and **Depth**, the page pulled apart in sheets. (#165)
- What Check found can be copied as Markdown, one fault or all of them, or saved as a report. (#162)
- **Compare** lays a design over the panes, see-through or as what differs, with guides and a grid of columns. It also keeps a picture of the page in every pane, and marks what differs from it later. (#178, #179)
- **Share** shows how a link to the page looks in eight places, with the tags to add, and saves pictures of whole pages. It also reads the page's structured data and its manifest. (#83, #84, #85, #86, #176)
- A picture of what a pane shows, or of one element, goes to the clipboard. Draw arrows, boxes, words and a blur on it first. (#177)
- One pane or all of them can be recorded as a film. (#180)
- **Agent** lets a coding agent you already use read the panes, check the page and try CSS while you watch. It's off until you turn it on, and asks before it presses or types on a site. (#17, #45, #94, #105)
- Leave a note on any element. An agent can read what you picked and your notes, answer them, and say what's done. (#181)
- An agent can fill in a form with test data, change a pane's settings, wait for something, picture a whole page and follow the links. (#182)
- Forms filled with test data that is right, long and awkward, or full of mistakes. Pages that ask for a file get a sample, never one of yours, and can't download anything. (#117, #122, #129, #133)
- A folder opens as a site without a server, and pages load again when its files change. Local sites with a certificate of their own can be trusted. (#93, #104, #118, #119, #123, #124)
- Saved sets of panes, the last ten addresses, the sites that run on your computer, options, and sizes of your own. The app opens as you left it, and a set can be passed on as a file. (#92, #103, #109, #110, #112, #113, #114, #116, #184, #186)
- Four themes, each light and dark: Ink, Corporate, Phosphor and High Contrast, which holds 7:1. **Look** has them. (#228)
- The app's own text and buttons from 80% to 200%, without a change to what the pages see. Ctrl with the wheel zooms the panes. (#229)
- Every tool opens in one panel, at the right or at the bottom, where you left it. (#230)
- A pane's settings and the inspector are in groups that fold, and say what is set while they are closed. (#231)
- What an agent, a link or a stopped browser asks is a card over the panes, and moves none of them. A pane whose page crashed can be loaded again by itself. (#232)
- One key hides the tools and leaves the panes, and the window can stay above the others. (#185)
- `panesthesia` with an address or a folder opens it, in the window that's there if one is. A `panesthesia://` link does too, and asks first if the site isn't on this computer. (#183)
- **Find a tool**, with Ctrl K, does anything the window can by name. (#51, #56)
- [Docs](https://risadams.github.io/Panesthesia/), with walkthroughs on a practice site that's broken on purpose. (#136, #139)

[Unreleased]: https://github.com/risadams/Panesthesia/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/risadams/Panesthesia/releases/tag/v0.1.0
