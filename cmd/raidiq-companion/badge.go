package main

import (
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The badge is a small strip that shows the progress of a run on top of
// the game, for borderless or windowed play. It is an ordinary window of
// this program: always on top, never activated, and clicks pass through it
// to whatever is underneath. It touches nothing in the game.

var (
	pInvalidateRect  = user32.NewProc("InvalidateRect")
	pBeginPaint      = user32.NewProc("BeginPaint")
	pEndPaint        = user32.NewProc("EndPaint")
	pFillRect        = user32.NewProc("FillRect")
	pDrawText        = user32.NewProc("DrawTextW")
	pSetLayeredAttrs = user32.NewProc("SetLayeredWindowAttributes")
	pSetWindowPos    = user32.NewProc("SetWindowPos")
	pCreateSolidBr   = gdi32.NewProc("CreateSolidBrush")
	pSelectObject    = gdi32.NewProc("SelectObject")
	pSetTextColor    = gdi32.NewProc("SetTextColor")
	pSetBkMode       = gdi32.NewProc("SetBkMode")
)

const (
	badgeClass = "RaidIQCompanionBadge"
	wmPaint    = 0x000F
	wsPopup    = 0x80000000
	// layered, click-through, topmost, never activated, no taskbar button
	badgeExStyle = 0x00080000 | 0x00000020 | 0x00000008 | 0x08000000 | 0x00000080
	badgeW       = 380
	badgeH       = 46
)

type rect struct{ L, T, R, B int32 }

type paintStruct struct {
	Hdc      uintptr
	Erase    int32
	Paint    rect
	Restore  int32
	IncUpd   int32
	Reserved [32]byte
}

type badge struct {
	hwnd              uintptr
	font, bold        uintptr
	back, track, fill uintptr
	px                func(int) uintptr
	mu                sync.Mutex
	line1, line2      string
	percent           int
	shown             bool
	position          string
	prompt            bool
	green             uintptr
}

func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }

// newBadge must run on the thread that pumps messages.
func newBadge(inst uintptr, px func(int) uintptr, position string) *badge {
	b := &badge{px: px, position: position}
	wc := wndClassEx{WndProc: syscall.NewCallback(b.proc), Instance: windows.Handle(inst), ClassName: utf16(badgeClass)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	b.hwnd, _, _ = pCreateWindowEx.Call(badgeExStyle, uintptr(unsafe.Pointer(utf16(badgeClass))), uintptr(unsafe.Pointer(utf16("RaidIQ progress"))),
		wsPopup, 0, 0, px(badgeW), px(badgeH), 0, 0, inst, 0)
	pSetLayeredAttrs.Call(b.hwnd, 0, 225, 0x2) // slightly see-through
	b.font, _, _ = pCreateFont.Call(uintptr(-int32(px(13))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	b.bold, _, _ = pCreateFont.Call(uintptr(-int32(px(13))), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	b.back, _, _ = pCreateSolidBr.Call(rgb(18, 24, 40))
	b.track, _, _ = pCreateSolidBr.Call(rgb(52, 60, 82))
	b.fill, _, _ = pCreateSolidBr.Call(rgb(255, 204, 56))
	b.green, _, _ = pCreateSolidBr.Call(rgb(60, 200, 110))
	return b
}

// place puts the badge at its corner of the main screen.
func (b *badge) place() {
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	w, h, m := b.px(badgeW), b.px(badgeH), b.px(8)
	x, y := (sw-w)/2, m
	if strings.Contains(b.position, "left") {
		x = m
	} else if strings.Contains(b.position, "right") {
		x = sw - w - m
	}
	if strings.Contains(b.position, "bottom") {
		y = sh - h - b.px(56) // above the taskbar's height
	}
	// HWND_TOPMOST, no activation.
	pSetWindowPos.Call(b.hwnd, ^uintptr(0), x, y, w, h, 0x0010)
}

// Update shows the badge with a status line of the companion
// ("Waza-Wuwu: pass 2 of 2 (cross-checking), 67% (item 40 of 58), about 4 minutes left").
func (b *badge) Update(status string, percent int) {
	l1, l2 := "RaidIQ", status
	if i := strings.Index(status, ": "); i >= 0 {
		rest := status[i+2:]
		if j := strings.Index(rest, ", "); j >= 0 {
			l1, l2 = "RaidIQ · "+rest[:j], rest[j+2:]
		} else {
			l2 = rest
		}
	}
	b.show(l1, l2, percent, false)
}

// Prompt shows a request to the player (for example to type /reload) with a full green bar.
func (b *badge) Prompt(l1, l2 string) { b.show(l1, l2, 100, true) }

func (b *badge) show(l1, l2 string, percent int, prompt bool) {
	b.mu.Lock()
	changed := l1 != b.line1 || l2 != b.line2 || percent != b.percent || prompt != b.prompt
	b.line1, b.line2, b.percent, b.prompt = l1, l2, percent, prompt
	wasShown := b.shown
	b.shown = true
	b.mu.Unlock()
	if !wasShown {
		b.place()
		pShowWindow.Call(b.hwnd, swShowNoActivate)
	}
	if changed || !wasShown {
		pInvalidateRect.Call(b.hwnd, 0, 1)
	}
}

func (b *badge) Hide() {
	b.mu.Lock()
	was := b.shown
	b.shown = false
	b.mu.Unlock()
	if was {
		pShowWindow.Call(b.hwnd, swHide)
	}
}

func (b *badge) proc(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	if msg == wmPaint {
		var ps paintStruct
		dc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		b.mu.Lock()
		l1, l2, pct := b.line1, b.line2, b.percent
		fill, accent := b.fill, rgb(255, 204, 56)
		if b.prompt {
			fill, accent = b.green, rgb(110, 235, 150)
		}
		b.mu.Unlock()
		w, h := int32(b.px(badgeW)), int32(b.px(badgeH))
		all := rect{0, 0, w, h}
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&all)), b.back)
		pad := int32(b.px(10))
		// The bar along the bottom edge.
		bar := rect{pad, h - int32(b.px(9)), w - pad, h - int32(b.px(5))}
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&bar)), b.track)
		if pct > 0 {
			done := bar
			done.R = bar.L + (bar.R-bar.L)*int32(min(pct, 100))/100
			pFillRect.Call(dc, uintptr(unsafe.Pointer(&done)), fill)
		}
		pSetBkMode.Call(dc, 1)
		const single, endEllipsis = 0x20, 0x8000
		pSelectObject.Call(dc, b.bold)
		pSetTextColor.Call(dc, accent)
		r1 := rect{pad, int32(b.px(3)), w - pad, int32(b.px(19))}
		pDrawText.Call(dc, uintptr(unsafe.Pointer(utf16(l1))), ^uintptr(0), uintptr(unsafe.Pointer(&r1)), single|endEllipsis)
		pSelectObject.Call(dc, b.font)
		pSetTextColor.Call(dc, rgb(235, 238, 245))
		r2 := rect{pad, int32(b.px(19)), w - pad, int32(b.px(35))}
		pDrawText.Call(dc, uintptr(unsafe.Pointer(utf16(l2))), ^uintptr(0), uintptr(unsafe.Pointer(&r2)), single|endEllipsis)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}
