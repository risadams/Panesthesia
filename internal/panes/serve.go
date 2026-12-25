package panes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// served is the folders that were opened as sites, each with an address of its own. It has the same one
// at the next launch, so that whatever kept it, such as a set, still leads there.
type served struct {
	path string // Of the file that says which folder has which port.

	mu    sync.Mutex
	all   []servedFolder // The latest first. Nil until it is read.
	going map[string]func()
}

type servedFolder struct {
	Folder string `json:"folder"`
	Port   int    `json:"port"`
}

const mostServed = 30

// read has the folders be those in the file, if there are any. f.mu is held.
func (f *served) read() {
	if f.all != nil {
		return
	}
	f.all, f.going = []servedFolder{}, map[string]func(){}
	written, err := os.ReadFile(f.path)
	if err != nil || json.Unmarshal(written, &f.all) != nil {
		return
	}
	f.all = slices.DeleteFunc(f.all, func(one servedFolder) bool {
		return !filepath.IsAbs(one.Folder) || one.Port < 1024 || one.Port > 65535
	})
}

// serve has a folder be a site, and returns its port.
func (f *served) serve(folder string) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.read()
	at := slices.IndexFunc(f.all, func(one servedFolder) bool { return one.Folder == folder })
	if at >= 0 && f.going[folder] != nil {
		return f.all[at].Port, nil
	}
	if about, err := os.Stat(folder); err != nil || !about.IsDir() {
		return 0, fmt.Errorf("there is no folder at %s", folder)
	}
	var listener net.Listener
	var err error
	if at >= 0 {
		listener, _ = net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(f.all[at].Port)))
	}
	if listener == nil { // It has had none, or something else has it now.
		if listener, err = net.Listen("tcp4", "127.0.0.1:0"); err != nil {
			return 0, errors.New("this computer has no address left for the folder")
		}
	}
	port := listener.Addr().(*net.TCPAddr).Port
	server := &http.Server{Handler: folderSite{folder, listener.Addr().String()}, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: time.Minute}
	go func() { _ = server.Serve(listener) }() // Until it is closed.
	f.going[folder] = func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if server.Shutdown(ctx) != nil { // Something is being sent still.
			_ = server.Close()
		}
		_ = listener.Close() // The server knows of it only once it has begun.
	}
	f.all = slices.DeleteFunc(f.all, func(one servedFolder) bool { return one.Folder == folder || one.Port == port })
	f.all = slices.Insert(f.all, 0, servedFolder{folder, port})
	f.all = f.all[:min(len(f.all), mostServed)]
	if err := writeWhole(f.path, f.all); err != nil {
		log.Print("keeping which address a folder has failed") // It has another at the next launch, then.
	}
	return port, nil
}

// again has the folder that an address is of be served, if it isn't yet, and returns the address as it is
// then. Any other address stays what it is.
func (f *served) again(address string) (string, error) {
	at, err := url.Parse(address)
	if err != nil || at.Scheme != "http" || at.Hostname() != "127.0.0.1" {
		return address, nil //nolint:nilerr // The browser says what is wrong with it.
	}
	f.mu.Lock()
	f.read()
	i := slices.IndexFunc(f.all, func(one servedFolder) bool { return strconv.Itoa(one.Port) == at.Port() })
	if i < 0 {
		f.mu.Unlock()
		return address, nil
	}
	folder := f.all[i].Folder
	f.mu.Unlock()
	port, err := f.serve(folder)
	if err != nil {
		return "", err
	}
	at.Host = net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	return at.String(), nil
}

