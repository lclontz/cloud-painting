//go:build windows

// Cloud painting for Windows: the game's single page in its own window, drawn by
// the WebView2 engine that comes with Windows.
package main

import (
	_ "embed"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
)

//go:embed index.html
var page []byte

const (
	title      = "Cloud painting"
	runtimeURL = "https://developer.microsoft.com/microsoft-edge/webview2/#download-section"
	// Runs in the page: F11 and links are handed to the program.
	bridge = `addEventListener('keydown',e=>{if(e.key==='F11'){e.preventDefault();if(!e.repeat)appFullscreen(true)}else if(e.key==='Escape')appFullscreen(false)},true);
addEventListener('click',e=>{const a=e.target.closest&&e.target.closest('a[href^="https:"]');if(a){e.preventDefault();appOpen(a.href)}},true);`
)

var (
	user32       = syscall.NewLazyDLL("user32.dll")
	shell32      = syscall.NewLazyDLL("shell32.dll")
	messageBox   = user32.NewProc("MessageBoxW")
	getStyle     = user32.NewProc("GetWindowLongPtrW")
	setStyle     = user32.NewProc("SetWindowLongPtrW")
	getPlacement = user32.NewProc("GetWindowPlacement")
	setPlacement = user32.NewProc("SetWindowPlacement")
	setPos       = user32.NewProc("SetWindowPos")
	fromWindow   = user32.NewProc("MonitorFromWindow")
	monitorInfo  = user32.NewProc("GetMonitorInfoW")
	systemDPI    = user32.NewProc("GetDpiForSystem")
	metrics      = user32.NewProc("GetSystemMetrics")
	shellExecute = shell32.NewProc("ShellExecuteW")
)

type rect struct{ left, top, right, bottom int32 }
type monitor struct {
	size          uint32
	whole, usable rect
	flags         uint32
}
type placement struct {
	size, flags, show uint32
	min, max          [2]int32
	normal            rect
}

func text(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

// open hands a web address to the person's own browser. Nothing but https is passed on.
func open(address string) {
	if u, err := url.Parse(address); err == nil && u.Scheme == "https" && u.Host != "" {
		shellExecute.Call(0, text("open"), text(u.String()), 0, 0, 1)
	}
}

func ask(message string) bool {
	const yesNo, warning, yes = 0x4, 0x30, 6
	r, _, _ := messageBox.Call(0, text(message), text(title), yesNo|warning)
	return r == yes
}

func fail(message string) {
	messageBox.Call(0, text(message), text(title), 0x10)
	os.Exit(1)
}

type screen struct {
	hwnd   uintptr
	full   bool
	style  uintptr
	before placement
}

// set fills the monitor the window is on, or puts the window back as it was.
func (s *screen) set(full bool) {
	const style, overlapped, frameChanged, keepOrder, keepPlace, keepSize = ^uintptr(15), 0x00CF0000, 0x20, 0x4, 0x2, 0x1
	if full == s.full {
		return
	}
	if full {
		s.before.size = uint32(unsafe.Sizeof(s.before))
		m := monitor{size: uint32(unsafe.Sizeof(monitor{}))}
		h, _, _ := fromWindow.Call(s.hwnd, 2)
		a, _, _ := getPlacement.Call(s.hwnd, uintptr(unsafe.Pointer(&s.before)))
		b, _, _ := monitorInfo.Call(h, uintptr(unsafe.Pointer(&m)))
		if a == 0 || b == 0 {
			return
		}
		s.style, _, _ = getStyle.Call(s.hwnd, style)
		setStyle.Call(s.hwnd, style, s.style&^overlapped)
		r := m.whole
		setPos.Call(s.hwnd, 0, uintptr(r.left), uintptr(r.top), uintptr(r.right-r.left), uintptr(r.bottom-r.top), frameChanged|keepOrder)
	} else {
		setStyle.Call(s.hwnd, style, s.style)
		setPlacement.Call(s.hwnd, uintptr(unsafe.Pointer(&s.before)))
		setPos.Call(s.hwnd, 0, 0, 0, 0, 0, frameChanged|keepOrder|keepPlace|keepSize)
	}
	s.full = full
}

func main() {
	runtime.LockOSThread()

	base, err := os.UserCacheDir() // %LocalAppData%
	if err != nil {
		fail("Windows did not say where to keep the painting: " + err.Error())
	}
	dir := filepath.Join(base, "Cloud painting")
	file := filepath.Join(dir, "index.html")
	// The page lives in a real file at a fixed place, so the browser engine keeps its saved sky between runs.
	if err = os.MkdirAll(dir, 0o755); err == nil {
		err = os.WriteFile(file, page, 0o644)
	}
	if err != nil {
		fail("Could not write the game's files: " + err.Error())
	}

	// Sizes are in real pixels, so allow for the display's scaling and small screens.
	dpi, _, _ := systemDPI.Call()
	if dpi == 0 {
		dpi = 96
	}
	sw, _, _ := metrics.Call(0)
	sh, _, _ := metrics.Call(1)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(dir, "WebView2"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  title,
			Width:  uint(min(1200*dpi/96, sw*9/10)),
			Height: uint(min(780*dpi/96, sh*17/20)),
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		if ask("Cloud painting needs Microsoft Edge WebView2, which comes with Windows 11 and most Windows 10 PCs but could not be started here.\n\nOpen Microsoft's download page?") {
			open(runtimeURL)
		}
		os.Exit(1)
	}
	defer w.Destroy()

	s := &screen{hwnd: uintptr(w.Window())}
	w.Bind("appOpen", func(address string) { open(address) })
	w.Bind("appFullscreen", func(toggle bool) { w.Dispatch(func() { s.set(toggle && !s.full) }) })
	w.Init(bridge)
	// A drive path needs a leading slash to become a file address.
	w.Navigate((&url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(file), "/")}).String())
	w.Run()
}
