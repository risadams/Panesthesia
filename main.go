// Command panesthesia is the Panesthesia desktop browser for building websites.
//
// This file is the Wails layer. The work lives in plain packages under internal/; here they
// are registered as services and nothing else happens, so the shell stays thin and replaceable
// (ADR 0001).
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/risadams/panesthesia/internal/about"
	"github.com/risadams/panesthesia/internal/agent"
	"github.com/risadams/panesthesia/internal/chromium"
	"github.com/risadams/panesthesia/internal/datafolder"
	"github.com/risadams/panesthesia/internal/panes"
	"github.com/risadams/panesthesia/internal/windowplace"
)

// The built frontend. The folder must exist before this package compiles: `wails3 build`
// makes it, and so does `npm run build` in frontend/.
//
//go:embed all:frontend/dist
var assets embed.FS

// The window's icon and the About box's. On Windows the one linked into the program
// (build/windows/icon.ico) comes first, and this is the fallback.
//
//go:embed build/appicon.png
var icon []byte

func init() {
	// Registering these gives the page their types (frontend/bindings).
	application.RegisterEvent[panes.Note]("followed")
	application.RegisterEvent[panes.Ask]("asked")
	application.RegisterEvent[panes.Tip]("tipped")
	application.RegisterEvent[panes.Question]("questioned")
	application.RegisterEvent[panes.Place]("went")
	application.RegisterEvent[panes.Fits]("fitted")
	application.RegisterEvent[panes.Scrolled]("scrolled")
	application.RegisterEvent[panes.Keyboard]("raised")
	application.RegisterEvent[panes.Errors]("logged")
	application.RegisterEvent[panes.Shape]("shaped")
	application.RegisterEvent[panes.Watched]("watched")
	application.RegisterEvent[[]panes.Pane]("arranged")
	application.RegisterEvent[panes.Marks]("marked")
	application.RegisterEvent[int]("changed")
	application.RegisterEvent[int]("grown")
	application.RegisterEvent[panes.Walked]("walked")
	application.RegisterEvent[int]("fetched")
	application.RegisterEvent[bool]("stopped")
	application.RegisterEvent[bool]("ended")
	application.RegisterEvent[bool]("untooled")
	application.RegisterEvent[bool]("wished")
	application.RegisterEvent[[]panes.LeftNote]("noted")
	application.RegisterEvent[agent.State]("agent")
}

