package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"raidiq/internal/companion"
)

// A small native status window, so it is obvious that the companion is
// running and what it is doing. Closing it hides it; the program keeps
// running in the tray until Quit.

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	pRegisterClassEx   = user32.NewProc("RegisterClassExW")
	pCreateWindowEx    = user32.NewProc("CreateWindowExW")
	pDefWindowProc     = user32.NewProc("DefWindowProcW")
	pShowWindow        = user32.NewProc("ShowWindow")
	pGetMessage        = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessage   = user32.NewProc("DispatchMessageW")
	pIsDialogMessage   = user32.NewProc("IsDialogMessageW")
	pInitCommonControl = windows.NewLazySystemDLL("comctl32.dll").NewProc("InitCommonControlsEx")
	pSetWindowText     = user32.NewProc("SetWindowTextW")
	pSendMessage       = user32.NewProc("SendMessageW")
	pLoadCursor        = user32.NewProc("LoadCursorW")
	pLoadImage         = user32.NewProc("LoadImageW")
	pSetForeground     = user32.NewProc("SetForegroundWindow")
	pFindWindow        = user32.NewProc("FindWindowW")
	pMessageBox        = user32.NewProc("MessageBoxW")
	pGetDpiForSystem   = user32.NewProc("GetDpiForSystem")
	pSetProcessDPIAwar = user32.NewProc("SetProcessDPIAware")
	pAdjustWindowRect  = user32.NewProc("AdjustWindowRectEx")
	pGetSystemMetrics  = user32.NewProc("GetSystemMetrics")
	pCreateFont        = gdi32.NewProc("CreateFontW")
	pGetModuleHandle   = kernel32.NewProc("GetModuleHandleW")
	pShellNotifyIcon   = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
)

const (
	windowClass = "RaidIQCompanionWindow"
	windowTitle = "Vetus Et Forte - Raid IQ"

	wmClose, wmCommand, wmSetFont                     = 0x0010, 0x0111, 0x0030
	wsOverlapped, wsCaption, wsSysMenu, wsMinimizeBox = 0x00000000, 0x00C00000, 0x00080000, 0x00020000
	wsChild, wsVisible, wsTabStop                     = 0x40000000, 0x10000000, 0x00010000
	swHide, swShowNormal, swShowNoActivate            = 0, 1, 4
	colorBtnFace                                      = 15
)

// Button ids.
const (
	cmdCheck = 101 + iota
	cmdPause // the Sync guild now button (the id of the old Pause button)
	cmdInstall
	cmdFolder
	cmdHide
	cmdQuit
	cmdJoin
	cmdNotes
)

type wndClassEx struct {
	Size, Style        uint32
	WndProc            uintptr
	ClsExtra, WndExtra int32
	Instance           windows.Handle
	Icon, Cursor       windows.Handle
	Background         windows.Handle
	MenuName           *uint16
	ClassName          *uint16
	IconSm             windows.Handle
}

type winMsg struct {
	Hwnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type statusWindow struct {
	hwnd                     uintptr
	hIcon                    uintptr
	noteMu                   sync.Mutex
	noteSeq                  int
	bar                      uintptr
	values                   []uintptr
	badge                    *badge
	banner                   uintptr
	bannerBrush, bannerColor map[string]uintptr
	bannerKind               string
	bannerText               string
	badgePos                 string
	sim, boldFont, invite    uintptr
	font                     uintptr
	th                       *theme
	gold, dim                map[uintptr]bool   // label statics and quiet statics; written only while the window is built
	labels                   map[uintptr]string // button texts, fixed when the window is built
	simMode                  int                // simSimulate, simStop, simUpdate or simUpdating
	simText                  string             // the button text while updating
	onCommand                func(id int)
	mu                       sync.Mutex
	last                     []string
	notes                    notesWindow
}

var rowNames = []string{"Now:", "Game folder:", "Addon:", "Game:", "Saved snapshot:", "Results:", "Engines:", "Guild:", "Version:"}

func utf16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

// messageBox shows a blocking message; used for start-up failures, which would otherwise be invisible.
func messageBox(text string, isError bool) {
	flags := uintptr(0x40) // information
	if isError {
		flags = 0x10
	}
	pMessageBox.Call(0, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(windowTitle))), flags)
}

