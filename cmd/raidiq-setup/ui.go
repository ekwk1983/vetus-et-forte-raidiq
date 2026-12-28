package main

import (
	"errors"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	gdi32   = windows.NewLazySystemDLL("gdi32.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")
	ole32   = windows.NewLazySystemDLL("ole32.dll")

	pRegisterClassEx  = user32.NewProc("RegisterClassExW")
	pCreateWindowEx   = user32.NewProc("CreateWindowExW")
	pDefWindowProc    = user32.NewProc("DefWindowProcW")
	pShowWindow       = user32.NewProc("ShowWindow")
	pGetMessage       = user32.NewProc("GetMessageW")
	pTranslateMessage = user32.NewProc("TranslateMessage")
	pDispatchMessage  = user32.NewProc("DispatchMessageW")
	pIsDialogMessage  = user32.NewProc("IsDialogMessageW")
	pPostQuitMessage  = user32.NewProc("PostQuitMessage")
	pPostMessage      = user32.NewProc("PostMessageW")
	pSetWindowText    = user32.NewProc("SetWindowTextW")
	pGetWindowText    = user32.NewProc("GetWindowTextW")
	pSendMessage      = user32.NewProc("SendMessageW")
	pEnableWindow     = user32.NewProc("EnableWindow")
	pLoadCursor       = user32.NewProc("LoadCursorW")
	pLoadIcon         = user32.NewProc("LoadIconW")
	pFindWindow       = user32.NewProc("FindWindowW")
	pMessageBox       = user32.NewProc("MessageBoxW")
	pGetDpiForSystem  = user32.NewProc("GetDpiForSystem")
	pAdjustWindowRect = user32.NewProc("AdjustWindowRectEx")
	pGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	pCreateFont       = gdi32.NewProc("CreateFontW")
	pGetModuleHandle  = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
	pBrowseForFolder  = shell32.NewProc("SHBrowseForFolderW")
	pPathFromIDList   = shell32.NewProc("SHGetPathFromIDListW")
	pCoInitialize     = ole32.NewProc("CoInitializeEx")
	pCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")
	pInitCommonCtrl   = windows.NewLazySystemDLL("comctl32.dll").NewProc("InitCommonControlsEx")
)

const (
	title = "RaidIQ Setup"

	wmDestroy, wmClose, wmCommand, wmSetFont = 0x0002, 0x0010, 0x0111, 0x0030
	wmApp                                    = 0x8000
	wsCaption, wsSysMenu, wsMinimizeBox      = 0x00C00000, 0x00080000, 0x00020000
	wsChild, wsVisible, wsTabStop            = 0x40000000, 0x10000000, 0x00010000
	wsBorder, esAutoHScroll                  = 0x00800000, 0x0080
	bsAutoCheckBox, bsDefPushButton          = 0x0003, 0x0001
	bmGetCheck, bmSetCheck                   = 0x00F0, 0x00F1

	idBrowse, idInstall, idCancel = 201, 202, 203

	// The companion's window class and its Quit command (cmd/raidiq-companion/window.go).
	companionClass = "RaidIQCompanionWindow"
	companionQuit  = 106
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

func utf16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func messageBox(owner uintptr, text string, isError bool) {
	flags := uintptr(0x40)
	if isError {
		flags = 0x10
	}
	pMessageBox.Call(owner, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), flags)
}

func confirm(text string) bool {
	r, _, _ := pMessageBox.Call(0, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), 0x24) // yes/no, question
	return r == 6
}

// stopCompanion asks a running companion to quit, the same as pressing its
// Quit button, and waits for it to go. It is needed because Windows does not
// let a running program's file be replaced.
func stopCompanion() error {
	find := func() uintptr {
		h, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(utf16(companionClass))), 0)
		return h
	}
	h := find()
	if h == 0 {
		return nil
	}
	pPostMessage.Call(h, wmCommand, companionQuit, 0)
	for i := 0; i < 60; i++ {
		time.Sleep(250 * time.Millisecond)
		if find() == 0 {
			time.Sleep(500 * time.Millisecond) // let the process end and release its file
			return nil
		}
	}
	return errors.New("the RaidIQ companion is running and did not close. Quit it from its window or tray icon, then try again")
}

type wizard struct {
	hwnd, edit, status, install, cancel uintptr
	checks                              [4]uintptr // addon, desktop, start with Windows, start now
	opts                                options
	busy, done                          bool
	th                                  *theme
	font                                uintptr
	gold, dim                           map[uintptr]bool
}

