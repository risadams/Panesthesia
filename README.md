<img src="build/icons/tile.svg" width="96" alt="">

# Panesthesia

A desktop browser for people who make websites. It opens your page at every width, side by side, and what you do in one pane happens in all of them.

**[Website](https://risadams.github.io/Panesthesia/)** · **[Docs](https://risadams.github.io/Panesthesia/docs)** · **[Get it](#get-it)**

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/window-dark.webp">
  <img src="docs/img/window-light.webp" alt="The Panesthesia window, with one page in six panes from 390 to 1920 wide. The two phones are outlined because the page scrolls sideways in them">
</picture>

**It's an alpha.** It's made for Windows first. Linux passes the same tests. On macOS it's only built so far, and hasn't been tried by hand.

## What it does

- **[Panes](docs/guide/panes.md)** of any size, as many as you need. They scroll, press and type [together](docs/guide/moving-together.md), and [a ruler](docs/guide/rulers.md) on each marks where your CSS changes.
- **[Build](docs/guide/inspector.md)** finds the same element in every pane and says what differs. Try CSS there, then copy it out.
- **[Debug](docs/guide/debug.md)** has one console, one list of requests and one set of speed measures for all the panes. The browser's own [DevTools](docs/guide/devtools.md) are there too.
- **[Check](docs/guide/check.md)** finds faint text, small targets, broken links and whatever makes a page scroll sideways.
- **[Share](docs/guide/share.md)** shows how a link to your page looks in eight places.
- **[Forms](docs/guide/forms.md)** fill themselves with test data, and take sample files in place of yours.
- **[Agent](docs/guide/agent.md)** lets a coding agent you already use, such as Claude Code, look at the panes and try changes while you watch. It's off until you turn it on.

The window has [four themes](docs/guide/options.md#look), each light and dark, and its text and buttons go from 80% to 200%.

It opens a site on the web, one on your own computer, or [a plain folder](docs/guide/folders.md), and loads it again when you save.

## What it won't do

- **Touch your everyday browser.** It drives the Chrome or Edge you already have, in a profile of its own.
- **Send anything about you.** No account, no telemetry and no cloud service. [Privacy](docs/privacy.md) has the details.
- **Let a page at your files.** Pages can't read them, or download anything.
- **Replace your everyday browser.** It's for making sites, not for reading them.

Some things [aren't built yet](docs/guide/limits.md#not-yet).

## Get it

[The newest release](https://github.com/risadams/Panesthesia/releases/latest) has an installer for Windows, macOS and Linux. They aren't signed yet, so [your system asks about them](docs/guide/install.md#what-your-system-asks). You also need Chrome or Edge.

## Build it

You need Go 1.27.5 or newer, Node 24, and Chrome or Edge.

```sh
git clone https://github.com/risadams/Panesthesia.git
cd Panesthesia
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 build
```

The app is then in `bin`. [Getting it](docs/guide/install.md) says what Linux needs as well, and what to do if the build stops. Then try [the first walkthrough](docs/walkthroughs/find-what-sticks-out.md), on a small site that's broken on purpose.

## Work on it

[CONTRIBUTING.md](CONTRIBUTING.md) has the commands. [The changelog](CHANGELOG.md) says what's new, [the plan](docs/PLAN.md) says where it's going, and [the decisions](docs/adr/) say why it's built this way. Found something wrong? [Open an issue](https://github.com/risadams/Panesthesia/issues).

## License

[Apache-2.0](LICENSE)