// showExisting brings the window of an already running companion to the front.
func showExisting() bool {
	h, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(utf16(windowClass))), 0)
	if h == 0 {
		return false
	}
	pShowWindow.Call(h, swShowNormal)
	pSetForeground.Call(h)
	return true
}

// newStatusWindow creates the window on its own thread and returns once it exists.
func newStatusWindow(onCommand func(id int), badgePos string) *statusWindow {
	w := &statusWindow{onCommand: onCommand, badgePos: badgePos, gold: map[uintptr]bool{}, dim: map[uintptr]bool{}, labels: map[uintptr]string{}, bannerBrush: map[string]uintptr{}, bannerColor: map[string]uintptr{}, last: make([]string, len(rowNames))}
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		w.create()
		close(ready)
		var m winMsg
		for {
			r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if ok, _, _ := pIsDialogMessage.Call(w.hwnd, uintptr(unsafe.Pointer(&m))); ok != 0 {
				continue
			}
			if ok, _, _ := pIsDialogMessage.Call(w.notes.hwnd, uintptr(unsafe.Pointer(&m))); ok != 0 {
				continue
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	<-ready
	return w
}

func (w *statusWindow) create() {
	pSetProcessDPIAwar.Call()
	dpi := uintptr(96)
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d != 0 {
			dpi = d
		}
	}
	px := func(v int) uintptr { return uintptr(v * int(dpi) / 96) }
	inst, _, _ := pGetModuleHandle.Call(0)
	cursor, _, _ := pLoadCursor.Call(0, 32512)
	var hIcon uintptr
	if f := filepath.Join(os.TempDir(), "raidiq-companion.ico"); os.WriteFile(f, icon(), 0o644) == nil {
		hIcon, _, _ = pLoadImage.Call(0, uintptr(unsafe.Pointer(utf16(f))), 1, 0, 0, 0x10|0x40)
	}
	w.hIcon = hIcon
	w.th = newTheme()
	wc := wndClassEx{WndProc: syscall.NewCallback(w.proc), Instance: windows.Handle(inst), Cursor: windows.Handle(cursor),
		Icon: windows.Handle(hIcon), IconSm: windows.Handle(hIcon), Background: windows.Handle(w.th.back), ClassName: utf16(windowClass)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	const clientW, clientH = 800, 498
	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox | 0x02000000) // WS_CLIPCHILDREN: the window never paints over its controls
	rect := [4]int32{0, 0, int32(px(clientW)), int32(px(clientH))}
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&rect)), style, 0, 0)
	width, height := uintptr(rect[2]-rect[0]), uintptr(rect[3]-rect[1])
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	w.hwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16(windowClass))), uintptr(unsafe.Pointer(utf16(windowTitle))),
		style, (sw-width)/2, (sh-height)/3, width, height, 0, 0, inst, 0)

	darkTitleBar(w.hwnd)
	font, _, _ := pCreateFont.Call(uintptr(-int32(px(15))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	bold, _, _ := pCreateFont.Call(uintptr(-int32(px(15))), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	child := func(class, text string, extra uintptr, x, y, cw, ch int, id int, f uintptr) uintptr {
		if class == "BUTTON" {
			extra |= 0xB // BS_OWNERDRAW: every button is painted in the theme
		}
		h, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16(class))), uintptr(unsafe.Pointer(utf16(text))),
			wsChild|wsVisible|extra, px(x), px(y), px(cw), px(ch), w.hwnd, uintptr(id), inst, 0)
		pSendMessage.Call(h, wmSetFont, f, 1)
		if class == "BUTTON" {
			w.labels[h] = text
		}
		return h
	}
	y := 14
	title, _, _ := pCreateFont.Call(uintptr(-int32(px(20))), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	w.gold[child("STATIC", "Vetus Et Forte", 0, 16, y-4, 150, 28, 0, title)] = true
	w.dim[child("STATIC", "Raid IQ companion is running", 0, 172, y+3, 400, 22, 0, font)] = true
	w.font = font
	y += 30
	// What to do now, in words and in colour. SS_CENTER | SS_CENTERIMAGE.
	w.banner = child("STATIC", "", 0x1|0x200, 16, y, 768, 30, 0, bold)
	for kind, c := range map[string]uintptr{"ok": rgb(0, 118, 56), "action": rgb(160, 80, 0), "working": rgb(0, 90, 165), "problem": rgb(180, 35, 35)} {
		br, _, _ := pCreateSolidBr.Call(c)
		w.bannerBrush[kind], w.bannerColor[kind] = br, c
	}
	y += 40
	for _, name := range rowNames {
		w.gold[child("STATIC", name, 0, 16, y, 120, 22, 0, font)] = true
		w.values = append(w.values, child("STATIC", "", 0x4000 /* end ellipsis */, 140, y, 644, 22, 0, font))
		y += 25
	}
	w.gold[child("STATIC", "Progress:", 0, 16, y+2, 120, 22, 0, font)] = true
	icc := [2]uint32{8, 0x20}
	pInitCommonControl.Call(uintptr(unsafe.Pointer(&icc)))
	w.bar = child("msctls_progress32", "", 0, 140, y+2, 644, 18, 0, font)
	themeProgress(w.bar, w.th)
	y += 30
	// The guild invite is pasted here; nothing is read from the clipboard.
	w.gold[child("STATIC", "Guild invite:", 0, 16, y+4, 120, 22, 0, font)] = true
	w.invite = child("EDIT", "", wsTabStop|0x00800000|0x80, 140, y, 540, 26, 0, font) // WS_BORDER, ES_AUTOHSCROLL
	child("BUTTON", "Join guild", wsTabStop, 688, y-2, 96, 30, cmdJoin, font)
	y += 36
	// The hint is its own line: the grey text Windows would draw inside the field is too faint on a dark field.
	w.dim[child("STATIC", inviteHint(), 0, 140, y-6, 644, 20, 0, font)] = true
	y += 18
	y += 6
	w.dim[child("STATIC", "Closing this window keeps RaidIQ running in the system tray, next to the clock. Use Quit to stop it.", 0, 16, y, 770, 22, 0, font)] = true
	y += 32
	x := 16
	button := func(text string, bw int, id int) uintptr {
		h := child("BUTTON", text, wsTabStop, x, y, bw, 30, id, font)
		x += bw + 8
		return h
	}
	// Owner-drawn (BS_OWNERDRAW) so it can be green for Simulate now and red for Stop.
	w.sim = child("BUTTON", "Simulate now", wsTabStop|0xB, x, y, 210, 34, cmdCheck, bold)
	x += 210 + 8
	w.boldFont = bold
	button("Sync guild now", 124, cmdPause)
	button("Settings folder", 118, cmdFolder)
	button("What's new", 100, cmdNotes)
	button("Hide", 60, cmdHide)
	button("Quit", 60, cmdQuit)
	w.badge = newBadge(inst, func(v int) uintptr { return uintptr(float64(px(v))*1.15 + 0.5) }, w.badgePos) // 15% larger than the window's own scale
	w.createNotes(inst, px, font)
	// Shown without activating: starting the companion must never take the keyboard from a game.
	pShowWindow.Call(w.hwnd, swShowNoActivate)
	// A window shown without activation painted only some of its controls; ask for all of them now.
	w.Repaint()
}