func (w *wizard) text(h uintptr) string {
	buf := make([]uint16, 1024)
	pGetWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

func (w *wizard) checked(i int) bool {
	r, _, _ := pSendMessage.Call(w.checks[i], bmGetCheck, 0, 0)
	return r == 1
}

func (w *wizard) setStatus(s string) {
	pSetWindowText.Call(w.status, uintptr(unsafe.Pointer(utf16(s))))
}

type browseInfo struct {
	Owner       uintptr
	Root        uintptr
	DisplayName *uint16
	Title       *uint16
	Flags       uint32
	Callback    uintptr
	LParam      uintptr
	Image       int32
}

func (w *wizard) browse() {
	name := make([]uint16, 260)
	bi := browseInfo{Owner: w.hwnd, DisplayName: &name[0], Title: utf16("Choose your World of Warcraft folder"), Flags: 0x1 | 0x40}
	pidl, _, _ := pBrowseForFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return
	}
	defer pCoTaskMemFree.Call(pidl)
	path := make([]uint16, 1024)
	if ok, _, _ := pPathFromIDList.Call(pidl, uintptr(unsafe.Pointer(&path[0]))); ok != 0 {
		pSetWindowText.Call(w.edit, uintptr(unsafe.Pointer(&path[0])))
	}
}

func (w *wizard) start() {
	o := w.opts
	o.Wow = w.text(w.edit)
	o.Addon, o.Desktop, o.AutoStart, o.StartNow = w.checked(0), w.checked(1), w.checked(2), w.checked(3)
	w.busy = true
	for _, h := range append([]uintptr{w.install, w.edit}, w.checks[:]...) {
		pEnableWindow.Call(h, 0)
	}
	go func() {
		err := doInstall(o, w.setStatus)
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		// Hand the result back to the window's own thread.
		result = msg
		pPostMessage.Call(w.hwnd, wmApp, 0, 0)
	}()
}

var result string

func (w *wizard) finished() {
	w.busy = false
	if result != "" {
		w.setStatus("Not installed.")
		messageBox(w.hwnd, "RaidIQ could not be installed:\n\n"+result, true)
		for _, h := range append([]uintptr{w.install, w.edit}, w.checks[:]...) {
			pEnableWindow.Call(h, 1)
		}
		return
	}
	w.done = true
	w.setStatus("RaidIQ is installed. Restart the game once to load the addon. This window closes by itself.")
	pSetWindowText.Call(w.cancel, uintptr(unsafe.Pointer(utf16("Close"))))
	// Done: leave the message up long enough to read, then close without being asked.
	go func() {
		time.Sleep(4 * time.Second)
		pPostMessage.Call(w.hwnd, wmClose, 0, 0)
	}()
}

func (w *wizard) proc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmCommand:
		switch int(wparam & 0xffff) {
		case idBrowse:
			w.browse()
		case idInstall:
			if !w.busy && !w.done {
				w.start()
			}
		case idCancel:
			pSendMessage.Call(hwnd, wmClose, 0, 0)
		}
		return 0
	case wmApp:
		w.finished()
		return 0
	case 0x002B: // WM_DRAWITEM
		if d := *(**drawItem)(unsafe.Pointer(&lparam)); d != nil && d.CtlType == 4 {
			w.th.drawButton(d, w.font, d.HwndItem == w.install)
			return 1
		}
	case 0x0133: // WM_CTLCOLOREDIT
		return w.th.edit(wparam)
	case 0x0138, 0x0135: // WM_CTLCOLORSTATIC, WM_CTLCOLORBTN (the tick boxes)
		switch {
		case w.gold[lparam]:
			return w.th.static(wparam, w.th.goldText)
		case w.dim[lparam]:
			return w.th.static(wparam, w.th.dimText)
		}
		return w.th.static(wparam, w.th.text)
	case wmClose:
		if w.busy {
			return 0 // never stop half-way through copying files
		}
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}

