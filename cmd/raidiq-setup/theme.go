package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// The look of the setup window: the same dark panel with gold labels as
// the companion. Colours and drawing only.
var (
	pCreateSolidBr  = gdi32.NewProc("CreateSolidBrush")
	pSetTextColor   = gdi32.NewProc("SetTextColor")
	pSetBkColor     = gdi32.NewProc("SetBkColor")
	pSetBkMode      = gdi32.NewProc("SetBkMode")
	pSelectObject   = gdi32.NewProc("SelectObject")
	pFillRect       = user32.NewProc("FillRect")
	pFrameRect      = user32.NewProc("FrameRect")
	pDrawText       = user32.NewProc("DrawTextW")
	pInvalidateRect = user32.NewProc("InvalidateRect")
	pSetWindowTheme = windows.NewLazySystemDLL("uxtheme.dll").NewProc("SetWindowTheme")
	pDwmSetAttr     = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }

type rect struct{ L, T, R, B int32 }

// drawItem is DRAWITEMSTRUCT.
type drawItem struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	HwndItem, HDC                                 uintptr
	Rc                                            rect
	ItemData                                      uintptr
}

type theme struct {
	back, field, button, pressed, frame, primary, primaryDown uintptr // brushes
	backC, fieldC                                             uintptr
	text, goldText, dimText, darkText                         uintptr
}

func newTheme() *theme {
	t := &theme{backC: rgb(24, 26, 33), fieldC: rgb(14, 15, 20),
		text: rgb(232, 234, 240), goldText: rgb(236, 196, 100), dimText: rgb(176, 181, 194), darkText: rgb(20, 16, 4)}
	brush := func(c uintptr) uintptr { b, _, _ := pCreateSolidBr.Call(c); return b }
	t.back, t.field = brush(t.backC), brush(t.fieldC)
	t.button, t.pressed, t.frame = brush(rgb(48, 52, 66)), brush(rgb(34, 37, 48)), brush(rgb(128, 112, 66))
	t.primary, t.primaryDown = brush(rgb(236, 190, 70)), brush(rgb(200, 158, 50))
	return t
}

func (t *theme) static(dc, color uintptr) uintptr {
	pSetTextColor.Call(dc, color)
	pSetBkColor.Call(dc, t.backC)
	return t.back
}

func (t *theme) edit(dc uintptr) uintptr {
	pSetTextColor.Call(dc, t.text)
	pSetBkColor.Call(dc, t.fieldC)
	return t.field
}

// drawButton paints a button: a dark plate with a bronze edge, or, for the
// main action, a gold plate with dark text.
func (t *theme) drawButton(d *drawItem, font uintptr, primary bool) {
	down, disabled := d.ItemState&1 != 0, d.ItemState&4 != 0
	fill, color := t.button, t.text
	switch {
	case disabled:
		fill, color = t.pressed, t.dimText
	case primary && down:
		fill, color = t.primaryDown, t.darkText
	case primary:
		fill, color = t.primary, t.darkText
	case down:
		fill = t.pressed
	}
	pFillRect.Call(d.HDC, uintptr(unsafe.Pointer(&d.Rc)), fill)
	pFrameRect.Call(d.HDC, uintptr(unsafe.Pointer(&d.Rc)), t.frame)
	buf := make([]uint16, 128)
	n, _, _ := pGetWindowText.Call(d.HwndItem, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	pSelectObject.Call(d.HDC, font)
	pSetBkMode.Call(d.HDC, 1)
	pSetTextColor.Call(d.HDC, color)
	if n > 0 {
		pDrawText.Call(d.HDC, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&d.Rc)), 0x1|0x4|0x20)
	}
}

// plain switches off the system style of a control so that it takes the theme's colours.
func plain(h uintptr) {
	empty := utf16("")
	pSetWindowTheme.Call(h, uintptr(unsafe.Pointer(empty)), uintptr(unsafe.Pointer(empty)))
}

func darkTitleBar(hwnd uintptr) {
	if pDwmSetAttr.Find() != nil {
		return
	}
	on := uint32(1)
	pDwmSetAttr.Call(hwnd, 20, uintptr(unsafe.Pointer(&on)), 4) // DWMWA_USE_IMMERSIVE_DARK_MODE
}