// Repaint draws the window and every control again.
func (w *statusWindow) Repaint() {
	pRedrawWindow.Call(w.hwnd, 0, 0, 0x1|0x4|0x80|0x100|0x400) // invalidate, erase, all children, update now, frame
}

func (w *statusWindow) proc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmClose:
		pShowWindow.Call(hwnd, swHide)
		return 0
	case 0x002B: // WM_DRAWITEM
		if d := *(**drawItem)(unsafe.Pointer(&lparam)); d != nil && d.CtlType == 4 { // ODT_BUTTON
			if d.HwndItem == w.sim {
				w.drawSimulate(d)
			} else {
				w.th.drawButton(d, w.font, w.labels[d.HwndItem])
			}
			return 1
		}
	case 0x0133: // WM_CTLCOLOREDIT
		return w.th.edit(wparam)
	case 0x0138: // WM_CTLCOLORSTATIC: the banner is drawn in its state's colour, with white text
		if lparam == w.banner && w.banner != 0 {
			w.mu.Lock()
			kind := w.bannerKind
			w.mu.Unlock()
			if br := w.bannerBrush[kind]; br != 0 {
				pSetTextColor.Call(wparam, rgb(255, 255, 255))
				pSetBkColor.Call(wparam, w.bannerColor[kind])
				return br
			}
		}
		switch {
		case w.gold[lparam]:
			return w.th.static(wparam, w.th.goldText)
		case w.dim[lparam]:
			return w.th.static(wparam, w.th.dimText)
		}
		return w.th.static(wparam, w.th.text)
	case wmCommand:
		if id := int(wparam & 0xffff); id >= cmdCheck && id <= cmdNotes && w.onCommand != nil {
			go w.onCommand(id)
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}