func main() {
	folder, err := datafolder.Path()
	if err != nil {
		log.Fatal(err)
	}
	var window *application.WebviewWindow

	var app *application.App
	shown := panes.NewService(chromium.Find, folder, panes.Tell{
		Copied:       func(text string) { app.Clipboard.SetText(text) },
		Asked:        func(ask panes.Ask) { app.Event.Emit("asked", ask) },
		Questioned:   func(question panes.Question) { app.Event.Emit("questioned", question) },
		ChooseFolder: func() (string, error) { return chooseFolder(app, window) },
		ChooseFile:   func() (string, error) { return chooseSets(app, window) },
		Wished:       func() { app.Event.Emit("wished", true) },
		Went:         func(place panes.Place) { app.Event.Emit("went", place) },
		Ended:        func() { app.Event.Emit("ended", true) },
		Stopped:      func() { app.Event.Emit("stopped", true) },
		Tipped:       func(tip panes.Tip) { app.Event.Emit("tipped", tip) },
		Scrolled:     func(now panes.Scrolled) { app.Event.Emit("scrolled", now) },
		Fitted:       func(fits panes.Fits) { app.Event.Emit("fitted", fits) },
		Raised:       func(keyboard panes.Keyboard) { app.Event.Emit("raised", keyboard) },
		Marked:       func(marks panes.Marks) { app.Event.Emit("marked", marks) },
		Arranged:     func(all []panes.Pane) { app.Event.Emit("arranged", all) },
		Watched:      func(watched panes.Watched) { app.Event.Emit("watched", watched) },
		Shaped:       func(shape panes.Shape) { app.Event.Emit("shaped", shape) },
		Walked:       func(one panes.Walked) { app.Event.Emit("walked", one) },
		Fetched:      func(wrong int) { app.Event.Emit("fetched", wrong) },
		Grown:        func(pane int) { app.Event.Emit("grown", pane) },
		Changed:      func(rules int) { app.Event.Emit("changed", rules) },
		Logged:       func(errors panes.Errors) { app.Event.Emit("logged", errors) },
		Linked: func(address string) {
			if err := app.Browser.OpenURL(address); err != nil {
				log.Print("opening a link in the system's browser failed") // Its address isn't for the log.
			}
		},
		Save:     func(name string) (string, error) { return chooseWhere(app, window, name) },
		Untooled: func() { app.Event.Emit("untooled", true) },
		Noted:    func(all []panes.LeftNote) { app.Event.Emit("noted", all) },
		Followed: func(note panes.Note) { app.Event.Emit("followed", note) },
	})
	app = application.New(application.Options{
		Name:        about.Name,
		Description: "A desktop browser that shows a site at every size at once.",
		Icon:        icon,
		Services: []application.Service{
			application.NewService(&about.Service{}),
			// The page collects the panes' pictures from /frames.
			application.NewServiceWithOptions(
				shown,
				application.ServiceOptions{Route: "/frames"},
			),
			application.NewService(agent.NewService(shown, func(state agent.State) { app.Event.Emit("agent", state) })),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		// Only one browser can use a profile at a time, so there is one Panesthesia at a time. A
		// second launch brings the first one's window forward, and opens there what it was asked to.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: about.Identifier,
			OnSecondInstanceLaunch: func(second application.SecondInstanceData) {
				if len(second.Args) > 0 {
					shown.Wants(second.Args[1:], second.WorkingDir)
				}
				if window != nil {
					window.Restore()
					window.Focus()
				}
			},
		},
		Mac: application.MacOptions{
			// Closing the window quits, as it does on Windows and Linux.
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			// Without this the id would be "org.wails.panesthesia". Windows and macOS take
			// theirs from the build assets.
			ApplicationID: about.Identifier,
		},
	})

	if in, err := os.Getwd(); err == nil {
		shown.Wants(os.Args[1:], in)
	}
	if runtime.GOOS == "darwin" { // Elsewhere a link is an argument as well.
		app.Event.OnApplicationEvent(events.Common.ApplicationLaunchedWithUrl, func(event *application.ApplicationEvent) {
			shown.Wants([]string{event.Context().URL()}, "")
		})
	}

	options := application.WebviewWindowOptions{
		Title:  about.Name,
		Width:  usualWidth,
		Height: usualHeight,
		URL:    "/",
	}
	kept := filepath.Join(folder, "window.json")
	was, known := windowplace.Read(kept)
	if known {
		options.InitialPosition = application.WindowXY
		options.X, options.Y, options.Width, options.Height = was.X, was.Y, was.Width, was.Height
	}
	window = app.Window.NewWithOptions(options)
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if known {
			settle(app, window, was)
		}
		follow(window, windowplace.NewKeeper(kept, was, func() (windowplace.Place, bool) { return placeOf(window) }))
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

const usualWidth, usualHeight = 1280, 800

// settle does to a window that opens where it was what can't be done until it's there: it comes back
// to a screen if it was on one that has gone, and is maximised if it was.
func settle(app *application.App, window *application.WebviewWindow, was windowplace.Place) {
	for range 100 {
		if window.Bounds().Width > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	var screens []windowplace.Rect
	for _, screen := range app.Screen.GetAll() {
		screens = append(screens, windowplace.Rect(screen.WorkArea))
	}
	// With no screens to be had there is nothing to go by, and the system knows better.
	if first := app.Screen.GetPrimary(); first != nil && len(screens) > 0 && !windowplace.Reachable(was.Rect, screens) {
		window.SetBounds(application.Rect(windowplace.Middle(windowplace.Rect(first.WorkArea), usualWidth, usualHeight)))
	}
	if was.Maximised {
		window.Maximise()
	}
}

// follow has the window's place kept whenever it changes.
func follow(window *application.WebviewWindow, keeper *windowplace.Keeper) {
	for _, change := range []events.WindowEventType{events.Common.WindowDidMove, events.Common.WindowDidResize} {
		window.OnWindowEvent(change, func(*application.WindowEvent) { keeper.Moved() })
	}
	keeper.Moved()
}

// placeOf returns where the window is, or false if that isn't a place to come back to.
func placeOf(window *application.WebviewWindow) (windowplace.Place, bool) {
	bounds := windowplace.Rect(window.Bounds())
	if bounds.Width == 0 || window.IsMinimised() || window.IsFullscreen() {
		return windowplace.Place{}, false
	}
	return windowplace.Place{Rect: bounds, Maximised: window.IsMaximised()}, true
}

// chooseWhere asks where a file with the name given goes, or which folder several go in if it is empty.
func chooseWhere(app *application.App, window *application.WebviewWindow, name string) (string, error) {
	if name == "" {
		dialog := app.Dialog.OpenFile().CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(true)
		if window != nil {
			dialog.AttachToWindow(window)
		}
		return dialog.PromptForSingleSelection()
	}
	kind := filepath.Ext(name)
	dialog := app.Dialog.SaveFile().SetFilename(name)
	dialog.AddFilter(map[string]string{".png": "PNG picture", ".mp4": "MP4 film", ".webm": "WebM film", ".md": "Markdown", ".json": "Set of panes"}[kind], "*"+kind)
	if window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}

// chooseSets asks for a file that sets were saved to.
func chooseSets(app *application.App, window *application.WebviewWindow) (string, error) {
	dialog := app.Dialog.OpenFile().CanChooseFiles(true).AddFilter("Set of panes", "*.json")
	if window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}

// chooseFolder asks for a folder with the system's own dialog.
func chooseFolder(app *application.App, window *application.WebviewWindow) (string, error) {
	dialog := app.Dialog.OpenFile().CanChooseFiles(false).CanChooseDirectories(true)
	if window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}
