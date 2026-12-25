# Building it

There are no installers yet, so you build Panesthesia from its source. It's made for Windows first. Linux passes the same tests. On macOS it's only built so far, and hasn't been tried by hand.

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

## Get a newer one

Pull the source and build again. Close the app first, because Windows won't replace a program that's running.

Your panes, sets and options stay as they are. They're in a folder of the app's own, which [Privacy](../privacy.md#where-it-keeps-things) names.

## Take it away

Delete the source folder, and then the app's own folder. Nothing else was put on your computer.
