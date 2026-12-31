package main

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"raidiq/internal/companion"
)

// The What's new window: a list of versions to pick from and what the picked
// version changed. It is built hidden with the status window, on the same
// thread, and shown by the What's new button and once after an update.

const (
	notesClass                  = "RaidIQNotesWindow"
	cmdNotesPick, cmdNotesClose = 201, 202
)

type notesWindow struct {
	hwnd, combo, info, edit uintptr
	sections                []companion.NoteSection // read by the window's thread, written under the status window's lock
}

func (w *statusWindow) createNotes(inst uintptr, px func(int) uintptr, font uintptr) {
	cursor, _, _ := pLoadCursor.Call(0, 32512)
	wc := wndClassEx{WndProc: syscall.NewCallback(w.notesProc), Instance: windows.Handle(inst), Cursor: windows.Handle(cursor),
		Icon: windows.Handle(w.hIcon), IconSm: windows.Handle(w.hIcon), Background: windows.Handle(w.th.back), ClassName: utf16(notesClass)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	const clientW, clientH = 680, 540
	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | 0x02000000)
	rect := [4]int32{0, 0, int32(px(clientW)), int32(px(clientH))}
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&rect)), style, 0, 0)
	width, height := uintptr(rect[2]-rect[0]), uintptr(rect[3]-rect[1])
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	n := &w.notes
	n.hwnd, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16(notesClass))), uintptr(unsafe.Pointer(utf16("What's new in Raid IQ"))),
		style, (sw-width)/2+px(30), (sh-height)/3+px(30), width, height, 0, 0, inst, 0)
	darkTitleBar(n.hwnd)
	child := func(class, text string, extra uintptr, x, y, cw, ch int, id int) uintptr {
		h, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16(class))), uintptr(unsafe.Pointer(utf16(text))),
			wsChild|wsVisible|extra, px(x), px(y), px(cw), px(ch), n.hwnd, uintptr(id), inst, 0)
		pSendMessage.Call(h, wmSetFont, font, 1)
		return h
	}
	w.gold[child("STATIC", "Version:", 0, 16, 18, 70, 22, 0)] = true
	// A drop-down list (pick only), tall enough to show ten versions when open.
	n.combo = child("COMBOBOX", "", wsTabStop|0x0003|0x0200|0x00200000, 90, 14, 300, 320, cmdNotesPick)
	n.info = child("STATIC", "", 0x4000, 16, 50, 648, 22, 0)
	w.dim[n.info] = true
	// Read-only, many lines, its own scroll bar.
	n.edit = child("EDIT", "", wsTabStop|0x00800000|0x00200000|0x0004|0x0040|0x0800, 16, 78, 648, 408, 0)
	closeBtn := child("BUTTON", "Close", wsTabStop|0xB, 584, 498, 80, 30, cmdNotesClose)
	w.labels[closeBtn] = "Close"
}

func (w *statusWindow) notesProc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmClose:
		pShowWindow.Call(hwnd, swHide)
		return 0
	case 0x002B: // WM_DRAWITEM
		if d := *(**drawItem)(unsafe.Pointer(&lparam)); d != nil && d.CtlType == 4 {
			w.th.drawButton(d, w.font, w.labels[d.HwndItem])
			return 1
		}
	case 0x0133, 0x0134: // WM_CTLCOLOREDIT, WM_CTLCOLORLISTBOX
		return w.th.edit(wparam)
	case 0x0138: // WM_CTLCOLORSTATIC: the labels, and the read-only text
		switch {
		case lparam == w.notes.edit:
			return w.th.edit(wparam)
		case w.gold[lparam]:
			return w.th.static(wparam, w.th.goldText)
		case w.dim[lparam]:
			return w.th.static(wparam, w.th.dimText)
		}
		return w.th.static(wparam, w.th.text)
	case wmCommand:
		switch id, code := int(wparam&0xffff), int(wparam>>16&0xffff); {
		case id == cmdNotesClose:
			pShowWindow.Call(hwnd, swHide)
			return 0
		case id == cmdNotesPick && code == 1: // CBN_SELCHANGE
			i, _, _ := pSendMessage.Call(w.notes.combo, 0x0147, 0, 0) // CB_GETCURSEL
			w.showNoteSection(int(int32(i)))
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}

func (w *statusWindow) showNoteSection(i int) {
	w.mu.Lock()
	text := ""
	if i >= 0 && i < len(w.notes.sections) {
		text = w.notes.sections[i].Text
	}
	w.mu.Unlock()
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	pSetWindowText.Call(w.notes.edit, uintptr(unsafe.Pointer(utf16(text))))
}

// ShowNotes fills the What's new window and shows it. labels are the list's
// entries, one per section, newest first; info is the line under the list.
// activate is true only for something the user clicked: shown by itself, the
// window never takes the keyboard. Safe from any goroutine.
func (w *statusWindow) ShowNotes(sections []companion.NoteSection, labels []string, info string, activate bool) {
	n := &w.notes
	w.fillNotes(sections, labels, info)
	if activate {
		pShowWindow.Call(n.hwnd, swShowNormal)
		pSetForeground.Call(n.hwnd)
	} else {
		pShowWindow.Call(n.hwnd, swShowNoActivate)
	}
	pRedrawWindow.Call(n.hwnd, 0, 0, 0x1|0x4|0x80|0x100|0x400)
}

func (w *statusWindow) fillNotes(sections []companion.NoteSection, labels []string, info string) {
	n := &w.notes
	w.mu.Lock()
	n.sections = sections
	w.mu.Unlock()
	pSendMessage.Call(n.combo, 0x014B, 0, 0) // CB_RESETCONTENT
	for _, l := range labels {
		pSendMessage.Call(n.combo, 0x0143, 0, uintptr(unsafe.Pointer(utf16(l)))) // CB_ADDSTRING
	}
	pSendMessage.Call(n.combo, 0x014E, 0, 0) // CB_SETCURSEL
	pSetWindowText.Call(n.info, uintptr(unsafe.Pointer(utf16(info))))
	w.showNoteSection(0)
}
