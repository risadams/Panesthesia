# Building it

There is no release yet, so you build Panesthesia from its source, or [make an installer](#make-an-installer) for it. It's made for Windows first. Linux passes the same tests. On macOS it's only built so far, and hasn't been tried by hand.

## What you need

| | |
|---|---|
| Go | 1.27.5 or newer |
| Node | 24 |
| Chrome or Edge | Already installed. Panesthesia uses it to draw the panes |
| On Linux | GTK 4 and WebKitGTK 6.0, with their headers |

## Build it

1. Get the source.

   ```sh
   git clone https://github.com/risadams/Panesthesia.git
   cd Panesthesia
   ```

2. Install the Wails command, at the version the project is pinned to. The build refuses any other.

   ```sh
   go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
   ```

3. Build it.

   ```sh
   wails3 build
   ```

The app is `bin/panesthesia`, or `bin\panesthesia.exe` on Windows. If the build stops, `wails3 doctor` says what your system still needs.

On Windows, `./run-dev.ps1` does all of this after the first step: it checks the tools, builds and starts the app. Add `-Restart` to close a running copy first.

## Make an installer

An installer puts the app where your system keeps its apps, and has [`panesthesia://` links](opening.md#from-a-link) open in it. This makes one for the system you're on:

```sh
wails3 task installer
```

| | It makes, in `bin` | It needs |
|---|---|---|
| Windows | `panesthesia-amd64-installer.exe`, for you alone, so it needs no administrator | [NSIS](https://nsis.sourceforge.io), with `makensis` on your path |
| macOS | `panesthesia.dmg`, for both kinds of Mac | |
| Linux | `panesthesia.deb` and `panesthesia.rpm` | |

The same are built on GitHub for each change to how the app is built. Whoever is signed in there finds them at the end of [a run](https://github.com/risadams/Panesthesia/actions/workflows/installers.yml), for two weeks.

### What your system asks

The installers aren't signed yet, so your system can't tell who made them. One that you built yourself opens without a question. For one that you downloaded:

- **Windows** may say that it protected your PC. **More info** shows a button to run it anyway. Where Smart App Control is on, there's no such button and it won't run.
- **macOS** says that it can't check the app. Close that, then go to **Privacy & Security** in System Settings, and press **Open Anyway** there.
- **Linux** may say that the package comes from no known source, and asks for your password as it does for any package.

Only go on if you know where the file came from.

## Get a newer one

Pull the source and build again. Close the app first, because Windows won't replace a program that's running.

Your panes, sets and options stay as they are. They're in a folder of the app's own, which [Privacy](../privacy.md#where-it-keeps-things) names.

## Take it away

Delete the source folder, and then the app's own folder. Nothing else was put on your computer.

If you installed it, take it away as you would any other app. That leaves the app's own folder, with your panes and sets, for you to delete.