// Set changes one row's text. Safe from any goroutine.
func (w *statusWindow) Set(row int, text string) {
	w.mu.Lock()
	changed := w.last[row] != text
	w.last[row] = text
	w.mu.Unlock()
	if changed {
		pSetWindowText.Call(w.values[row], uintptr(unsafe.Pointer(utf16(text))))
	}
}

// What the main button is at the moment.
const (
	simSimulate = iota // green "Simulate now"
	simStop            // red "Stop", while a run is in progress
	simUpdate          // red "UPDATE NOW": a newer RaidIQ is published and nothing is simulated until it is installed
	simUpdating        // grey, the update is being downloaded; text is the progress
)

// SetSimulate turns the main button into a green "Simulate now" or, while a run is in progress, a red "Stop".
func (w *statusWindow) SetSimulate(running bool) {
	if running {
		w.SetButton(simStop, "")
	} else {
		w.SetButton(simSimulate, "")
	}
}

// SetButton sets what the main button is; text is used while updating.
func (w *statusWindow) SetButton(mode int, text string) {
	w.mu.Lock()
	changed := w.simMode != mode || w.simText != text
	w.simMode, w.simText = mode, text
	w.mu.Unlock()
	if changed {
		label := [...]string{"Simulate now", "Stop", "UPDATE NOW", text}[mode]
		pSetWindowText.Call(w.sim, uintptr(unsafe.Pointer(utf16(label))))
		pInvalidateRect.Call(w.sim, 0, 1)
	}
}

// drawItem is DRAWITEMSTRUCT.
type drawItem struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	HwndItem, HDC                                 uintptr
	Rc                                            rect
	ItemData                                      uintptr
}

// drawSimulate paints the main button: green Simulate now, red Stop, red UPDATE NOW or grey progress; white bold text, darker while pressed.
func (w *statusWindow) drawSimulate(d *drawItem) {
	w.mu.Lock()
	mode, text := w.simMode, w.simText
	w.mu.Unlock()
	pressed := d.ItemState&1 != 0 // ODS_SELECTED
	var label string
	var c uintptr
	switch mode {
	case simStop:
		label, c = "■  Stop", rgb(188, 36, 36)
		if pressed {
			c = rgb(150, 25, 25)
		}
	case simUpdate:
		label, c = "⬇  UPDATE NOW", rgb(214, 24, 24)
		if pressed {
			c = rgb(160, 14, 14)
		}
	case simUpdating:
		label, c = text, rgb(96, 96, 104)
	default:
		label, c = "▶  Simulate now", rgb(0, 122, 58)
		if pressed {
			c = rgb(0, 105, 48)
		}
	}
	br, _, _ := pCreateSolidBr.Call(c)
	pFillRect.Call(d.HDC, uintptr(unsafe.Pointer(&d.Rc)), br)
	pDeleteObject.Call(br)
	pSelectObject.Call(d.HDC, w.boldFont)
	pSetBkMode.Call(d.HDC, 1)
	pSetTextColor.Call(d.HDC, rgb(255, 255, 255))
	pDrawText.Call(d.HDC, uintptr(unsafe.Pointer(utf16(label))), ^uintptr(0), uintptr(unsafe.Pointer(&d.Rc)), 0x1|0x4|0x20)
}

// Show raises the window. Only called for something the user did: a click on the tray icon or its menu.
func (w *statusWindow) Show() {
	pShowWindow.Call(w.hwnd, swShowNormal)
	pSetForeground.Call(w.hwnd)
	w.Repaint()
}