func runWizard(o options, preview bool) {
	runtime.LockOSThread()
	pCoInitialize.Call(0, 0x2)
	icc := [2]uint32{8, 0xFFFF}
	pInitCommonCtrl.Call(uintptr(unsafe.Pointer(&icc)))
	dpi := uintptr(96)
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d != 0 {
			dpi = d
		}
	}
	px := func(v int) uintptr { return uintptr(v) * dpi / 96 }
	w := &wizard{opts: o, th: newTheme(), gold: map[uintptr]bool{}, dim: map[uintptr]bool{}}
	inst, _, _ := pGetModuleHandle.Call(0)
	hIcon, _, _ := pLoadIcon.Call(inst, 1) // the icon in this program's resources
	cursor, _, _ := pLoadCursor.Call(0, 32512)
	class := utf16("RaidIQSetupWindow")
	wc := wndClassEx{WndProc: syscall.NewCallback(w.proc), Instance: windows.Handle(inst), Icon: windows.Handle(hIcon), IconSm: windows.Handle(hIcon),
		Cursor: windows.Handle(cursor), Background: windows.Handle(w.th.back), ClassName: class}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	const clientW, clientH = 600, 424
	style := uintptr(wsCaption | wsSysMenu | wsMinimizeBox | 0x02000000) // WS_CLIPCHILDREN
	rect := [4]int32{0, 0, int32(px(clientW)), int32(px(clientH))}
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&rect)), style, 0, 0)
	width, height := uintptr(rect[2]-rect[0]), uintptr(rect[3]-rect[1])
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	w.hwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16(title))), style,
		(sw-width)/2, (sh-height)/2, width, height, 0, 0, inst, 0)

	darkTitleBar(w.hwnd)
	font, _, _ := pCreateFont.Call(uintptr(-int32(px(15))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	big, _, _ := pCreateFont.Call(uintptr(-int32(px(20))), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	child := func(class, text string, extra, exStyle uintptr, x, y, cw, ch, id int, f uintptr) uintptr {
		h, _, _ := pCreateWindowEx.Call(exStyle, uintptr(unsafe.Pointer(utf16(class))), uintptr(unsafe.Pointer(utf16(text))),
			wsChild|wsVisible|extra, px(x), px(y), px(cw), px(ch), w.hwnd, uintptr(id), inst, 0)
		pSendMessage.Call(h, wmSetFont, f, 1)
		return h
	}
	y := 16
	w.gold[child("STATIC", "Install RaidIQ "+Version, 0, 0, 16, y, 560, 28, 0, big)] = true
	w.font = font
	y += 36
	child("STATIC", "This installs the RaidIQ companion (the program that runs the simulations) for your Windows account, and the RaidIQ addon into your game. No administrator rights are needed.", 0, 0, 16, y, 568, 60, 0, font)
	y += 70
	w.gold[child("STATIC", "Program folder:", 0, 0, 16, y, 110, 20, 0, font)] = true
	child("STATIC", o.Dir, 0, 0, 130, y, 454, 20, 0, font)
	y += 30
	w.gold[child("STATIC", "Game folder:", 0, 0, 16, y+3, 110, 20, 0, font)] = true
	w.edit = child("EDIT", o.Wow, wsTabStop|esAutoHScroll, 0x200, 130, y, 364, 24, 0, font)
	child("BUTTON", "Browse...", wsTabStop|0xB, 0, 502, y-1, 82, 26, idBrowse, font)
	y += 30
	hint := "Found automatically. Change it if this is the wrong folder."
	if o.Wow == "" {
		hint = "Not found. Choose your World of Warcraft folder, or untick the addon."
	}
	w.dim[child("STATIC", hint, 0, 0, 130, y, 454, 20, 0, font)] = true
	y += 34
	labels := []string{
		"Install the RaidIQ addon into the game",
		"Put a RaidIQ shortcut on the Desktop",
		"Start RaidIQ when Windows starts (quietly, in the system tray)",
		"Start RaidIQ when this setup finishes",
	}
	for i, l := range labels {
		w.checks[i] = child("BUTTON", l, wsTabStop|bsAutoCheckBox, 0, 16, y, 560, 22, 0, font)
		plain(w.checks[i]) // so the label takes the light text colour
		pSendMessage.Call(w.checks[i], bmSetCheck, 1, 0)
		y += 26
	}
	y += 8
	w.status = child("STATIC", "Ready to install. A running RaidIQ companion is closed first and started again afterwards.", 0, 0, 16, y, 568, 40, 0, font)
	y += 46
	w.install = child("BUTTON", "Install", wsTabStop|0xB, 0, 392, y, 92, 30, idInstall, font)
	w.cancel = child("BUTTON", "Cancel", wsTabStop|0xB, 0, 492, y, 92, 30, idCancel, font)

	if preview {
		pShowWindow.Call(w.hwnd, 4) // shown, not activated
	} else {
		pShowWindow.Call(w.hwnd, 1)
	}
	var m winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if ok, _, _ := pIsDialogMessage.Call(w.hwnd, uintptr(unsafe.Pointer(&m))); ok != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}