// ask returns what a folder that is a site now has at an address, or false if the address is of no such
// folder. The browser can't be asked: its page for that is of no site, and a folder turns away what comes
// from another.
func (f *served) ask(ctx context.Context, address string, most int) (data []byte, status int, is bool) {
	at := web(address)
	if at == nil || at.Scheme != "http" || at.Hostname() != "127.0.0.1" {
		return nil, 0, false
	}
	f.mu.Lock()
	is = slices.ContainsFunc(f.all, func(one servedFolder) bool { return strconv.Itoa(one.Port) == at.Port() && f.going[one.Folder] != nil })
	f.mu.Unlock()
	if !is {
		return nil, 0, false
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, 0, true
	}
	answer, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Do(request)
	if err != nil {
		return nil, 0, true
	}
	defer func() { _ = answer.Body.Close() }()
	// One more than fits tells a file that is too large.
	data, _ = io.ReadAll(io.LimitReader(answer.Body, int64(most)+1))
	return data, answer.StatusCode, true
}

func (f *served) close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, stop := range f.going {
		stop()
	}
	f.going = map[string]func(){}
}

// folderSite answers with the files of a folder, and with nothing outside it, wherever a link in it leads.
type folderSite struct {
	folder, host string
}

// What a system says of its types is another thing on each, and on Windows any program can change it.
var fileTypes = map[string]string{
	".html": "text/html", ".htm": "text/html", ".css": "text/css", ".js": "text/javascript", ".mjs": "text/javascript",
	".json": "application/json", ".map": "application/json", ".webmanifest": "application/manifest+json", ".xml": "text/xml", ".txt": "text/plain", ".md": "text/plain", ".csv": "text/csv",
	".svg": "image/svg+xml", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp", ".avif": "image/avif", ".ico": "image/x-icon",
	".woff": "font/woff", ".woff2": "font/woff2", ".ttf": "font/ttf", ".otf": "font/otf", ".wasm": "application/wasm",
	".mp4": "video/mp4", ".webm": "video/webm", ".mp3": "audio/mpeg", ".wav": "audio/wav", ".ogg": "audio/ogg", ".pdf": "application/pdf",
}

func typeOf(name string) string {
	ending := strings.ToLower(path.Ext(name))
	kind := fileTypes[ending]
	if kind == "" {
		kind = mime.TypeByExtension(ending)
	}
	if kind == "" {
		return "application/octet-stream"
	}
	if strings.HasPrefix(kind, "text/") && !strings.Contains(kind, "charset") {
		kind += "; charset=utf-8"
	}
	return kind
}

func (f folderSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	no := func(status int, why string) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(status)
		_, _ = fmt.Fprintln(w, why)
	}
	const missing = "There is no such file in this folder."
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	switch {
	// Another name for this computer is how a site elsewhere would get at the files.
	case r.Host != f.host:
		no(http.StatusForbidden, "This folder has another address.")
		return
	case r.Header.Get("Sec-Fetch-Site") == "cross-site" && r.Header.Get("Sec-Fetch-Mode") != "navigate":
		no(http.StatusForbidden, "Another site can't use the files of this folder.")
		return
	case r.Method != http.MethodGet && r.Method != http.MethodHead:
		w.Header().Set("Allow", "GET, HEAD")
		no(http.StatusMethodNotAllowed, "This is a folder of files, so nothing in it can take what a form sends.")
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	// Such files are for tools, and may hold passwords.
	if slices.ContainsFunc(strings.Split(name, "/"), func(part string) bool {
		return strings.HasPrefix(part, ".") && part != ".well-known"
	}) {
		no(http.StatusNotFound, missing)
		return
	}
	if name == "" {
		name = "."
	}
	// It isn't kept open, because a build may remove the whole folder and make it anew.
	if root, err := os.OpenRoot(f.folder); err == nil {
		defer func() { _ = root.Close() }()
		about, err := root.Stat(name)
		switch {
		case err == nil && about.IsDir():
			if !strings.HasSuffix(r.URL.Path, "/") { // Or its page's own links would lead elsewhere.
				to := url.URL{Path: "/" + name + "/", RawQuery: r.URL.RawQuery}
				http.Redirect(w, r, to.String(), http.StatusFound)
				return
			}
			name = path.Join(name, "index.html")
		case err != nil && path.Ext(name) == "":
			name += ".html" // As most places that sites are put on have it.
		}
		if send(w, r, root, name) {
			return
		}
	}
	if name == "favicon.ico" { // The browser asks by itself, so its absence is no fault of the page's.
		w.WriteHeader(http.StatusNoContent)
		return
	}
	no(http.StatusNotFound, missing)
}