func (w *statusWindow) Hide() { pShowWindow.Call(w.hwnd, swHide) }

// Visible says whether the window is on screen.
func (w *statusWindow) Visible() bool {
	v, _, _ := user32.NewProc("IsWindowVisible").Call(w.hwnd)
	return v != 0
}

// SetProgress moves the bar; a negative value empties it.
func (w *statusWindow) SetProgress(percent int) {
	if percent < 0 {
		percent = 0
	}
	pSendMessage.Call(w.bar, 0x0402, uintptr(percent), 0)
}

// notifyIconData is NOTIFYICONDATAW.
type notifyIconData struct {
	Size            uint32
	Wnd             uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        windows.GUID
	BalloonIcon     uintptr
}

func copyUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

// Notify shows a Windows notification (a toast on Windows 10 and 11). It
// does not take the keyboard focus, so it does not interrupt a game. It
// uses a short-lived notification icon of its own. It reports whether
// Windows accepted it; Windows may still hold it back (Do not disturb,
// some full-screen modes).
func (w *statusWindow) Notify(title, text string) bool {
	const nimAdd, nimDelete = 0, 2
	const nifIcon, nifTip, nifInfo = 0x2, 0x4, 0x10
	d := notifyIconData{Wnd: w.hwnd, ID: 77, Flags: nifIcon | nifTip | nifInfo, Icon: w.hIcon, InfoFlags: 0x1 /* information */}
	d.Size = uint32(unsafe.Sizeof(d))
	copyUTF16(d.Tip[:], "RaidIQ notification")
	copyUTF16(d.Info[:], text)
	copyUTF16(d.InfoTitle[:], title)
	w.noteMu.Lock()
	w.noteSeq++
	seq := w.noteSeq
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&d)))
	ok, _, _ := pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&d)))
	w.noteMu.Unlock()
	go func() {
		time.Sleep(15 * time.Second)
		w.noteMu.Lock()
		defer w.noteMu.Unlock()
		if w.noteSeq == seq {
			pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&d)))
		}
	}()
	return ok != 0
}

var pGetWindowText = user32.NewProc("GetWindowTextW")

// InviteText returns what is typed or pasted in the guild invite field.
func (w *statusWindow) InviteText() string {
	buf := make([]uint16, 2048)
	n, _, _ := pGetWindowText.Call(w.invite, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf[:n])
}

// ClearInvite empties the field once an invite has been used.
func (w *statusWindow) ClearInvite() {
	pSetWindowText.Call(w.invite, uintptr(unsafe.Pointer(utf16(""))))
}

// ask shows a yes/no question owned by the window.
func (w *statusWindow) ask(text string) bool {
	r, _, _ := pMessageBox.Call(w.hwnd, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(windowTitle))), 0x24)
	return r == 6
}

func (w *statusWindow) tell(text string, isError bool) {
	flags := uintptr(0x40)
	if isError {
		flags = 0x10
	}
	pMessageBox.Call(w.hwnd, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(windowTitle))), flags)
}

var pSetBkColor = gdi32.NewProc("SetBkColor")
var pRedrawWindow = user32.NewProc("RedrawWindow")
var pDeleteObject = gdi32.NewProc("DeleteObject")

// SetBanner shows what the user should do now. kind is "ok" (green),
// "action" (amber), "working" (blue) or "problem" (red); the text starts
// with the same word, so the colour is never the only signal.
func (w *statusWindow) SetBanner(kind, text string) {
	w.mu.Lock()
	changed := w.bannerKind != kind || w.bannerText != text
	w.bannerKind, w.bannerText = kind, text
	w.mu.Unlock()
	if changed {
		pSetWindowText.Call(w.banner, uintptr(unsafe.Pointer(utf16(text))))
		pInvalidateRect.Call(w.banner, 0, 1)
	}
}

// inviteHint is the line under the Guild invite field.
func inviteHint() string {
	if companion.BuiltInInvite != "" {
		return "You are already in as a Raider. Officers: paste your officer invite (RIQ1-...), then press Join guild."
	}
	return "Paste the invite line you were sent (it starts with RIQ1-), then press Join guild."
}