func send(w http.ResponseWriter, r *http.Request, from *os.Root, name string) bool {
	file, err := from.Open(name)
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	about, err := file.Stat()
	if err != nil || !about.Mode().IsRegular() {
		return false
	}
	w.Header().Set("Content-Type", typeOf(name))
	http.ServeContent(w, r, "", about.ModTime(), file)
	return true
}

// onDisk tells an address from a folder or a page of one, as someone types or pastes it, and returns the
// folder and the page's name in it.
func onDisk(typed string) (folder, page string, is bool) {
	typed = strings.Trim(strings.TrimSpace(typed), `"`) // Windows copies a path with them.
	if at, err := url.Parse(typed); err == nil && at.Scheme == "file" && (at.Host == "" || at.Host == "localhost") {
		typed = at.Path
		if runtime.GOOS == "windows" {
			typed = strings.TrimPrefix(typed, "/")
		}
	}
	if !filepath.IsAbs(typed) || strings.HasPrefix(typed, "//") { // That begins an address without its scheme.
		return "", "", false
	}
	typed = filepath.Clean(typed)
	if ending := strings.ToLower(filepath.Ext(typed)); ending == ".html" || ending == ".htm" {
		if about, err := os.Stat(typed); err != nil || !about.IsDir() {
			return filepath.Dir(typed), filepath.Base(typed), true
		}
	}
	return typed, "", true
}

// OpenFolder asks for a folder, and opens it in the panes as OpenPath does. It returns nothing if none was
// chosen.
func (s *Service) OpenFolder(ctx context.Context) (string, error) {
	chosen, err := s.tell.ChooseFolder()
	if err != nil || chosen == "" {
		return "", err
	}
	return s.Open(ctx, chosen)
}

// openPath opens a folder as if a server showed it, and loads the panes again when something in it
// changes. Without a page's name it is the one that a server would show, or else the first there is.
func (s *Service) openPath(ctx context.Context, folder, page string) (string, error) {
	about, err := os.Stat(folder)
	if err != nil || !about.IsDir() {
		return "", fmt.Errorf("there is no folder at %s", folder)
	}
	// It would be all that someone has.
	if home, err := os.UserHomeDir(); filepath.Dir(folder) == folder || err == nil && within(home, folder) {
		return "", errors.New("that folder holds much more than a site. Choose the one that only holds the site")
	}
	if page == "" {
		if page, err = firstPage(folder); err != nil {
			return "", err
		}
	} else if _, err := os.Stat(filepath.Join(folder, page)); err != nil {
		return "", fmt.Errorf("there is no %s in that folder", page)
	}
	if _, err := s.watchFolder(ctx, folder); err != nil {
		return "", err
	}
	port, err := s.served.serve(folder)
	if err != nil {
		return "", err
	}
	if page == "index.html" {
		page = ""
	}
	at := url.URL{Scheme: "http", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), Path: "/" + page}
	return s.goTo(ctx, at.String())
}

// within says whether a path is in a folder, or is that folder.
func within(path, folder string) bool {
	between, err := filepath.Rel(folder, path)
	return err == nil && filepath.IsLocal(between)
}

func firstPage(folder string) (string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return "", errors.New("that folder can't be read")
	}
	first := ""
	for _, entry := range entries { // They come by name.
		name := entry.Name()
		if entry.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		if name == "index.html" {
			return name, nil
		}
		if ending := strings.ToLower(filepath.Ext(name)); first == "" && (ending == ".html" || ending == ".htm") {
			first = name
		}
	}
	if first == "" {
		return "", errors.New("there is no page in that folder. If its site is built first, choose the folder that it is built in")
	}
	return first, nil
}
